package youtube

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kamiertop/videodown/internal/gui/components"
	"github.com/kamiertop/videodown/internal/gui/tokens"
	yt "github.com/kamiertop/videodown/youtube"
)

type playlistRow struct {
	Video    yt.Video
	Selected bool
}

func (s *State) loadPlaylist(more bool) {
	if s.stopped || s.proxyBusy || s.api == nil || s.runtime.Background == nil || s.playlistLoading {
		return
	}
	input, token := strings.TrimSpace(s.playlistLink), ""
	if more {
		if s.playlist.Continuation == "" {
			return
		}
		input, token = s.playlistSource, s.playlist.Continuation
	} else if input == "" {
		return
	}
	defer s.refreshPlaylist()
	s.playlistRetry = false
	if s.playlistCancel != nil {
		s.playlistCancel()
	}
	s.playlistGeneration++
	generation := s.playlistGeneration
	s.playlistLoading, s.playlistError = true, ""
	if !more {
		s.playlistEmptyPages = 0
		s.playlistRows = nil
		s.playlistRemoved = nil
		s.playlist = yt.Playlist{}
		s.playlistSource = input
	}
	ctx, cancel := context.WithTimeout(s.ctx, 60*time.Second)
	s.playlistCancel = cancel
	api := s.api
	var result yt.Playlist
	s.runtime.Background(
		func() error {
			defer cancel()
			var err error
			result, err = api.Playlist(ctx, input, token)
			return err
		},
		func(err error) {
			defer s.refreshPlaylist()
			if s.stopped || s.playlistGeneration != generation {
				return
			}
			s.playlistLoading = false
			if err != nil {
				s.playlistRetry = more
				s.playlistError = err.Error()
				return
			}
			if more && result.Continuation == token {
				result.Continuation = ""
			}
			before := len(s.playlistRows)
			s.playlist = result
			if !more {
				if s.playlistList != nil {
					s.playlistList.ScrollTo(0, mygostyle.Start)
				}
			}
			seen := map[string]bool{}
			for _, row := range s.playlistRows {
				seen[row.Video.ID] = true
			}
			for _, video := range result.Videos {
				if seen[video.ID] || s.playlistRemoved[video.ID] {
					continue
				}
				seen[video.ID] = true
				row := &playlistRow{Video: video}
				row.Selected = false
				s.playlistRows = append(s.playlistRows, row)
			}
			if len(s.playlistRows) == before {
				s.playlistEmptyPages++
			} else {
				s.playlistEmptyPages = 0
			}
		})
}

// Clearing the parsed result invalidates pending pagination, preserving download tasks.
func (s *State) clearPlaylist() {
	defer s.refreshPlaylist()
	if s.playlistCancel != nil {
		s.playlistCancel()
		s.playlistCancel = nil
	}
	s.playlistGeneration++
	s.playlistRows = nil
	s.playlistRemoved = nil
	s.playlist = yt.Playlist{}
	s.playlistSource, s.playlistError = "", ""
	s.playlistLoading = false
}

func (s *State) removePlaylistRows(remove func(*playlistRow) bool) {
	defer s.refreshPlaylist()
	if s.playlistRemoved == nil {
		s.playlistRemoved = map[string]bool{}
	}
	s.playlistRows = slices.DeleteFunc(s.playlistRows, func(row *playlistRow) bool {
		if !remove(row) {
			return false
		}
		s.playlistRemoved[row.Video.ID] = true
		return true
	})
	s.playlistError = ""
	if len(s.playlistRows) == 0 {
		s.clearPlaylist()
	}
}

func (s *State) enqueuePlaylist() {
	defer s.refreshPlaylist()
	added := 0
	for _, row := range s.playlistRows {
		if !row.Selected {
			continue
		}
		row.Selected = false
		if !s.playlistAvailable(row) {
			continue
		}
		if s.enqueueGrouped(row.Video, 0, false, "playlist:"+s.playlist.ID, s.playlist.Title, false) != nil {
			added++
			row.Selected = false
		}
	}
	s.playlistError = fmt.Sprintf("已加入 %d 个视频，请到下载页选择画质后开始下载", added)
}

func (s *State) refreshPlaylist() {
	s.playlistRevision.Update(func(v uint64) uint64 { return v + 1 })
}

func (s *State) playlistPage() {
	ui.Column().Label("YouTube 播放列表页面").Style(tokens.FullFill, tokens.PageContent).Children(func() {
		panel("YouTube 播放列表输入栏", func() {
			ui.Row().Style(tokens.Toolbar, mygostyle.MinWidth(0)).Children(func() {
				field, editor, draft := roundedInput(&s.playlistLink, "YouTube 播放列表链接", "粘贴包含 list= 的 YouTube 播放列表链接", false)
				field.Style(tokens.FlexFillX)
				editor.OnSubmit(func() { s.loadPlaylist(false) })
				components.Button("解析列表", components.ButtonOptions{Variant: components.ButtonPrimary, Loading: s.playlistLoading, Disabled: s.api == nil}).Key("parse").Disabled(func() bool {
					s.playlistRevision.Get()
					return s.api == nil || s.playlistLoading || strings.TrimSpace(draft.Get()) == ""
				}).Tooltip("也可在链接输入框按 Enter 解析").OnClick(func() { s.loadPlaylist(false) })
				clearLinkButton(editor, draft, func() bool { return false })
			})
		})

		ui.DynamicOn(s.playlistRevision.Get, func(_ uint64) {
			selected, addable := 0, 0
			for _, row := range s.playlistRows {
				if row.Selected {
					selected++
					if s.playlistAvailable(row) {
						addable++
					}
				}
			}
			if len(s.playlistRows) > 0 {
				panel("YouTube 播放列表工具栏", func() {
					ui.Row().Style(tokens.Toolbar, mygostyle.MinWidth(0)).Children(func() {
						title := s.playlist.Title
						if title == "" {
							title = "播放列表"
						}
						ui.Text(title).Label("YouTube 播放列表标题").Style(tokens.FlexFillX, mygostyle.MaxLines(1), mygostyle.FontWeight(mygostyle.Weight(tokens.WeightSemibold))).Tooltip(title)
						allSelected := selected == len(s.playlistRows)
						selectLabel := "全选"
						if allSelected {
							selectLabel = "取消全选"
						}
						components.Button(selectLabel, components.ButtonOptions{Variant: components.ButtonOutline, Disabled: len(s.playlistRows) == 0}).Key("all").OnClick(func() {
							for _, row := range s.playlistRows {
								row.Selected = !allSelected
							}
							s.refreshPlaylist()
						})
						components.Button("移除已选", components.ButtonOptions{Variant: components.ButtonGhost, Disabled: selected == 0}).Key("remove-selected").OnClick(func() { s.removePlaylistRows(func(row *playlistRow) bool { return row.Selected }) })
						components.Button("清空列表", components.ButtonOptions{Variant: components.ButtonGhost}).Key("clear").OnClick(s.clearPlaylist)
						ui.Textf("%d / %d", selected, len(s.playlistRows)).Style(mygostyle.NoShrink(true), mygostyle.MaxLines(1), mygostyle.TextColor(mygostyle.Palette.TextMuted))
						components.Button("加入队列", components.ButtonOptions{Variant: components.ButtonPrimary, Disabled: addable == 0 || s.api == nil}).Key("add").OnClick(s.enqueuePlaylist)
					})
				})
			}
			if s.playlistError != "" {
				components.Muted(s.playlistError)
			}
		})
		s.playlistResults()
	})
}

func (s *State) playlistResults() {
	rows := func() []*playlistRow {
		s.playlistRevision.Get()
		rows := append([]*playlistRow(nil), s.playlistRows...)
		if s.playlist.Continuation != "" {
			rows = append(rows, nil)
		}

		return rows
	}
	ui.Show(func() bool {
		s.playlistRevision.Get()
		return len(s.playlistRows) == 0 && !s.playlistLoading && s.playlist.Continuation == "" && s.playlist.Title != ""
	}, func() { components.Muted("暂无可下载的视频，私密或已删除的视频会跳过") })
	s.playlistList = ui.List(rows, func(row *playlistRow) string {
		if row == nil {
			return ""
		}

		return row.Video.ID
	}, func(row *playlistRow, _ ui.ListRow) {
		if row == nil {
			ui.DynamicOn(s.playlistRevision.Get, func(_ uint64) {
				switch {
				case s.playlist.Continuation == "":
					return
				case s.playlistLoading:
					components.Muted("正在加载更多")
				case s.playlistRetry || s.playlistEmptyPages >= tokens.DynamicAutoFillLimit:
					label := "加载更多"
					if s.playlistRetry {
						label = "重试加载"
					}
					components.Button(label, components.ButtonOptions{Variant: components.ButtonOutline}).Key("more").OnClick(func() {
						s.playlistEmptyPages = 0
						s.loadPlaylist(true)
					})
				default:
					components.AutoPageFooter(func() { s.loadPlaylist(true) })
				}
			})
			return
		}
		s.playlistCard(row)
	}).Label("YouTube 播放列表结果").Style(tokens.FlexFill,
		mygostyle.Gap(tokens.SpaceSmall), mygostyle.Padding(0, tokens.ScrollbarGutter, 0, 0))
}

func (s *State) playlistCard(row *playlistRow) {
	card := ui.ButtonBase().Style(mygostyle.Direction(mygostyle.Horizontal), tokens.FullWidth, mygostyle.Padding(tokens.SpaceMedium), mygostyle.Gap(tokens.SpaceMedium), mygostyle.Align(mygostyle.Center), tokens.PanelSurface, mygostyle.Cursor(mygostyle.CursorPointer)).Label("选择视频：" + row.Video.ID)
	if row.Selected {
		card.Style(mygostyle.Background(mygostyle.Palette.Selection))
		card.DrawOver(func(p *ui.Painter, r ui.Rect) {
			p.Border(r, mygostyle.Palette.Accent, tokens.BorderEmphasis, tokens.RadiusPanel)
		})
	} else {
		card.Style(mygostyle.Hover(mygostyle.Background(mygostyle.Palette.SurfaceHover)), mygostyle.FocusVisible(mygostyle.Background(mygostyle.Palette.SurfaceHover)))
	}
	card.Children(func() {
		s.thumbnailFrame(row.Video, 144, 81, "列表封面："+row.Video.ID)
		ui.Column().Style(tokens.FlexFillX, mygostyle.Height(81), mygostyle.Gap(tokens.SpaceSmall)).Children(func() {
			ui.Text(row.Video.Title).Style(tokens.MediaTitle).Tooltip(row.Video.Title)
			ui.Spacer()
			ui.Textf("%s · %s", row.Video.Author, row.Video.Duration.Round(time.Second)).Style(tokens.FillWidth, tokens.MutedMeta())
		})
		ui.Column().Style(mygostyle.NoShrink(true), mygostyle.Gap(tokens.SpaceSmall), mygostyle.Align(mygostyle.End)).Children(func() {
			if label := s.playlistTaskLabel(row); label != "" {
				ui.Text(label).Style(tokens.Metadata())
			}
			components.Button("移除", components.ButtonOptions{Variant: components.ButtonGhost, Label: "移除列表视频：" + row.Video.ID}).Key("remove").Style(mygostyle.MinWidth(0), mygostyle.Padding(4, 8)).OnClick(func() {
				s.removePlaylistRows(func(item *playlistRow) bool { return item == row })
			}).Tooltip("从当前解析列表移除")
		})
	}).OnClick(func() {
		row.Selected = !row.Selected
		s.refreshPlaylist()
	})
}
