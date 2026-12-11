package bilibili

import (
	"fmt"

	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	bilidownload "github.com/kamiertop/videodown/bilibili/download"
	"github.com/kamiertop/videodown/internal/gui/components"
	"github.com/kamiertop/videodown/internal/gui/icons"
	"github.com/kamiertop/videodown/internal/gui/tokens"
)

// batchStatus summarizes a batch. progress gives an item's report: pass
// liveProgress where the text is followed, so reports move it, and
// plainProgress for a status read once.
func batchStatus(b *batchSession, progress func(*batchItem) bilidownload.Progress) string {
	if b.StopRequested && b.Active {
		return "停止中，等待当前任务结束"
	}
	switch b.Status {
	case "queued":
		return "排队中"
	case "loading":
		return "加载下一页"
	case "downloading":
		sleeping := 0
		var only *batchItem
		for _, item := range b.Items {
			if item.Status == "downloading" {
				only = item
				if progress(item).Phase == "sleep" {
					sleeping++
				}
			}
		}
		if b.InFlight == 1 && only != nil {
			report := progress(only)
			if report.Phase == "sleep" {
				return fmt.Sprintf("休眠中 · %d 秒", max(0, report.SleepRemaining))
			}
			if report.Phase == "" {
				return "解析地址"
			}
		}

		return fmt.Sprintf("运行中 %d · 休眠 %d", b.InFlight, sleeping)
	case "stopped":
		return "已停止"
	case "done":
		if b.Failed > 0 {
			return "部分失败"
		}

		return "已完成"
	}

	return "等待开始"
}

// liveProgress reads an item's report through its signal, for text that follows it.
func liveProgress(item *batchItem) bilidownload.Progress { return item.progressSignal().Get() }

func (s *State) batchDownloadCard(b *batchSession) {
	// The card is rebuilt as the queue's discrete state changes, as after a
	// load; a progress report only moves the signals its status and rows read.
	ui.DynamicOn(s.downloadRevision.Get, func(_ uint64) {
		s.batchDownloadCardBody(b)
	})
}

func (s *State) batchDownloadCardBody(b *batchSession) {
	panel(fmt.Sprintf("批量下载：%d", b.ID), func() {
		expanded := b.expanded()
		var disclosure *ui.CollapsibleParts
		ui.Row().Key("header").Style(tokens.Toolbar).Children(func() {
			disclosure = ui.CollapsibleBase(expanded)
			header := disclosure.Trigger.Label(fmt.Sprintf("展开或折叠批量：%d", b.ID)).Style(tokens.FlexFillX, mygostyle.MinHeight(tokens.InputHeight), mygostyle.Padding(4), mygostyle.Gap(tokens.SpaceSmall), mygostyle.Align(mygostyle.Center), mygostyle.Radius(tokens.RadiusControl)).FocusRing(true)
			header.Style(mygostyle.Hover(mygostyle.Background(mygostyle.Palette.SurfaceHover)))
			header.Children(func() {
				ui.Icon(icons.Must("chevron-right")).Style(mygostyle.Width(16), mygostyle.Height(16), mygostyle.TextColor(mygostyle.Palette.TextMuted), mygostyle.NoShrink(true), mygostyle.Rotate(func() float32 {
					if expanded.Get() {
						return 90
					}

					return 0
				}))
				ui.Text(b.Source.Title).Style(tokens.FlexFillX, mygostyle.MaxLines(1), mygostyle.FontWeight(mygostyle.Weight(tokens.WeightSemibold)))
			})
			if b.Active {
				components.CompactDownloadButton("停止", components.ButtonOptions{Variant: components.ButtonOutline, Label: fmt.Sprintf("停止批量：%d", b.ID), Disabled: b.StopRequested}).OnClick(func() { s.stopBatch(b) })
			} else {
				if b.Status == "stopped" || b.Failed > 0 {
					components.CompactDownloadButton("继续 / 重试", components.ButtonOptions{Variant: components.ButtonPrimary, Label: fmt.Sprintf("继续批量：%d", b.ID), Disabled: !s.auth.loggedIn}).OnClick(func() { s.resumeBatch(b) })
				}
				components.CompactDownloadButton("关闭", components.ButtonOptions{Variant: components.ButtonGhost, Label: fmt.Sprintf("关闭批量：%d", b.ID)}).OnClick(func() { s.dismissBatch(b) })
			}
		})
		ui.Row().Key("summary").Style(mygostyle.Width(mygostyle.Fill), mygostyle.Gap(tokens.SpaceSmall), mygostyle.Wrap(true), mygostyle.Padding(0, tokens.SpaceMedium, tokens.SpaceSmall)).Children(func() {
			if b.Active && b.Status != "queued" {
				components.Spinner(components.SpinnerOptions{Size: 14, LabelFunc: func() string { return batchStatus(b, liveProgress) }})
			}
			ui.Text(func() string { return batchStatus(b, liveProgress) }).Style(mygostyle.FontSize(tokens.Font(tokens.FontMeta)), mygostyle.TextColor(mygostyle.Palette.Accent))
			ui.Textf("已加载 %d/%d · 已完成 %d · 跳过 %d · 失败 %d", len(b.Items), max(b.Total, len(b.Items)), b.Done, b.Skipped, b.Failed).Style(tokens.Metadata())
		})
		disclosure.Panel(func(_ ui.Element) {
			ui.Column().Key("items").Style(mygostyle.Width(mygostyle.Fill), mygostyle.Gap(tokens.SpaceSmall), mygostyle.Padding(0, tokens.SpaceSmall, tokens.SpaceSmall)).Children(func() {
				if b.Error != "" {
					s.errorRow(b.Error, nil)
				}
				pending := 0
				for index, item := range b.Items {
					if item.Status == "done" || item.Status == "skipped" {
						continue
					}
					pending++
					ui.Row().Key(index).Label(fmt.Sprintf("批量视频：%d:%s", b.ID, item.Task.Bvid)).Style(mygostyle.Width(mygostyle.Fill), mygostyle.Padding(tokens.SpaceSmall), mygostyle.Gap(tokens.SpaceSmall), mygostyle.Radius(tokens.RadiusControl), mygostyle.Background(mygostyle.Palette.Background), mygostyle.Align(mygostyle.Start)).Children(func() {
						s.image(item.Task.Cover, tokens.BatchItemCoverWidth, tokens.BatchItemCoverHeight, false)
						ui.Column().Key("info").Style(tokens.FlexFillX, mygostyle.Gap(4)).Children(func() {
							ui.Text(item.Task.Title).Style(tokens.MediaTitle)
							if item.Error != "" {
								ui.Text(item.Error).Style(mygostyle.Width(mygostyle.Fill), mygostyle.MaxLines(2), mygostyle.TextColor(mygostyle.Palette.Danger), mygostyle.FontSize(tokens.Font(tokens.FontMeta)))
							} else if item.Status == "downloading" {
								progress := item.progressSignal()
								// The row changes shape once, from resolving to the first
								// report; later reports only move the bar.
								ui.Show(func() bool { return progress.Get().Phase == "" }, func() {
									components.Spinner(components.SpinnerOptions{Size: 14, Label: "正在解析地址", ShowLabel: true})
								}, func() { progressView(progress.Get) })
							} else {
								ui.Text("等待解析与下载").Style(tokens.Metadata())
							}
						})
					})
				}
				if pending == 0 && !b.Active && b.Status == "done" {
					caption("本批任务已完成")
				}
			})
		})
	})
}

// phaseLabel names a download phase for progress displays.
func phaseLabel(phase string) string {
	if label := map[string]string{"video": "下载视频", "audio": "下载音频", "merge": "合并文件", "done": "已完成", "error": "下载失败"}[phase]; label != "" {
		return label
	}

	return "下载中"
}

// progressView shows a download's reports as they come: report reads the
// task's progress signal. The bar keeps the first row whatever the phase, and
// the sleep countdown joins below it, so a phase change never pushes the bar down.
func progressView(report func() bilidownload.Progress) {
	ui.Show(func() bool { return report().Phase == "sleep" }, func() {
		components.ProgressOf(func() float64 {
			p := report()
			if p.SleepTotal <= 0 {
				return 0
			}

			return max(0, min(1, float64(p.SleepTotal-p.SleepRemaining)/float64(p.SleepTotal)))
		}, components.ProgressOptions{}).Key("sleep-progress").Label("休眠进度")
		components.Spinner(components.SpinnerOptions{Size: 14, LabelFunc: func() string {
			return fmt.Sprintf("休眠中 · %d 秒", max(0, report().SleepRemaining))
		}, ShowLabel: true}).Key("sleep")
	}, func() {
		components.ProgressOf(func() float64 {
			p := report()
			if p.Phase == "merge" || p.Percent < 0 {
				return -1
			}

			return max(0, min(100, p.Percent)) / 100
		}, components.ProgressOptions{LabelFunc: func() string { return phaseLabel(report().Phase) }, ShowValue: true})
	})
}

// downloadProgress shows one report as it stands, for a status known when the view is made.
func downloadProgress(p bilidownload.Progress) {
	progressView(func() bilidownload.Progress { return p })
}
