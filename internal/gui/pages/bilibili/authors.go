package bilibili

import (
	"fmt"
	"strconv"
	"strings"

	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kamiertop/videodown/bilibili/model"
	"github.com/kamiertop/videodown/internal/gui/components"
	"github.com/kamiertop/videodown/internal/gui/icons"
	"github.com/kamiertop/videodown/internal/gui/navigation"
	"github.com/kamiertop/videodown/internal/gui/tokens"
)

// followsState 是“UP 主”页关注列表的分页状态：list 随滚动持续追加，
// page 记录已连续加载的页数，退出登录后从第一页重新开始。
type followsState struct {
	list resource[model.FollowData]
	page int
}

// authorState 是单个 UP 主主页的完整状态：资料、投稿、合集/系列列表与
// 当前选中的合集/系列，以及各自的页码。target 是输入框里的原始解析目标。
type authorState struct {
	target         string
	info           resource[model.UserInfoData]
	uploads        resource[model.VideoListData]
	lists          resource[model.SeasonsSeriesData]
	seasonVideos   resource[model.SeasonsArchivesData]
	seriesVideos   resource[model.SeriesArchivesData]
	tab            string
	uploadsPage    int
	listPage       int
	seasonPage     int
	seriesPage     int
	selectedSeason int
	selectedSeries int
}

func (s *State) authors(navigate func(string)) {
	if s.requiresLogin(navigate) {
		return
	}
	// 顶部工具栏固定不随列表滚动；内边距收紧一档，给列表多留高度。
	panel("UP 主工具栏", func() {
		ui.Row().
			Style(tokens.Toolbar).
			Children(func() {
				// The toolbar keeps its text input, so it is built once per
				// route rather than rebuilt as a load ends: what changes in it
				// follows the revision.
				ui.Text(func() string {
					s.resourceRevision.Get()
					return fmt.Sprintf("我的关注 · %d", s.follows.list.Data.Total)
				}).Style(mygostyle.Width(mygostyle.MaxContent), mygostyle.SingleLine(true), mygostyle.FontWeight(mygostyle.Weight(tokens.WeightSemibold)), mygostyle.NoShrink(true))
				button(
					"刷新",
					components.ButtonOptions{Variant: components.ButtonOutline, Icon: icons.Must("refresh-cw"), LoadingFn: s.followsLoading, Disabled: s.api == nil},
				).Style(mygostyle.NoShrink(true)).OnClick(func() { s.loadFollows(false) })
				ui.Spacer()
				textInput(
					s.authorInput,
					"UP 主 UID 或空间链接",
					"输入 UP 主 mid / 空间链接",
					func() { s.findAuthor(s.authorInput.Get(), navigate) }, true,
				).Style(mygostyle.Width(450), mygostyle.MinWidth(0))

				button("解析",
					components.ButtonOptions{LoadingFn: s.authorLoading, Disabled: s.api == nil},
				).OnClick(func() { s.findAuthor(s.authorInput.Get(), navigate) })
			})
	})
	ui.DynamicOn(s.resourceRevision.Get, func(_ uint64) {
		s.errorRow(s.author.info.Error, func() { s.findAuthor(s.authorInput.Get(), navigate) })
	})
	s.authorFollowResults(navigate)
}

// followsLoading is whether the follow list loads, for the UP 主 toolbar's
// refresh button to follow.
func (s *State) followsLoading() bool {
	s.resourceRevision.Get()
	return s.follows.list.Loading
}

// authorLoading is whether the UP 主 the toolbar's input names is looked up.
func (s *State) authorLoading() bool {
	s.resourceRevision.Get()
	return s.author.info.Loading
}

func (s *State) authorFollowResults(navigate func(string)) {
	ui.DynamicOn(s.resourceRevision.Get, func(_ uint64) {
		s.errorRow(s.follows.list.Error, func() { s.loadFollows(s.follows.list.Loaded) })
	})
	panel("关注列表", func() {
		components.ScrollArea(s.scroll(followsScrollKey), components.ScrollAreaOptions{Label: "关注列表区域"}, func() {
			ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Gap(tokens.SpaceMedium), mygostyle.Padding(tokens.SpaceSmall, tokens.SpaceMedium, tokens.SpaceMedium)).Children(func() {
				ui.Box().
					Style(mygostyle.Dynamic(func() mygostyle.Attr { return mygostyle.Columns(mygostyle.Repeat(authorColumns(), mygostyle.Fr(1))) }), mygostyle.Width(mygostyle.Fill), mygostyle.Gap(tokens.SpaceMedium)).
					Children(func() {
						ui.For(func() []model.FollowDataList {
							s.resourceRevision.Get()
							return s.follows.list.Data.List
						}, func(author model.FollowDataList) int64 { return author.Mid }, func(author model.FollowDataList) {
							s.authorCard(author, navigate)
						})
					})
				ui.DynamicOn(s.resourceRevision.Get, func(_ uint64) {
					if len(s.follows.list.Data.List) == 0 {
						if s.follows.list.Loading {
							components.Spinner(components.SpinnerOptions{Size: 16, Label: "正在加载关注列表", ShowLabel: true})
						} else {
							empty("暂无关注列表", "user")
						}

						return
					}
					// 下拉到底部自动追加下一页，不再用整页替换的翻页按钮。
					if s.follows.list.Loading {
						components.Spinner(components.SpinnerOptions{Size: 16, Label: "正在加载关注", ShowLabel: true})
					} else if len(s.follows.list.Data.List) < s.follows.list.Data.Total {
						caption(fmt.Sprintf("已加载 %d / %d 位 UP 主，滚动到底部自动加载", len(s.follows.list.Data.List), s.follows.list.Data.Total))
						const key = "author-follows"
						if s.autoPageFallback(key, followsScrollKey) && s.follows.list.Error == "" {
							button("继续加载", components.ButtonOptions{Variant: components.ButtonOutline}).OnClick(func() {
								s.continueAutoPage(key, func() { s.loadFollows(true) })
							})
						}
					} else {
						caption(fmt.Sprintf("已加载全部 %d 位 UP 主", s.follows.list.Data.Total))
					}
				})
			})
		}).Key(followsScrollKey).Style(tokens.FlexFill)
	}).Style(tokens.FlexFillY)
	ui.DynamicOn(s.resourceRevision.Get, func(_ uint64) { s.maybeMoreAuthorFollows() })
}

func authorColumns() int {
	c := ui.Current()
	width := c.Size().Get().Width
	available := width - tokens.PlatformNavWidth - 2*tokens.PagePadding - 2*tokens.SpaceMedium
	columns := int((available + tokens.SpaceMedium) / (tokens.AuthorCardMinWidth + tokens.SpaceMedium))

	return max(1, min(tokens.AuthorGridMaxColumns, columns))
}

func (s *State) authorDetail(navigate func(string), goBack func()) {
	profile := s.author.info.Data
	panel("UP 主信息", func() {
		ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Padding(tokens.AuthorDetailPaddingY, tokens.AuthorDetailPaddingX), mygostyle.Gap(tokens.AuthorDetailGap)).
			Children(func() {
				s.image(profile.Face, tokens.AuthorDetailAvatarSize, tokens.AuthorDetailAvatarSize, true)
				ui.Column().Style(tokens.FlexFillX, mygostyle.Gap(2)).Children(func() {
					ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Gap(tokens.SpaceSmall)).Children(func() {
						ui.Text(profile.Name).Style(mygostyle.FontWeight(mygostyle.Weight(tokens.WeightBold)), mygostyle.MaxLines(1))
						caption(fmt.Sprintf("Lv.%d", profile.Level))
						if profile.IsFollowed {
							caption("已关注")
						}
					})
					if strings.TrimSpace(profile.Sign) != "" {
						ui.Text(profile.Sign).Style(mygostyle.Width(mygostyle.Fill), mygostyle.MaxLines(1), mygostyle.TextColor(mygostyle.Palette.TextMuted))
					}
				})
				button("返回", components.ButtonOptions{Variant: components.ButtonOutline, Icon: icons.Must("chevron-left")}).OnClick(goBack)
			})
	})
	s.authorContentControls(navigate)
	components.ScrollArea(s.scroll(fmt.Sprintf("author-videos/%d", profile.Mid)),
		components.ScrollAreaOptions{Label: "UP 主视频区域"}, func() {
			ui.DynamicOn(s.resourceRevision.Get, func(_ uint64) {
				leftPadding := tokens.ScrollbarGutter
				if s.author.tab == "lists" {
					leftPadding = 0
				}
				ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Padding(0, tokens.ScrollbarGutter, 0, leftPadding), mygostyle.Gap(tokens.SpaceMedium)).Children(s.authorVideoContent)
				s.maybeAutoAuthorVideos(profile.Mid)
				s.maybeAutoAuthorLists(profile.Mid)
			})
		}).Key("author-videos-scroll").Style(tokens.FlexFill)
}

func (s *State) authorVideoContent() {
	s.stagingNotice()
	s.errorRow(s.stage.error, nil)
	switch {
	case s.author.tab == "uploads":
		if len(s.author.uploads.Data.List.Vlist) == 0 {
			if s.author.uploads.Loading {
				caption("正在加载投稿")
			} else {
				empty("暂无投稿", "play")
			}

			return
		}
		ui.Box().
			Style(mygostyle.Dynamic(func() mygostyle.Attr { return mygostyle.Columns(mygostyle.Repeat(s.columns(false), mygostyle.Fr(1))) }), mygostyle.Width(mygostyle.Fill), mygostyle.Gap(tokens.SpaceMedium)).
			Children(func() {
				for _, video := range s.author.uploads.Data.List.Vlist {
					s.mediaCard(video.Bvid, video.Title, video.Pic, video.Author, video.Length, video.Play, video.VideoReview, video.Created)
				}
			})
		if s.author.uploads.Loading {
			caption("正在加载投稿")
		}
		s.errorRow(s.author.uploads.Error, func() { s.loadUploads(max(1, s.author.uploadsPage+1), s.author.uploads.Loaded) })
		if len(s.author.uploads.Data.List.Vlist) < s.author.uploads.Data.Page.Count {
			key := fmt.Sprintf("author-videos/%d", s.author.info.Data.Mid)
			if s.autoPageFallback(key, key) && s.author.uploads.Error == "" && !s.author.uploads.Loading {
				button("继续加载", components.ButtonOptions{Variant: components.ButtonOutline}).OnClick(func() {
					s.continueAutoPage(key, func() { s.loadUploads(s.author.uploadsPage+1, true) })
				})
			}
		}
	default:
		s.authorListsView()
	}
}

func (s *State) authorListsView() {
	ui.Dynamic(func() {
		c := ui.Current()
		lists := s.author.lists.Data.ItemsLists
		validLists := 0
		for _, item := range lists.SeasonsList {
			if item.Meta.SeasonId > 0 {
				validLists++
			}
		}
		for _, item := range lists.SeriesList {
			if item.Meta.SeriesId > 0 {
				validLists++
			}
		}
		if validLists == 0 {
			s.authorListsEmpty()
			return
		}
		minHeight := func() mygostyle.Length {
			size := c.Size().Get()
			offset := tokens.AuthorListViewportOffsetWide
			if size.Width < tokens.AuthorControlsDownloadBreakpoint {
				offset = tokens.AuthorListViewportOffsetCompact
			}

			return mygostyle.Px(max(320, size.Height-offset))
		}
		ui.Row().
			Style(tokens.FullWidth, mygostyle.MinHeight(minHeight), mygostyle.Gap(tokens.SpaceMedium), mygostyle.Align(mygostyle.Stretch)).
			Children(func() {
				panel("合集与系列", func() {
					ui.Column().Style(mygostyle.Width(tokens.AuthorListWidth), mygostyle.Padding(tokens.SpaceSmall), mygostyle.Gap(6)).Children(func() {
						ui.Row().Style(mygostyle.Width(mygostyle.Fill)).Children(func() {
							ui.Text("列表").Style(mygostyle.Grow(1), mygostyle.FontWeight(mygostyle.Weight(tokens.WeightSemibold)))
							button("",
								components.ButtonOptions{Variant: components.ButtonGhost, Icon: icons.Must("refresh-cw"), Label: "刷新合集与系列"},
							).Style(mygostyle.Width(30), mygostyle.Height(30), mygostyle.Padding(0)).
								OnClick(func() { s.loadAuthorLists(1, false) })
						})
						s.errorRow(s.author.lists.Error, func() {
							if s.author.lists.Loaded {
								s.loadAuthorLists(s.author.listPage+1, true)
							} else {
								s.loadAuthorLists(1, false)
							}
						})
						for _, item := range lists.SeasonsList {
							if item.Meta.SeasonId <= 0 {
								continue
							}
							name := item.Meta.Title
							if name == "" {
								name = item.Meta.Name
							}
							authorListItem(name, "合集", item.Meta.Total,
								item.Meta.SeasonId == s.author.selectedSeason, func() { s.loadSeason(item.Meta.SeasonId, 1, false) })
						}
						for _, item := range lists.SeriesList {
							if item.Meta.SeriesId <= 0 {
								continue
							}
							authorListItem(item.Meta.Name, "系列", item.Meta.Total,
								item.Meta.SeriesId == s.author.selectedSeries, func() { s.loadSeries(item.Meta.SeriesId, 1, false) })
						}
						if s.author.lists.Loading {
							caption("正在加载列表")
						}
						if len(lists.SeasonsList)+len(lists.SeriesList) < lists.Page.Total {
							key := fmt.Sprintf("author-lists/%d", s.author.info.Data.Mid)
							scrollKey := fmt.Sprintf("author-videos/%d", s.author.info.Data.Mid)
							if s.autoPageFallback(key, scrollKey) && s.author.lists.Error == "" && !s.author.lists.Loading {
								button("继续加载", components.ButtonOptions{Variant: components.ButtonOutline}).
									Style(mygostyle.Width(mygostyle.Fill)).
									OnClick(func() {
										s.continueAutoPage(key, func() { s.loadAuthorLists(s.author.listPage+1, true) })
									})
							}
						}
					})
				}).Style(mygostyle.NoShrink(true))
				ui.Column().Style(tokens.FlexFillX, mygostyle.Gap(tokens.SpaceMedium)).Children(func() {
					switch {
					case s.author.selectedSeason != 0:
						s.authorSeason()
					case s.author.selectedSeries != 0:
						s.authorSeries()
					default:
						empty("选择一个合集或系列", "folder")
					}
				})
			})
	})
}

func authorListItem(name, kind string, count int, selected bool, onClick func()) {
	background, border := mygostyle.Palette.Surface, mygostyle.Palette.Border.Alpha(.35)
	iconBackground, iconColor := mygostyle.Palette.Background, mygostyle.Palette.TextMuted
	badgeBackground, badgeColor := mygostyle.Palette.Background, mygostyle.Palette.TextMuted
	if selected {
		background, border = mygostyle.Palette.Selection, mygostyle.Palette.Accent.Alpha(.65)
		iconBackground, iconColor = mygostyle.Palette.Accent.Alpha(.15), mygostyle.Palette.Accent
		badgeBackground, badgeColor = mygostyle.Palette.Accent.Alpha(.12), mygostyle.Palette.Accent
	}
	entry := ui.ButtonBase().Label(kind+" · "+name).Style(
		libraryListEntry, mygostyle.Height(tokens.AuthorListItemHeight), mygostyle.Padding(6, tokens.SpaceSmall),
		mygostyle.Background(background), mygostyle.BorderColor(border),
	)
	if !selected {
		entry.Style(libraryListHover)
	}
	entry.Children(func() {
		iconName := "folder"
		if kind == "系列" {
			iconName = "list"
		}
		ui.Box().
			Style(mygostyle.Width(tokens.AuthorListIconSize), mygostyle.Height(tokens.AuthorListIconSize), mygostyle.NoShrink(true), mygostyle.Radius(tokens.RadiusControl), mygostyle.BorderWidth(tokens.BorderWidth), mygostyle.BorderColor(border), mygostyle.Background(iconBackground), mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center)).
			Children(func() {
				ui.Icon(icons.Must(iconName)).Style(mygostyle.Width(17), mygostyle.Height(17), mygostyle.TextColor(iconColor))
			})

		ui.Column().Style(tokens.FlexFillX, mygostyle.Gap(1)).Children(func() {
			title := ui.Text(name).Style(mygostyle.Width(mygostyle.Fill), mygostyle.SingleLine(true), mygostyle.FontWeight(mygostyle.Weight(tokens.WeightSemibold)))
			if selected {
				title.Style(mygostyle.TextColor(mygostyle.Palette.Accent))
			}
			ui.Text(kind).Style(mygostyle.Width(mygostyle.Fill), mygostyle.SingleLine(true), mygostyle.TextColor(mygostyle.Palette.TextMuted))
		})
		ui.Row().Style(
			mygostyle.MinWidth(28),
			mygostyle.Height(24),
			mygostyle.NoShrink(true),
			mygostyle.Padding(0, 6),
			mygostyle.Radius(12),
			mygostyle.Background(badgeBackground),
			mygostyle.Justify(mygostyle.Center),
		).Children(func() {
			ui.Text(strconv.Itoa(count)).Style(mygostyle.SingleLine(true), mygostyle.FontWeight(mygostyle.Weight(tokens.WeightSemibold)), mygostyle.TextColor(badgeColor))
		})
	}).OnClick(onClick)
}

func (s *State) authorListsEmpty() {
	panel("合集与系列空状态", func() {
		ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Grow(1), mygostyle.MinHeight(320), mygostyle.Padding(tokens.SpaceXLarge), mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center), mygostyle.Gap(tokens.SpaceMedium)).Children(func() {
			switch {
			case s.author.lists.Loading:
				components.Spinner(components.SpinnerOptions{Size: 32})
				caption("正在加载合集与系列")
			case s.author.lists.Error != "":
				ui.Icon(icons.Must("folder")).Style(mygostyle.Width(36), mygostyle.Height(36), mygostyle.TextColor(mygostyle.Palette.TextMuted))
				ui.Text(s.author.lists.Error).Style(mygostyle.MaxLines(2), mygostyle.TextAlign(mygostyle.Center), mygostyle.TextColor(mygostyle.Palette.Danger))
				button("重试", components.ButtonOptions{Variant: components.ButtonOutline}).OnClick(func() { s.loadAuthorLists(1, false) })
			default:
				ui.Icon(icons.Must("folder")).Style(mygostyle.Width(36), mygostyle.Height(36), mygostyle.TextColor(mygostyle.Palette.TextMuted))
				ui.Text("暂无合集或系列").Style(mygostyle.FontWeight(mygostyle.Weight(tokens.WeightSemibold)))
				button("查看投稿", components.ButtonOptions{Variant: components.ButtonOutline}).OnClick(func() {
					s.author.tab = "uploads"
					s.refreshResources()
				})
			}
		})
	}).Style(mygostyle.Grow(1))
}

func (s *State) authorVideoKeys() []string {
	var keys []string
	switch {
	case s.author.tab == "uploads":
		for _, v := range s.author.uploads.Data.List.Vlist {
			if strings.HasPrefix(v.Bvid, "BV") {
				keys = append(keys, v.Bvid)
			}
		}
	case s.author.selectedSeason != 0:
		for _, v := range s.author.seasonVideos.Data.Archives {
			if strings.HasPrefix(v.Bvid, "BV") {
				keys = append(keys, v.Bvid)
			}
		}
	case s.author.selectedSeries != 0:
		for _, v := range s.author.seriesVideos.Data.Archives {
			if strings.HasPrefix(v.Bvid, "BV") {
				keys = append(keys, v.Bvid)
			}
		}
	}

	return keys
}

func (s *State) authorContentControls(navigate func(string)) {
	ui.Dynamic(func() {
		s.resourceRevision.Get()
		c := ui.Current()
		loaded, total := len(s.author.uploads.Data.List.Vlist), s.author.uploads.Data.Page.Count
		if s.author.tab == "lists" {
			loaded, total = 0, 0
			if s.author.selectedSeason != 0 {
				loaded, total = len(s.author.seasonVideos.Data.Archives), s.author.seasonVideos.Data.Page.Total
			} else if s.author.selectedSeries != 0 {
				loaded, total = len(s.author.seriesVideos.Data.Archives), s.author.seriesVideos.Data.Page.Total
			}
		}
		keys := s.authorVideoKeys()
		selected := 0
		// Count through the accessors: the toolbar is built before the cards
		// make their signals, and must follow them.
		for _, key := range keys {
			if s.selection(key).Get() {
				selected++
			}
		}
		all := len(keys) > 0 && selected == len(keys)
		tabs := func() {
			for _, tab := range []struct{ id, label string }{{"uploads", "投稿"}, {"lists", "合集 / 系列"}} {
				variant := components.ButtonSecondary
				if s.author.tab == tab.id {
					variant = components.ButtonPrimary
				}
				button(tab.label, components.ButtonOptions{Variant: variant}).Style(mygostyle.MinWidth(104), mygostyle.Height(tokens.InputHeight), mygostyle.FontWeight(mygostyle.Weight(tokens.WeightSemibold)), mygostyle.NoShrink(true)).OnClick(func() {
					if s.author.tab != tab.id {
						videoKey := fmt.Sprintf("author-videos/%d", s.author.info.Data.Mid)
						listKey := fmt.Sprintf("author-lists/%d", s.author.info.Data.Mid)
						s.resetAutoPage(videoKey, videoKey)
						s.resetAutoPage(listKey, videoKey)
						s.author.tab = tab.id
						s.selected = resetSelection(s.selected)
					}
					if tab.id == "lists" && !s.author.lists.Loaded {
						s.loadAuthorLists(1, false)
					}
					// The page is rebuilt from the revision, as after a load.
					s.refreshResources()
				})
			}
			if loaded > 0 || total > 0 {
				caption(fmt.Sprintf("已加载 %d/%d", loaded, max(loaded, total)))
			}
		}
		actions := func() {
			if len(keys) > 0 {
				label := "全选"
				if all {
					label = "取消全选"
				}
				button(label, components.ButtonOptions{Variant: components.ButtonGhost}).OnClick(func() {
					for _, key := range keys {
						s.selection(key).Set(!all)
					}
				})
				button(fmt.Sprintf("下载已选 (%d)", selected), components.ButtonOptions{Variant: components.ButtonOutline, Disabled: selected == 0}).OnClick(func() {
					if s.stageSelectedAuthorVideos() == 0 {
						return
					}
					for _, key := range keys {
						s.selection(key).Set(false)
					}
					navigate("/bilibili/download")
				})
			}
		}
		downloadControls := func() {
			button("一键下载全部", components.ButtonOptions{Variant: components.ButtonPrimary, Disabled: len(keys) == 0 || s.api == nil || s.downloadBackend == nil}).OnClick(func() { s.downloadAllAuthor(navigate) })
		}

		panel("UP 主内容操作", func() {
			compact := func() bool { return c.Size().Get().Width < tokens.AuthorControlsDownloadBreakpoint }
			ui.Column().Style(tokens.FullWidth, mygostyle.Padding(tokens.SpaceMedium), mygostyle.Gap(tokens.SpaceSmall)).Children(func() {
				ui.Row().Style(tokens.FullWidth, mygostyle.Gap(tokens.SpaceSmall), mygostyle.Align(mygostyle.Center)).Children(func() {
					tabs()
					ui.Spacer()
					actions()
					ui.Show(func() bool { return !compact() }, downloadControls)
				})
				ui.Show(compact, func() {
					ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Gap(tokens.SpaceSmall)).Children(func() {
						ui.Spacer()
						downloadControls()
					})
				})
			})
		})
	})
}

func (s *State) authorSeason() {
	ui.Box().Style(mygostyle.Dynamic(func() mygostyle.Attr { return mygostyle.Columns(mygostyle.Repeat(s.columns(true), mygostyle.Fr(1))) }), mygostyle.Width(mygostyle.Fill), mygostyle.Gap(tokens.SpaceMedium)).Children(func() {
		for _, video := range s.author.seasonVideos.Data.Archives {
			s.mediaCard(video.Bvid, video.Title, video.Pic, s.author.info.Data.Name, duration(video.Duration), video.Stat.View, video.Stat.Danmaku, video.Pubdate)
		}
	})
	if s.author.seasonVideos.Loading {
		caption("正在加载合集视频")
	}
	s.errorRow(s.author.seasonVideos.Error, func() {
		s.loadSeason(s.author.selectedSeason, max(1, s.author.seasonPage+1), s.author.seasonVideos.Loaded)
	})
	if len(s.author.seasonVideos.Data.Archives) == 0 && !s.author.seasonVideos.Loading {
		empty("暂无合集视频", "play")
	}
	if len(s.author.seasonVideos.Data.Archives) < s.author.seasonVideos.Data.Page.Total {
		key := fmt.Sprintf("author-videos/%d", s.author.info.Data.Mid)
		if s.autoPageFallback(key, key) && s.author.seasonVideos.Error == "" && !s.author.seasonVideos.Loading {
			button("继续加载", components.ButtonOptions{Variant: components.ButtonOutline}).OnClick(func() {
				s.continueAutoPage(key, func() { s.loadSeason(s.author.selectedSeason, s.author.seasonPage+1, true) })
			})
		}
	}
}

func (s *State) authorSeries() {
	ui.Box().Style(mygostyle.Dynamic(func() mygostyle.Attr { return mygostyle.Columns(mygostyle.Repeat(s.columns(true), mygostyle.Fr(1))) }), mygostyle.Width(mygostyle.Fill), mygostyle.Gap(tokens.SpaceMedium)).Children(func() {
		for _, video := range s.author.seriesVideos.Data.Archives {
			s.mediaCard(video.Bvid, video.Title, video.Pic, s.author.info.Data.Name, duration(video.Duration), video.Stat.View, video.Stat.Danmaku, video.PubDate)
		}
	})
	if s.author.seriesVideos.Loading {
		caption("正在加载系列视频")
	}
	s.errorRow(s.author.seriesVideos.Error, func() {
		s.loadSeries(s.author.selectedSeries, max(1, s.author.seriesPage+1), s.author.seriesVideos.Loaded)
	})
	if len(s.author.seriesVideos.Data.Archives) == 0 && !s.author.seriesVideos.Loading {
		empty("暂无系列视频", "play")
	}
	if len(s.author.seriesVideos.Data.Archives) < s.author.seriesVideos.Data.Page.Total {
		key := fmt.Sprintf("author-videos/%d", s.author.info.Data.Mid)
		if s.autoPageFallback(key, key) && s.author.seriesVideos.Error == "" && !s.author.seriesVideos.Loading {
			button("继续加载", components.ButtonOptions{Variant: components.ButtonOutline}).OnClick(func() {
				s.continueAutoPage(key, func() { s.loadSeries(s.author.selectedSeries, s.author.seriesPage+1, true) })
			})
		}
	}
}

// The card itself is the control, keeping pointer and keyboard activation on
// the same target. Reserve hint space so hover never moves the grid.
func (s *State) authorCard(author model.FollowDataList, navigate func(string)) {
	card := ui.ButtonBase().Label("进入"+author.Uname+"的主页").
		Style(mygostyle.Direction(mygostyle.Vertical), mygostyle.AlignSelf(mygostyle.Stretch), mygostyle.MinWidth(0), mygostyle.Padding(tokens.AuthorCardPadding), mygostyle.Gap(tokens.AuthorCardGap), mygostyle.Align(mygostyle.Center), mygostyle.Overflow(mygostyle.Clip), mygostyle.Radius(tokens.RadiusPanel), mygostyle.BorderWidth(tokens.BorderEmphasis), mygostyle.BorderColor(mygostyle.Palette.
			Border.Alpha(.7)), mygostyle.Background(mygostyle.Palette.
			Surface), mygostyle.TextColor(mygostyle.Palette.
			Text))
	hover := ui.NewSignal(false)
	card.OnHover(hover.Set)
	highlighted := func() bool { return hover.Get() || card.FocusVisible() }
	card.Style(mygostyle.When(highlighted,
		mygostyle.BorderColor(mygostyle.Palette.Accent), mygostyle.Background(mygostyle.Palette.Selection),
		mygostyle.Shadow(mygostyle.BoxShadow{Y: 3, Blur: 12, Color: mygostyle.Palette.Accent.Alpha(.25)})))
	card.Children(func() {
		s.image(author.Face, tokens.AuthorAvatarSize, tokens.AuthorAvatarSize, true)
		ui.Text(author.Uname).Style(mygostyle.Width(mygostyle.Fill), mygostyle.TextAlign(mygostyle.Center), mygostyle.FontWeight(mygostyle.Weight(tokens.WeightSemibold)), mygostyle.MaxLines(1))
		ui.Text(author.Sign).Style(mygostyle.Width(mygostyle.Fill), mygostyle.TextAlign(mygostyle.Center), mygostyle.MaxLines(2), mygostyle.TextColor(mygostyle.Palette.TextMuted))
		ui.Row().Style(tokens.FullWidth, mygostyle.Height(tokens.AuthorHintHeight), mygostyle.Overflow(mygostyle.Clip), mygostyle.Justify(mygostyle.Center), mygostyle.Align(mygostyle.Center), mygostyle.Gap(4)).Children(func() {
			ui.Show(highlighted, func() {
				ui.Text("进入主页").Style(mygostyle.SingleLine(true), mygostyle.MaxLines(1), mygostyle.FontWeight(mygostyle.Weight(tokens.WeightSemibold)), mygostyle.TextColor(mygostyle.Palette.Accent))
				ui.Icon(icons.Must("chevron-right")).Style(mygostyle.Width(16), mygostyle.Height(16), mygostyle.NoShrink(true), mygostyle.TextColor(mygostyle.Palette.Accent))
			})
		})
	}).OnClick(func() {
		if author.Mid > 0 {
			navigate(navigation.BilibiliAuthorPath(uint64(author.Mid)))
		}
	})
}

func (s *State) authorRoute(mid uint64, navigate func(string), goBack func()) {
	ui.Show(func() bool {
		s.resourceRevision.Get()
		return (s.auth.loggedIn || s.api == nil) && s.author.info.Loaded && s.author.info.Data.Mid == mid
	}, func() {
		s.authorDetail(navigate, goBack)
	}, func() {
		ui.DynamicOn(s.resourceRevision.Get, func(_ uint64) {
			if s.requiresLogin(navigate) {
				return
			}
			if s.author.info.Error != "" {
				s.errorRow(s.author.info.Error, func() { s.findAuthor(strconv.FormatUint(mid, 10), nil) })
			} else {
				empty("正在加载 UP 主视频", "loader-circle")
			}
		})
	})
}
