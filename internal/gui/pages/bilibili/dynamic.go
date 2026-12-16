package bilibili

import (
	"fmt"
	"strings"
	"time"

	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kamiertop/videodown/bilibili/model"
	"github.com/kamiertop/videodown/internal/gui/components"
	"github.com/kamiertop/videodown/internal/gui/icons"
	"github.com/kamiertop/videodown/internal/gui/navigation"
	"github.com/kamiertop/videodown/internal/gui/tokens"
)

// dynamicState 是关注动态板块：内嵌共用的翻页 feed，另带动态接口的
// offset 游标与按 BV 号的勾选集。
type dynamicState struct {
	feed[model.DynamicArchivePage]

	offset string
	picked map[string]*ui.Signal[bool]
}

// A refresh owns a new generation so a late pagination response cannot add
// old videos back to the refreshed feed.
func (s *State) loadDynamics(more bool) {
	if !s.auth.loggedIn || s.api == nil {
		return
	}
	if more {
		if s.dynamic.more.Loading || s.dynamic.items.Loading || !s.dynamic.hasMore || s.dynamic.offset == "" {
			return
		}
		s.dynamic.autoAtY = s.scroll("dynamic-videos").Y()
		offset, generation := s.dynamic.offset, s.dynamic.generation
		load(s, &s.dynamic.more,
			func() (model.DynamicArchivePage, error) {
				return s.api.DynamicVideosPage(offset)
			},
			func(page model.DynamicArchivePage) {
				if generation != s.dynamic.generation {
					return
				}
				s.dynamic.items.Data.Items = appendUnique(s.dynamic.items.Data.Items, page.Items, func(item model.DynamicArchiveItem) string { return item.Bvid })
				s.dynamic.offset = page.Offset
				s.dynamic.hasMore = page.HasMore && page.Offset != "" && page.Offset != offset
			})

		return
	}
	s.dynamic.feed.reset()
	s.dynamic.offset = ""
	s.dynamic.picked = resetSelection(s.dynamic.picked)
	scroll := s.scroll("dynamic-videos")
	scroll.ScrollTo(0, 0)
	load(s, &s.dynamic.items, func() (model.DynamicArchivePage, error) {
		return s.api.DynamicVideosPage("")
	}, func(page model.DynamicArchivePage) {
		s.dynamic.offset = page.Offset
		s.dynamic.hasMore = page.HasMore && page.Offset != ""
	})
}

func dynamicTime(item model.DynamicArchiveItem) string {
	if item.PubTs > 0 {
		return time.Unix(item.PubTs, 0).Format(time.DateTime)
	}

	return strings.TrimSpace(item.PubTime)
}

func (s *State) dynamicSelectedCount() int {
	count := 0
	// Read in a view, as the toolbar does: makes the rows' signals.
	for _, item := range s.dynamic.items.Data.Items {
		if s.dynamicSelection(item.Bvid).Get() {
			count++
		}
	}

	return count
}

// dynamicSelection is a dynamic row's picked state, shared by the row and the
// toolbar that counts it.
func (s *State) dynamicSelection(bvid string) *ui.Signal[bool] {
	if s.dynamic.picked[bvid] == nil {
		s.dynamic.picked[bvid] = ui.NewSignal(false)
	}

	return s.dynamic.picked[bvid]
}

// clearDynamicSelection unpicks every row; the toolbar follows the signals.
func (s *State) clearDynamicSelection() {
	for _, picked := range s.dynamic.picked {
		picked.Set(false)
	}
}

func (s *State) stageSelectedDynamics(navigate func(string)) {
	if s.dynamicSelectedCount() == 0 {
		return
	}
	for _, item := range s.dynamic.items.Data.Items {
		if s.dynamicSelection(item.Bvid).Get() {
			s.stageDynamic(item)
		}
	}
	s.clearDynamicSelection()
	navigate("/bilibili/download")
}

// Schedule one page after a scroll approaches the end. A short first page
// fills automatically too; the limit keeps empty feeds from polling forever.
func (s *State) maybeAutoLoadDynamics() {
	maybeAutoLoadFeed(s, &s.dynamic.feed, "dynamic-videos", "dynamic",
		func() string { return s.dynamic.offset }, func() bool { return s.dynamic.offset != "" },
		func() { s.loadDynamics(true) },
	)
}

func (s *State) dynamicPage(navigate func(string)) {
	ui.Show(
		func() bool {
			s.resourceRevision.Get()
			return s.auth.loggedIn || s.api == nil
		},
		func() {
			s.dynamicToolbar(navigate)
			s.dynamicVideos(navigate)
		},
		func() { s.requiresLogin(navigate) },
	)
}

func (s *State) dynamicToolbar(navigate func(string)) {
	selected := ui.NewMemo(func() int {
		s.resourceRevision.Get()
		return s.dynamicSelectedCount()
	})
	panel("动态工具栏", func() {
		ui.Row().Style(tokens.LibraryHeader).Children(func() {
			ui.Text("关注动态").
				Style(mygostyle.Width(mygostyle.MaxContent), mygostyle.NoShrink(true), mygostyle.SingleLine(true), mygostyle.FontWeight(mygostyle.Weight(tokens.WeightSemibold)))
			ui.Text(func() string {
				s.resourceRevision.Get()
				return fmt.Sprintf("已加载 %d 个 · 已选 %d 个", len(s.dynamic.items.Data.Items), selected.Get())
			}).Style(tokens.FlexFillX, mygostyle.SingleLine(true), tokens.Metadata())
			button("刷新", components.ButtonOptions{
				Variant: components.ButtonOutline, Icon: icons.Must("refresh-cw"),
				LoadingFn: func() bool {
					s.resourceRevision.Get()
					return s.dynamic.items.Loading
				},
			}).Style(mygostyle.Height(32), mygostyle.NoShrink(true)).
				OnClick(func() { s.loadDynamics(false) })

			ui.Show(func() bool { return selected.Get() > 0 }, func() {
				button("清空选择", components.ButtonOptions{Variant: components.ButtonGhost}).
					Style(mygostyle.Height(32)).OnClick(s.clearDynamicSelection)
			})
			ui.DynamicOn(selected.Get, func(count int) {
				button(fmt.Sprintf("下载已选 (%d)", count), components.ButtonOptions{Variant: components.ButtonPrimary, Disabled: count == 0}).
					Style(mygostyle.Height(32)).OnClick(func() { s.stageSelectedDynamics(navigate) })
			})
		})
	})
}

func (s *State) dynamicVideos(navigate func(string)) {
	c := ui.Current()
	panel("动态视频列表", func() {
		s.maybeAutoLoadDynamics()
		ui.Show(func() bool {
			s.resourceRevision.Get()
			return len(s.dynamic.items.Data.Items) > 0 && s.dynamic.items.Error == "" && !s.dynamic.items.Loading
		}, func() {
			ui.Column().Style(tokens.FillWidth, tokens.FlexFillY).Children(func() {
				s.dynamicColumns()
				components.ScrollArea(s.scroll("dynamic-videos"), components.ScrollAreaOptions{}, func() {
					ui.Column().Style(tokens.FillWidth, mygostyle.Padding(0, tokens.ScrollbarGutter, 0, 0)).Children(func() {
						feedRows(s,
							func() []model.DynamicArchiveItem { return s.dynamic.items.Data.Items },
							func(item model.DynamicArchiveItem) string { return item.Bvid },
							func(item model.DynamicArchiveItem) { s.dynamicRow(item, navigate) },
						)
					})
				}).Key("dynamic-scroll").Style(tokens.FlexFillY)

				ui.DynamicOn(func() feedFooter { return s.dynamic.footer(s, "dynamic-videos") }, func(status feedFooter) {
					if status.fallback || status.loading || status.failure != "" {
						ui.Column().Key("dynamic-more").Label("动态加载状态").Style(tokens.FillWidth, mygostyle.Padding(tokens.SpaceSmall, tokens.SpaceMedium), mygostyle.Gap(tokens.SpaceSmall), mygostyle.BorderColor(mygostyle.Palette.
							Border), mygostyle.Align(mygostyle.Center), mygostyle.BorderWidth(tokens.BorderWidth, 0, 0, 0)).Children(func() {
							if status.failure != "" {
								s.errorRow(status.failure, func() { s.loadDynamics(true) })
							}
							if status.loading {
								caption("正在加载更多")
							} else if status.fallback && status.failure == "" {
								button("继续加载", components.ButtonOptions{Variant: components.ButtonOutline}).
									Style(mygostyle.Height(32)).OnClick(func() {
									s.dynamic.autoFill = 0
									s.loadDynamics(true)
								})
							}
						})
					}
				})
			})
		}, func() {
			ui.DynamicOn(func() dynamicPlaceholder {
				s.resourceRevision.Get()
				return dynamicPlaceholder{
					loading:     s.dynamic.items.Loading && !s.dynamic.items.Loaded,
					failure:     s.dynamic.items.Error,
					moreFailure: s.dynamic.more.Error,
					searching:   s.dynamic.hasMore || s.dynamic.more.Loading,
					fallback:    s.dynamic.hasMore && (s.runtime.After == nil || s.dynamic.autoFill >= tokens.DynamicAutoFillLimit),
				}
			}, s.dynamicPlaceholder)
		})
	}).Style(mygostyle.Height(func() mygostyle.Length {
		return mygostyle.Px(max(360, c.Size().Get().Height-tokens.TitlebarHeight-2*tokens.PagePadding-tokens.LibraryHeaderHeight-tokens.SpaceMedium-2*tokens.BorderWidth))
	}))
}

type dynamicPlaceholder struct {
	loading, searching, fallback bool
	failure, moreFailure         string
}

func (s *State) dynamicPlaceholder(status dynamicPlaceholder) {
	if status.loading {
		empty("正在加载关注动态", "loader-circle")
		return
	}
	if status.failure != "" {
		ui.Column().Style(tokens.FillWidth, mygostyle.Padding(tokens.SpaceLarge)).Children(func() {
			s.errorRow(status.failure, func() { s.loadDynamics(false) })
		})
		return
	}
	if status.moreFailure != "" {
		empty("加载关注视频动态失败", "circle-alert")
	} else if status.searching {
		empty("正在查找关注视频动态", "loader-circle")
	} else {
		empty("暂无关注视频动态", "play")
	}
	if status.moreFailure != "" {
		ui.Column().Style(tokens.FillWidth, mygostyle.Padding(tokens.SpaceMedium)).Children(func() {
			s.errorRow(status.moreFailure, func() { s.loadDynamics(true) })
		})
	} else if status.fallback {
		ui.Row().Style(tokens.FillWidth, mygostyle.Justify(mygostyle.Center), mygostyle.Padding(tokens.SpaceMedium)).Children(func() {
			button("继续加载", components.ButtonOptions{Variant: components.ButtonOutline}).
				OnClick(func() { s.dynamic.autoFill = 0; s.loadDynamics(true) })
		})
	}
}

func (s *State) dynamicColumns() {
	ui.Row().Style(
		tokens.FillWidth,
		mygostyle.Height(tokens.DynamicColumnsHeight),
		mygostyle.Padding(0, tokens.ScrollbarGutter+tokens.SpaceMedium, 0, tokens.SpaceMedium),
		mygostyle.Gap(tokens.DynamicColumnGap),
		mygostyle.Align(mygostyle.Center),
		mygostyle.Background(mygostyle.Palette.Background),
		mygostyle.BorderColor(mygostyle.Palette.Border),
		tokens.Metadata(),
		mygostyle.FontWeight(mygostyle.Weight(tokens.WeightSemibold)),
		mygostyle.BorderWidth(0, 0, tokens.BorderWidth, 0),
	).Children(func() {
		ui.Text("视频").Style(mygostyle.Grow(1))
		ui.Text("作者").Style(mygostyle.Width(tokens.DynamicAuthorWidth), mygostyle.NoShrink(true))
		ui.Text("时间").Style(mygostyle.Width(tokens.DynamicTimeWidth), mygostyle.NoShrink(true))
		ui.Text("操作").Style(mygostyle.Width(tokens.DynamicActionWidth), mygostyle.NoShrink(true), mygostyle.TextAlign(mygostyle.End))
	})
}

func (s *State) dynamicRow(item model.DynamicArchiveItem, navigate func(string)) {
	title := item.Title
	if title == "" {
		title = "未命名视频"
	}
	valid := strings.HasPrefix(item.Bvid, "BV")
	// Read the signal first: a row that cannot be picked still follows it.
	picked := func() bool { return s.dynamicSelection(item.Bvid).Get() && valid }
	row := ui.ButtonBase().
		Label(func() string {
			if picked() {
				return "取消选择动态视频：" + title
			}

			return "选择动态视频：" + title
		}).
		Style(tokens.FillWidth,
			mygostyle.MinHeight(tokens.DynamicRowHeight),
			mygostyle.Padding(tokens.SpaceSmall, tokens.SpaceMedium),
			mygostyle.Gap(tokens.DynamicColumnGap),
			mygostyle.Align(mygostyle.Center),
			mygostyle.BorderColor(mygostyle.Palette.Border.Alpha(.5)),
			mygostyle.Cursor(mygostyle.CursorPointer),
			mygostyle.BorderWidth(0, 0, tokens.BorderWidth, 0)).Disabled(!valid && item.Mid <= 0)
	row.Children(func() {
		ui.Row().
			Style(tokens.FlexFillX, mygostyle.Gap(tokens.SpaceMedium), mygostyle.Align(mygostyle.Center)).
			Children(func() {
				length := item.DurationText
				if length == "" {
					length = "--:--"
				}
				ui.Box().Style(mygostyle.Width(tokens.DynamicThumbWidth), mygostyle.Height(tokens.DynamicThumbHeight), mygostyle.NoShrink(true)).Children(func() {
					s.mediaThumbnail(item.Cover, length, 0, 0)
				})
				ui.Column().Style(tokens.FlexFillX, mygostyle.Gap(4)).Children(func() {
					ui.Text(title).Style(tokens.MediaTitle)
					ui.Text(item.Bvid).Style(tokens.FillWidth, mygostyle.SingleLine(true), tokens.Metadata())
				})
			})
		author := item.AuthorName
		if author == "" {
			author = "未知 UP"
		}
		if item.Mid > 0 {
			authorPath := navigation.BilibiliAuthorPath(uint64(item.Mid))
			ui.Row().Style(mygostyle.Width(tokens.DynamicAuthorWidth), mygostyle.NoShrink(true), mygostyle.MinWidth(0), mygostyle.Overflow(mygostyle.Clip)).Children(func() {
				link := ui.ButtonBase().Key("author").Label("进入 UP 主主页："+author).Style(tokens.MediaAuthorLink, mygostyle.Overflow(mygostyle.Clip))

				link.Children(func() { ui.Text(author).Style(mygostyle.SingleLine(true), mygostyle.MaxWidth(mygostyle.Percent(100))) }).
					OnClick(func() { navigate(authorPath) })
			})
		} else {
			ui.Text(author).Style(mygostyle.Width(tokens.DynamicAuthorWidth), mygostyle.NoShrink(true), mygostyle.SingleLine(true), mygostyle.TextColor(mygostyle.Palette.TextMuted))
		}
		ui.Text(dynamicTime(item)).Style(
			mygostyle.Width(tokens.DynamicTimeWidth),
			mygostyle.NoShrink(true),
			mygostyle.SingleLine(true),
			tokens.Metadata(),
		)
		ui.Row().Style(mygostyle.Width(tokens.DynamicActionWidth), mygostyle.NoShrink(true), mygostyle.Justify(mygostyle.End)).Children(func() {
			one := button("下载", components.ButtonOptions{Variant: components.ButtonPrimary, Label: "下载视频：" + title, Disabled: !valid}).Style(mygostyle.Height(30))

			one.OnClick(func() {
				s.stageDynamic(item)
				navigate("/bilibili/download")
			})
		})
	})
	row.Style(
		mygostyle.When(picked, mygostyle.Background(mygostyle.Palette.Selection), mygostyle.BorderColor(mygostyle.Palette.Accent), mygostyle.BorderWidth(0, 0, tokens.BorderEmphasis, 0)),
		mygostyle.When(func() bool { return valid && !picked() }, mygostyle.Hover(mygostyle.Background(mygostyle.Palette.SurfaceHover))),
	)
	row.OnClick(func() {
		if valid {
			s.dynamicSelection(item.Bvid).Update(func(v bool) bool { return !v })
		}
	})
}
