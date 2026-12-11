package youtube

import (
	"fmt"
	"slices"
	"time"

	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kamiertop/videodown/internal/gui/components"
	"github.com/kamiertop/videodown/internal/gui/icons"
	"github.com/kamiertop/videodown/internal/gui/tokens"
	yt "github.com/kamiertop/videodown/youtube"
)

var queueGroupAction = mygostyle.Of(mygostyle.MinWidth(0), mygostyle.Padding(4, 8), mygostyle.NoShrink(true))

// panel and toolbar share the same surface, radius and spacing as history cards.
func panel(label string, children func()) {
	ui.Column().Label(label).Style(tokens.FullWidth, tokens.PanelSurface).Children(children)
}

type downloadSection uint8

const (
	previewSection downloadSection = iota
	toolbarSection
)

func (s *State) makeDownloadRows() []any {
	rows := make([]any, 0, 2+len(s.queueGroups)+len(s.queue))
	if s.video.ID != "" {
		rows = append(rows, previewSection)
	}
	itemsByGroup := make(map[*queueGroup][]*queueItem, len(s.queueGroups))
	if len(s.queue) != 0 {
		rows = append(rows, toolbarSection)
		for _, item := range s.queue {
			itemsByGroup[item.Group] = append(itemsByGroup[item.Group], item)
		}
		for _, group := range s.queueGroups {
			items := itemsByGroup[group]
			if len(items) == 0 {
				continue
			}
			if group.Key != manualQueueGroupKey {
				rows = append(rows, group)
			}
			if group.Key == manualQueueGroupKey || group.Expanded {
				for _, item := range items {
					rows = append(rows, item)
				}
			}
		}
	}

	return rows
}

func (s *State) refreshQueue() {
	s.queueRevision.Update(func(v uint64) uint64 { return v + 1 })
}

func (s *State) downloadResults() {
	rows := func() []any {
		s.queueRevision.Get()
		s.downloadRows = s.makeDownloadRows()

		return s.downloadRows
	}
	s.downloadList = ui.List(rows, func(item any) any { return item }, func(value any, _ ui.ListRow) {
		switch item := value.(type) {
		case downloadSection:
			if item == previewSection {
				ui.DynamicOn(s.queueRevision.Get, func(_ uint64) { s.downloadCard() })
			} else {
				ui.DynamicOn(s.queueRevision.Get, func(_ uint64) { s.queueToolbar() })
			}
		case *queueGroup:
			ui.DynamicOn(s.queueRevision.Get, func(_ uint64) { s.queueGroupHeader(item, s.groupItems(item)) })
		case *queueItem:
			panel(fmt.Sprintf("YouTube 队列卡片：%d", item.ID), func() {
				s.queueItemRow(item)
			})
		}
	}).Label("YouTube 下载任务区域").Style(tokens.FlexFill, mygostyle.Gap(tokens.SpaceSmall), mygostyle.Padding(0, tokens.ScrollbarGutter, 0, 0))
	ui.Watch(s.queueRevision.Get, func(_, _ uint64) {
		if s.revealPreview {
			s.downloadList.ScrollTo(0, mygostyle.Start)
			s.revealPreview = false
		}
	})
}

func (s *State) queueToolbar() {
	ready := s.readyCount()
	panel("YouTube 队列工具栏", func() {
		ui.Row().Style(tokens.Toolbar, mygostyle.MinWidth(0)).Children(func() {
			ui.Textf("待下载 %d · 下载中 %d · 等待 %d", ready, len(s.active), s.waitingCount()).Style(tokens.FlexFillX, mygostyle.FontWeight(mygostyle.Weight(tokens.WeightSemibold)))
			components.Button("下载全部", components.ButtonOptions{Variant: components.ButtonPrimary, Disabled: ready == 0}).Key("start-all").OnClick(s.startAll)
			label := "暂停队列"
			if s.queuePaused {
				label = "继续队列"
			}
			components.Button(label, components.ButtonOptions{Variant: components.ButtonOutline, Disabled: s.PendingDownloadCount() == 0}).Key("pause").OnClick(func() {
				s.queuePaused = !s.queuePaused
				s.pumpQueue()
				s.refreshQueue() // the label follows the flag even when nothing starts
			}).Tooltip("暂停后当前任务继续，后续任务等待")
			components.Button("清理已结束", components.ButtonOptions{Variant: components.ButtonGhost}).Key("clear").OnClick(func() {
				s.queue = slices.DeleteFunc(s.queue, func(item *queueItem) bool {
					return item.Status != "ready" && item.Status != "active" && item.Status != "queued"
				})
				s.pruneQueueGroups()
				s.refreshQueue()
			})
		})
		ui.Show(func() bool { return s.actionError.Get() != "" }, func() {
			ui.Text(s.actionError).Style(mygostyle.Width(mygostyle.Fill), mygostyle.FontSize(tokens.Font(tokens.FontMeta)), mygostyle.TextColor(mygostyle.Palette.Danger))
		})
	})
}

func (s *State) queueGroupHeader(group *queueGroup, items []*queueItem) {
	panel("YouTube 队列分组："+group.Key, func() {
		ui.Row().Label("队列分组标题："+group.Key).Style(tokens.FullWidth, mygostyle.Padding(tokens.SpaceMedium), mygostyle.Gap(tokens.SpaceMedium), mygostyle.Align(mygostyle.Center)).Children(func() {
			ui.Column().Style(tokens.FlexFillX, mygostyle.Gap(tokens.SpaceSmall)).Children(func() {
				ui.Text(group.Title).Style(tokens.MediaTitle).Tooltip(group.Title)
				summary := groupSummary(items)
				ui.Text(summary).Style(mygostyle.Width(mygostyle.Fill), tokens.MutedMeta()).Tooltip(summary)
			})
			label, icon := "展开", "chevron-down"
			if group.Expanded {
				label, icon = "收起", "chevron-up"
			}
			ready := false
			for _, item := range items {
				if item.Status == "ready" {
					ready = true
					break
				}
			}
			components.Button("下载全部", components.ButtonOptions{Variant: components.ButtonPrimary, Disabled: !ready, Label: "下载分组：" + group.Key}).Key("start-group").Style(queueGroupAction).OnClick(func() { s.startGroup(group) })
			components.Button(label, components.ButtonOptions{Variant: components.ButtonOutline, Icon: icons.Must(icon), Label: "展开或收起分组：" + group.Key}).Key("toggle").Style(queueGroupAction).OnClick(func() { group.Expanded = !group.Expanded; s.refreshQueue() })
			components.Button("移除", components.ButtonOptions{Variant: components.ButtonGhost, Label: "移除分组：" + group.Key}).Key("remove").Style(queueGroupAction).Tooltip("取消本组未完成任务，保留已下载文件").OnClick(func() { s.removeGroup(group) })
		})
	})
}

// setProgress records a download report and moves the row's status text with it.
func (item *queueItem) setProgress(p yt.Progress) {
	item.Progress = p
	item.progressSignal().Set(p)
}

func (item *queueItem) progressSignal() *ui.Signal[yt.Progress] {
	if item.progress == nil {
		item.progress = ui.NewSignal(yt.Progress{})
	}

	return item.progress
}

// liveProgress reads an item's report through its signal, for text that follows it.
func liveProgress(item *queueItem) yt.Progress { return item.progressSignal().Get() }

func (s *State) queueItemRow(item *queueItem) {
	// Rebuilt as the item's discrete state changes; a download report only
	// moves its status text, which reads the progress signal.
	ui.DynamicOn(s.queueRevision.Get, func(_ uint64) {
		s.queueItemRowBody(item)
	})
}

func (s *State) queueItemRowBody(item *queueItem) {
	row := ui.Row().Label(fmt.Sprintf("YouTube 队列任务：%d", item.ID)).Style(tokens.DownloadCard, mygostyle.MinWidth(0))
	visible := row.InView(ui.InViewOptions{})
	ui.Watch(visible.Get, func(shown, _ bool) {
		if shown {
			s.prepareItem(item)
		}
	})
	row.Children(func() {
		s.thumbnailFrame(item.Video, tokens.DownloadCoverWidth, tokens.DownloadCoverHeight, fmt.Sprintf("任务封面：%d", item.ID))
		ui.Column().Label(fmt.Sprintf("任务信息：%d", item.ID)).Style(tokens.FlexFillX, mygostyle.Height(tokens.DownloadCoverHeight), mygostyle.Gap(4)).Children(func() {
			ui.Column().Style(tokens.FlexFill, mygostyle.Width(mygostyle.Fill), mygostyle.Gap(4)).Children(func() {
				ui.Text(item.Video.Title).Label(fmt.Sprintf("任务标题：%d", item.ID)).Style(tokens.FullWidth, mygostyle.MaxLines(1), mygostyle.NoShrink(true), mygostyle.FontWeight(mygostyle.Weight(tokens.WeightSemibold))).Tooltip(item.Video.Title)
				metadata := fmt.Sprintf("%s · %s", item.Video.Author, item.Video.Duration.Round(time.Second))
				detail := metadata
				if item.DetailsLoading {
					metadata += " · 读取画质中"
				}
				if editableTask(item) && item.DetailsError != "" {
					metadata += " · 画质解析失败"
					detail = item.DetailsError
				}
				if item.Status == "error" {
					metadata += " · 下载失败"
					detail = item.Error
				}
				ui.Text(metadata).Style(mygostyle.Width(mygostyle.Fill), tokens.MutedMeta(), mygostyle.NoShrink(true)).Tooltip(detail)
			})
			ui.Row().Label(fmt.Sprintf("任务底栏：%d", item.ID)).Style(tokens.FullWidth, mygostyle.NoShrink(true), mygostyle.Gap(tokens.SpaceSmall), mygostyle.Align(mygostyle.Center)).Children(func() {
				if editableTask(item) {
					ui.Row().Label(fmt.Sprintf("任务格式栏：%d", item.ID)).Style(mygostyle.MinWidth(0), mygostyle.NoShrink(true), mygostyle.Gap(tokens.SpaceSmall)).Children(func() {
						label := "画质"
						if item.AudioOnly {
							label = "音质"
						}
						ui.Text(label).Style(mygostyle.NoShrink(true), tokens.Metadata())
						qualitySelect(&item.Format, queueFormatOptions(item), 170, fmt.Sprintf("任务画质：%d", item.ID), fmt.Sprintf("任务画质选项：%d", item.ID), false).Style(tokens.CompactDownloadControl)
						if item.DetailsError != "" {
							components.Button("", components.ButtonOptions{Variant: components.ButtonGhost, Icon: icons.Must("refresh-cw"), Label: fmt.Sprintf("重新解析任务：%d", item.ID)}).Key("resolve").Style(mygostyle.Width(30), mygostyle.Height(30), mygostyle.MinWidth(30), mygostyle.Padding(0)).Tooltip("重新解析画质").OnClick(func() { item.DetailsError = ""; s.prepareItem(item) })
						}
					})
				} else {
					status := func() string { return queueStatus(item, liveProgress) }
					ui.Text(status).Label(fmt.Sprintf("任务进度：%d", item.ID)).Style(tokens.FlexFillX, tokens.MutedMeta()).Tooltip(status)
				}
				if editableTask(item) {
					ui.Spacer()
				}
				s.queueItemActions(item)
			})
		})
	})
}

func (s *State) queueItemActions(item *queueItem) {
	ui.Row().Label(fmt.Sprintf("任务操作：%d", item.ID)).Style(mygostyle.NoShrink(true), mygostyle.AlignSelf(mygostyle.End), mygostyle.Gap(tokens.SpaceSmall)).Children(func() {
		if editableTask(item) {
			mode := components.Button("音频", components.ButtonOptions{Variant: components.ButtonGhost, Label: fmt.Sprintf("下载方式：%d", item.ID)}).Key("mode").Tooltip("仅下载音频，再次点击恢复视频").OnClick(func() {
				item.AudioOnly = !item.AudioOnly
				item.Format = 0
				s.refreshQueue() // the active mode is highlighted from the item
			})
			compactTaskButton(mode)
			if item.AudioOnly {
				mode.Style(mygostyle.Background(mygostyle.Palette.Selection), mygostyle.TextColor(mygostyle.Palette.Accent))
			}
		}
		if item.Path != "" {
			if s.runtime.OpenFile != nil {
				compactTaskButton(components.Button("打开", components.ButtonOptions{Variant: components.ButtonGhost, Label: fmt.Sprintf("打开任务：%d", item.ID)}).Key("open").OnClick(func() { s.openFile(item.Path, false) }))
			}
			if s.runtime.OpenLocation != nil {
				compactTaskButton(components.Button("", components.ButtonOptions{Variant: components.ButtonGhost, Icon: icons.Must("folder"), Label: fmt.Sprintf("打开任务目录：%d", item.ID)}).Key("directory").Tooltip("打开目录").OnClick(func() { s.openFile(item.Path, true) }))
			}
		}
		compactTaskButton(components.Button("移除", components.ButtonOptions{Variant: components.ButtonGhost, Label: fmt.Sprintf("移除任务：%d", item.ID)}).Key("remove").OnClick(func() { s.removeItem(item) }))
		if editableTask(item) {
			label := "下载"
			if item.Status == "error" || item.Status == "canceled" {
				label = "重试"
			}
			compactTaskButton(components.Button(label, components.ButtonOptions{Variant: components.ButtonPrimary, Icon: icons.Must("download"), Label: fmt.Sprintf("下载任务：%d", item.ID)}).Key("start").OnClick(func() { s.startItem(item) }))
		} else if item.Status == "active" || item.Status == "queued" {
			compactTaskButton(components.Button("取消", components.ButtonOptions{Variant: components.ButtonOutline, Label: fmt.Sprintf("取消任务：%d", item.ID)}).Key("cancel").OnClick(func() { s.cancelItem(item) }))
		}
	})
}

func compactTaskButton(button ui.Element) {
	button.Style(tokens.CompactDownloadControl, mygostyle.MinWidth(0), mygostyle.Gap(4), mygostyle.Shrink(0))
}

func queueFormatOptions(item *queueItem) []yt.Format {
	return formatOptions(item.Video, item.AudioOnly)
}

func formatOptions(video yt.Video, audioOnly bool) []yt.Format {
	label := "最高画质"
	formats := video.Formats
	if audioOnly {
		label = "最佳音质"
		formats = video.AudioFormats
	}
	options := []yt.Format{{ID: 0, Label: label, Summary: label}}
	if len(formats) > 0 {
		return append(options, formats...)
	}
	if !audioOnly {
		for _, height := range []int{2160, 1440, 1080, 720, 480, 360} {
			text := fmt.Sprintf("最高 %dp", height)
			options = append(options, yt.Format{ID: -height, Label: text, Summary: text})
		}
	}

	return options
}
