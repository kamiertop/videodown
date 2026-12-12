package bilibili

import (
	"fmt"
	"strings"

	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kamiertop/videodown/bilibili/model"
	"github.com/kamiertop/videodown/internal/gui/components"
	"github.com/kamiertop/videodown/internal/gui/icons"
	"github.com/kamiertop/videodown/internal/gui/tokens"
)

// playState 是播放历史板块：内嵌共用的翻页 feed，另带接口的 max/view_at
// 游标与按 BV 号的勾选集。
type playState struct {
	feed[model.PlayHistoryData]

	cursor model.PlayHistoryCursor
	picked map[string]*ui.Signal[bool]
}

func playHistoryTitle(item model.PlayHistoryItem) string {
	if title := strings.TrimSpace(item.Title); title != "" {
		return title
	}
	if title := strings.TrimSpace(item.LongTitle); title != "" {
		return title
	}

	return "未命名视频"
}

func playHistoryDuration(item model.PlayHistoryItem) string {
	if item.Duration <= 0 {
		return ""
	}

	return duration(item.Duration)
}

func playHistoryKey(item model.PlayHistoryItem) string {
	if item.History.Bvid != "" {
		return item.History.Bvid
	}

	return fmt.Sprintf("%s:%d:%d", item.History.Business, item.History.Oid, item.History.Epid)
}

func (s *State) loadPlayHistory(more bool) {
	if !s.auth.loggedIn || s.api == nil {
		return
	}
	if more {
		if s.play.more.Loading || s.play.items.Loading || !s.play.hasMore {
			return
		}
		s.play.autoAtY = s.scroll("play-history-videos").Y()
		cursor, generation := s.play.cursor, s.play.generation
		load(s, &s.play.more, func() (model.PlayHistoryData, error) {
			return s.api.PlayHistory(cursor.Max, cursor.ViewAt)
		}, func(page model.PlayHistoryData) {
			if generation != s.play.generation {
				return
			}
			s.play.items.Data.List = appendUnique(s.play.items.Data.List, page.List, playHistoryKey)
			s.play.cursor = page.Cursor
			s.play.hasMore = playHistoryCursorChanged(cursor, page.Cursor) && len(page.List) > 0
		})

		return
	}
	s.play.feed.reset()
	s.play.cursor = model.PlayHistoryCursor{}
	s.play.picked = resetSelection(s.play.picked)
	scroll := s.scroll("play-history-videos")
	scroll.ScrollTo(0, 0)
	load(s, &s.play.items, func() (model.PlayHistoryData, error) {
		return s.api.PlayHistory(0, 0)
	}, func(page model.PlayHistoryData) {
		s.play.cursor = page.Cursor
		s.play.hasMore = len(page.List) > 0 && playHistoryCursorChanged(model.PlayHistoryCursor{}, page.Cursor)
	})
}

func playHistoryCursorChanged(a, b model.PlayHistoryCursor) bool {
	return a.Max != b.Max || a.ViewAt != b.ViewAt
}

func (s *State) playHistorySelectedCount() int {
	count := 0
	// Read in a view, as the toolbar does: makes the cards' signals.
	for _, item := range s.play.items.Data.List {
		if s.playHistorySelection(item.History.Bvid).Get() {
			count++
		}
	}

	return count
}

// playHistorySelection is a history card's picked state, read by the card and
// counted by the toolbar through the same signal.
func (s *State) playHistorySelection(bvid string) *ui.Signal[bool] {
	if s.play.picked[bvid] == nil {
		s.play.picked[bvid] = ui.NewSignal(false)
	}

	return s.play.picked[bvid]
}

func (s *State) stageSelectedPlayHistory(navigate func(string)) {
	if s.playHistorySelectedCount() == 0 {
		return
	}
	for _, item := range s.play.items.Data.List {
		if s.playHistorySelection(item.History.Bvid).Get() {
			s.stagePlayHistory(item)
		}
	}
	for _, picked := range s.play.picked {
		picked.Set(false)
	}
	navigate("/bilibili/download")
}

func (s *State) maybeAutoLoadPlayHistory() {
	maybeAutoLoadFeed(s, &s.play.feed, "play-history-videos", "play-history",
		func() model.PlayHistoryCursor { return s.play.cursor }, nil,
		func() { s.loadPlayHistory(true) })
}

func (s *State) playHistoryPage(navigate func(string)) {
	c := ui.Current()
	ui.Show(
		func() bool {
			s.resourceRevision.Get()
			return s.auth.loggedIn || s.api == nil
		},
		func() {
			panel("播放历史记录", func() {
				s.playHistoryToolbar(navigate)
				s.playHistoryVideos(navigate)
			}).Style(mygostyle.Height(func() mygostyle.Length {
				return mygostyle.
					Px(max(400, c.Size().Get().Height-tokens.TitlebarHeight-2*tokens.PagePadding-2*tokens.BorderWidth))
			}))
		},
		func() { s.requiresLogin(navigate) },
	)
}

func (s *State) playHistoryToolbar(navigate func(string)) {
	ui.Row().Label("播放历史工具栏").Style(librarySectionHeader).Children(func() {
		ui.Text("播放历史").Style(mygostyle.Width(mygostyle.MaxContent), mygostyle.NoShrink(true), mygostyle.SingleLine(true), mygostyle.FontWeight(mygostyle.Weight(tokens.WeightSemibold)))
		ui.Text(func() string {
			s.resourceRevision.Get()
			return fmt.Sprintf("已加载 %d 个", len(s.play.items.Data.List))
		}).Style(tokens.FlexFillX, mygostyle.SingleLine(true), tokens.Metadata())
		button("刷新", components.ButtonOptions{
			Variant: components.ButtonOutline, Icon: icons.Must("refresh-cw"),
			LoadingFn: func() bool {
				s.resourceRevision.Get()
				return s.play.items.Loading
			},
		}).Style(mygostyle.Height(32), mygostyle.NoShrink(true)).OnClick(func() { s.loadPlayHistory(false) })
		type counts struct{ selected, selectable int }
		ui.DynamicOn(func() counts {
			s.resourceRevision.Get()
			selected := s.playHistorySelectedCount()
			selectable := 0
			for _, item := range s.play.items.Data.List {
				if strings.HasPrefix(item.History.Bvid, "BV") {
					selectable++
				}
			}
			return counts{selected, selectable}
		}, func(c counts) {
			selected, selectable := c.selected, c.selectable
			allSelected := selectable > 0 && selected == selectable
			selectLabel := "全选"
			if allSelected {
				selectLabel = "取消全选"
			}
			button(selectLabel, components.ButtonOptions{Variant: components.ButtonGhost, Disabled: selectable == 0}).
				Style(mygostyle.Height(32)).OnClick(func() {
				for _, item := range s.play.items.Data.List {
					if strings.HasPrefix(item.History.Bvid, "BV") {
						s.playHistorySelection(item.History.Bvid).Set(!allSelected)
					}
				}
			})
			button(fmt.Sprintf("下载已选 (%d)", selected), components.ButtonOptions{Variant: components.ButtonPrimary, Disabled: selected == 0}).
				Style(mygostyle.Height(32)).OnClick(func() { s.stageSelectedPlayHistory(navigate) })
		})
	})
}

func (s *State) playHistoryVideos(navigate func(string)) {
	ui.Show(func() bool {
		s.resourceRevision.Get()
		return len(s.play.items.Data.List) > 0 && !s.play.items.Loading && s.play.items.Error == ""
	}, func() {
		components.ScrollArea(s.scroll("play-history-videos"), components.ScrollAreaOptions{}, func() {
			ui.Column().Style(
				tokens.FillWidth,
				mygostyle.Padding(tokens.SpaceMedium, tokens.ScrollbarGutter, tokens.SpaceMedium, tokens.SpaceMedium),
				mygostyle.Gap(tokens.SpaceMedium),
			).Children(func() {
				ui.Box().Style(mygostyle.Dynamic(func() mygostyle.Attr { return mygostyle.Columns(mygostyle.Repeat(s.columns(false), mygostyle.Fr(1))) }), tokens.FillWidth, mygostyle.Gap(tokens.SpaceMedium)).Children(func() {
					feedRows(s, func() []model.PlayHistoryItem { return s.play.items.Data.List }, playHistoryKey, func(item model.PlayHistoryItem) {
						s.mediaCardWithSelection(item.History.Bvid, playHistoryTitle(item), item.Cover,
							item.AuthorName, playHistoryDuration(item), 0, 0, item.ViewAt, uint64(max(int64(0), item.AuthorMid)), navigate,
							s.playHistorySelection(item.History.Bvid))
					})
				})
				ui.DynamicOn(func() feedFooter { return s.play.footer(s, "play-history-videos") }, func(status feedFooter) {
					if status.loading {
						caption("正在加载更多")
					}
					if status.failure != "" {
						s.errorRow(status.failure, func() { s.loadPlayHistory(true) })
					}
					if status.fallback && status.failure == "" && !status.loading {
						button("继续加载", components.ButtonOptions{Variant: components.ButtonOutline}).OnClick(func() {
							s.play.autoFill = 0
							s.loadPlayHistory(true)
						})
					}
				})
			})
		}).Key("play-history-scroll").Style(tokens.FlexFillY)
		s.maybeAutoLoadPlayHistory()
	}, func() {
		type placeholder struct {
			loading bool
			failure string
		}
		ui.DynamicOn(func() placeholder {
			s.resourceRevision.Get()
			return placeholder{s.play.items.Loading && !s.play.items.Loaded, s.play.items.Error}
		}, func(status placeholder) {
			if status.loading {
				empty("正在加载播放历史", "loader-circle")
				return
			}
			if status.failure != "" {
				ui.Column().Style(tokens.FillWidth, mygostyle.Padding(tokens.SpaceLarge)).Children(func() {
					s.errorRow(status.failure, func() { s.loadPlayHistory(false) })
				})
				return
			}
			empty("暂无播放历史", "history")
		})
	})
}
