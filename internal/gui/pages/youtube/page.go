// Package youtube owns the YouTube download form.
package youtube

import (
	"fmt"
	"strings"

	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kamiertop/videodown/internal/gui/components"
	"github.com/kamiertop/videodown/internal/gui/icons"
	"github.com/kamiertop/videodown/internal/gui/tokens"
	yt "github.com/kamiertop/videodown/youtube"
)

func (s *State) Form(path string, scroll *ui.ScrollState) {
	// An edit's debounce may finish after another task started. Keep that edit
	// pending and commit it once network work is idle instead of losing it.
	if s.proxySavePending && !s.proxyBusy && !s.busy && !s.playlistLoading && s.detailsInFlight == 0 && s.readyCount() == 0 && s.PendingDownloadCount() == 0 {
		s.saveProxy()
	}
	if strings.HasSuffix(path, "/playlist") {
		s.playlistPage()
		return
	}
	if strings.HasSuffix(path, "/profile") {
		s.accountPage(scroll)
		return
	}
	if strings.HasSuffix(path, "/history") {
		s.historyPage(scroll)
		return
	}
	ui.Column().
		Label("YouTube 下载页面").
		Style(tokens.FillPane, tokens.PageContent).
		Children(func() {
			ui.Row().Label("YouTube 视频输入栏").Style(tokens.Toolbar, mygostyle.MinWidth(0), tokens.PanelSurface).
				Children(func() {
					field, editor, draft := roundedInput(&s.Link, "YouTube 视频链接", "粘贴 YouTube 视频或 Shorts 链接", s.busy)
					field.Style(tokens.FlexFillX)
					editor.OnSubmit(s.resolve)
					components.Button("解析视频", components.ButtonOptions{Variant: components.ButtonPrimary, LoadingFn: s.resolvingLink, Disabled: s.api == nil}).Key("parse").Disabled(func() bool {
						s.queueRevision.Get()
						return s.busy || s.api == nil || strings.TrimSpace(draft.Get()) == ""
					}).Tooltip("也可在链接输入框按 Enter 解析").OnClick(s.resolve)
					clearLinkButton(editor, draft, func() bool { s.queueRevision.Get(); return s.busy })
				})
			ui.DynamicOn(s.queueRevision.Get, func(_ uint64) {
				if s.message != "" {
					components.Muted(s.message)
				}
			})
			s.downloadResults()
		})
}

func (s *State) downloadCard() {
	ui.Row().Label("YouTube 下载视频卡片").Style(tokens.FullWidth, mygostyle.Padding(tokens.SpaceMedium), mygostyle.Gap(tokens.SpaceMedium), mygostyle.Align(mygostyle.Center), tokens.PanelSurface).Children(func() {
		ui.Box().Label("YouTube 视频封面").Style(mygostyle.Width(144), mygostyle.Height(81), tokens.ImageFrame, mygostyle.Radius(tokens.RadiusMedia)).Children(func() {
			if s.cover != nil {
				components.CoverImage(s.cover)
			} else {
				if s.coverLoading {
					components.Spinner(components.SpinnerOptions{Size: 18, Label: "正在加载封面"})
				} else if s.coverError != "" {
					components.Button("重试封面", components.ButtonOptions{Variant: components.ButtonGhost, Icon: icons.Must("refresh-cw")}).Tooltip(s.coverError).OnClick(s.loadCover)
				} else {
					components.ThumbnailPlaceholder(icons.Must("image"))
				}
			}
		})
		ui.Column().Style(tokens.FlexFillX, mygostyle.MinHeight(81), mygostyle.Gap(4)).Children(func() {
			ui.Column().Style(tokens.FlexFill, mygostyle.Width(mygostyle.Fill), mygostyle.Gap(4)).Children(func() {
				ui.Text(s.video.Title).Style(mygostyle.Width(mygostyle.Fill), mygostyle.MaxLines(1), mygostyle.FontWeight(mygostyle.Weight(tokens.WeightSemibold))).Tooltip(s.video.Title)
				ui.Textf("%s · %s", s.video.Author, s.video.Duration.Round(1e9)).Style(mygostyle.Width(mygostyle.Fill), tokens.MutedMeta())
			})
			ui.Row().Key("actions").
				Style(tokens.FullWidth, mygostyle.NoShrink(true), mygostyle.Wrap(true), mygostyle.Gap(tokens.SpaceSmall), mygostyle.Align(mygostyle.Center)).
				Children(func() {
					s.qualitySelect()
					ui.Spacer()
					controls := ui.Row().Key("buttons").Style(mygostyle.NoShrink(true), mygostyle.Gap(tokens.SpaceSmall))
					controls.Children(func() {
						compactTaskButton(components.Button("封面", components.ButtonOptions{Label: "保存封面", Variant: components.ButtonGhost, Loading: s.coverSaving, Disabled: s.api == nil || s.runtime.Background == nil || s.coverSaving || s.video.Cover == ""}).Key("cover").OnClick(s.savePreviewCover))
						audio := components.Button("音频", components.ButtonOptions{Variant: components.ButtonGhost, Label: "解析卡片音频模式", Disabled: s.busy || len(s.video.AudioFormats) == 0}).Key("audio-only").Tooltip("仅下载音频，再次点击恢复视频").OnClick(func() {
							s.audioOnly = !s.audioOnly
							s.selectDefaultFormat()
							s.refreshQueue() // the card is rebuilt from the queue revision
						})
						compactTaskButton(audio)
						if s.audioOnly {
							audio.Style(mygostyle.Background(mygostyle.Palette.Selection), mygostyle.TextColor(mygostyle.Palette.Accent))
						}
						compactTaskButton(components.Button("移除", components.ButtonOptions{Variant: components.ButtonGhost}).Key("remove").OnClick(s.removePreview))
						compactTaskButton(components.Button("下载", components.ButtonOptions{Variant: components.ButtonPrimary, Icon: icons.Must("download"), Disabled: s.busy || s.proxyBusy || s.api == nil || s.runtime.Background == nil || len(s.formats()) == 0}).Key("download").OnClick(s.downloadPreview))
					})
				})
		})
	})
}

func transferStatus(p yt.Progress) string {
	text := p.Phase
	if p.Speed > 0 {
		text = byteSize(p.Speed) + fmt.Sprintf("/s · %.0f%% · ", p.Percent) + p.Phase
	} else {
		text += fmt.Sprintf(" · %.0f%%", p.Percent)
	}
	if p.Total > 0 {
		text += fmt.Sprintf(" · %s / %s", byteSize(float64(p.Downloaded)), byteSize(float64(p.Total)))
	}

	return text
}

func byteSize(bytes float64) string {
	for _, unit := range []string{"B", "KB", "MB", "GB"} {
		if bytes < 1024 || unit == "GB" {
			return fmt.Sprintf("%.1f %s", bytes, unit)
		}
		bytes /= 1024
	}

	return ""
}
