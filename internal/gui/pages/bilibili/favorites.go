package bilibili

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kamiertop/videodown/bilibili/model"
	"github.com/kamiertop/videodown/internal/gui/components"
	"github.com/kamiertop/videodown/internal/gui/icons"
	"github.com/kamiertop/videodown/internal/gui/tokens"
)

// libraryState 是“收藏 / 合集”页的状态：页签、收藏夹目录与选中收藏夹的
// 详情分页，以及合集目录与选中合集的详情分页。
type libraryState struct {
	tab                  string // favorite | collection
	folders              resource[model.FavoritesData]
	folderDetail         resource[model.FavoriteData]
	folderID             int64
	folderPage           int
	collections          resource[model.CollectionData]
	collectionDetail     resource[model.CollectionItemData]
	collectionHasMore    bool
	collectionID         int
	collectionPage       int
	collectionDetailPage int
}

// MyGo retains previous routes. A mounted library always renders its own
// tab, even while another route is active and loading resources.
type libraryView struct {
	*State

	tab string
}

func (s libraryView) favorites(navigate func(string)) {
	ui.Show(func() bool {
		s.resourceRevision.Get()
		return s.auth.loggedIn || s.api == nil
	}, func() { s.libraryPanel(navigate) }, func() { s.requiresLogin(navigate) })
}

func (s libraryView) libraryPanel(navigate func(string)) {
	c := ui.Current()
	panel("我的视频库", func() {
		ui.Row().Style(tokens.FillWidth, mygostyle.Padding(tokens.SpaceSmall), mygostyle.Gap(tokens.SpaceSmall), mygostyle.BorderColor(mygostyle.Palette.Border), mygostyle.BorderWidth(0, 0, tokens.BorderWidth, 0)).Children(func() {
			for _, tab := range []struct{ id, label string }{{"favorite", "收藏夹"}, {"collection", "合集"}} {
				variant := components.ButtonSecondary
				if s.tab == tab.id {
					variant = components.ButtonPrimary
				}
				button(tab.label, components.ButtonOptions{Variant: variant}).Style(mygostyle.MinWidth(84), mygostyle.Height(tokens.InputHeight)).OnClick(func() {
					if s.tab != tab.id {
						navigate("/bilibili/" + tab.id)
					}
				})
			}
		})
		title := "收藏夹"
		if s.tab == "collection" {
			title = "合集"
		}
		count := func() string {
			s.resourceRevision.Get()
			if s.tab == "collection" {
				return strconv.Itoa(s.library.collections.Data.Count)
			}
			return strconv.FormatInt(s.library.folders.Data.Count, 10)
		}
		busy := func() bool {
			s.resourceRevision.Get()
			if s.tab == "collection" {
				return s.library.collections.Loading
			}
			return s.library.folders.Loading
		}
		folderWidth := func() mygostyle.Length {
			if c.Size().Get().Width < tokens.AuthorControlsDownloadBreakpoint {
				return mygostyle.Px(tokens.LibraryListWidth - tokens.SpaceLarge)
			}

			return mygostyle.Px(tokens.LibraryListWidth)
		}
		ui.Row().Key(s.tab).Style(tokens.FillWidth, tokens.FlexFillY, mygostyle.Align(mygostyle.Stretch)).Children(func() {
			ui.Column().Key("folders").Label("视频库分组").Style(mygostyle.Width(folderWidth), mygostyle.NoShrink(true), mygostyle.MinHeight(0), mygostyle.BorderColor(mygostyle.Palette.
				Border), mygostyle.BorderWidth(0, tokens.BorderWidth, 0, 0)).Children(func() {
				ui.Row().Label("视频库列表标题").Style(librarySectionHeader).Children(func() {
					ui.Text(title).Style(mygostyle.FontWeight(mygostyle.Weight(tokens.WeightSemibold)), mygostyle.NoShrink(true))
					ui.Box().Style(mygostyle.MinWidth(28), mygostyle.Height(24), mygostyle.Padding(0, 6), mygostyle.Radius(12), mygostyle.Background(mygostyle.Palette.Accent.Alpha(.12)), tokens.Center).Children(func() {
						ui.Text(count).Style(mygostyle.SingleLine(true), mygostyle.FontSize(tokens.Font(tokens.FontMeta)), mygostyle.FontWeight(mygostyle.Weight(tokens.WeightSemibold)), mygostyle.TextColor(mygostyle.Palette.Accent))
					})
					ui.Spacer()
					button("刷新", components.ButtonOptions{Variant: components.ButtonGhost, Icon: icons.Must("refresh-cw"), Label: "刷新" + title, LoadingFn: busy, Disabled: s.api == nil}).Style(mygostyle.Height(30), mygostyle.Padding(0, 4)).OnClick(func() {
						if s.tab == "collection" {
							s.loadCollections(1, false)
						} else {
							s.loadFavorites()
						}
					})
				})
				components.ScrollArea(s.scroll("folders/"+s.tab), components.ScrollAreaOptions{}, func() {
					ui.Column().Style(tokens.FillWidth, mygostyle.Padding(tokens.SpaceSmall), mygostyle.Gap(4)).Children(func() { s.libraryFolders() })
				}).Key("folders-scroll").Style(tokens.FlexFillY)
				s.maybeAutoLibraryFolders()
			})
			ui.Column().Style(tokens.FlexFill).Children(func() {
				ui.DynamicOn(func() string {
					s.resourceRevision.Get()
					return s.libraryScrollKey()
				}, func(key string) {
					s.libraryHeader(navigate)
					components.ScrollArea(s.scroll(key), components.ScrollAreaOptions{}, func() {
						ui.Column().Style(tokens.FillWidth, mygostyle.Padding(tokens.SpaceMedium, tokens.ScrollbarGutter, tokens.SpaceMedium, tokens.SpaceMedium), mygostyle.Gap(tokens.SpaceMedium)).Children(func() { s.libraryVideos(navigate) })
					}).Key(key).Style(tokens.FlexFillY)
					s.maybeAutoLibraryVideos()
				})
			})
		})
	}).Style(mygostyle.Height(func() mygostyle.Length {
		return mygostyle.Px(max(400, c.Size().Get().Height-tokens.TitlebarHeight-2*tokens.PagePadding-2*tokens.BorderWidth))
	}))
}

func (s libraryView) libraryHeader(navigate func(string)) {
	c := ui.Current()
	compactLayout := ui.NewMemo(func() bool { return c.Size().Get().Width < tokens.AuthorControlsDownloadBreakpoint })
	type heading struct {
		title         string
		total, loaded int
	}
	info := ui.NewMemo(func() heading {
		s.resourceRevision.Get()
		title, total := s.libraryTitleAndTotal(s.tab)
		return heading{title, total, s.currentVideoCount()}
	})
	selectedCount := ui.NewMemo(func() int { s.resourceRevision.Get(); return s.selectedCount() })
	videoKeys := ui.NewMemoFunc(func() []string {
		s.resourceRevision.Get()
		return s.libraryVideoKeys()
	}, slices.Equal[[]string])
	ui.Row().Label("视频库内容标题").Style(librarySectionHeader).Children(func() {
		ui.Row().Style(tokens.FlexFillX, mygostyle.Gap(6), mygostyle.Align(mygostyle.Center)).Children(func() {
			ui.Text(func() string { return info.Get().title }).Style(mygostyle.MinWidth(0), mygostyle.SingleLine(true), mygostyle.FontWeight(mygostyle.Weight(tokens.WeightSemibold)))
			ui.Show(func() bool { h := info.Get(); return h.total > 0 || h.loaded > 0 }, func() {
				ui.Text(func() string {
					h := info.Get()
					total, loaded := h.total, h.loaded
					if compactLayout.Get() {
						return fmt.Sprintf("%d 个 · 已加载 %d", max(total, loaded), loaded)
					}

					return fmt.Sprintf("%d 个视频（已加载 %d）", max(total, loaded), loaded)
				}).Style(mygostyle.NoShrink(true), mygostyle.SingleLine(true), mygostyle.FontSize(tokens.Font(tokens.FontMeta)), mygostyle.TextColor(mygostyle.Palette.Warning))
			})
		})
		ui.Dynamic(func() {
			compact := compactLayout.Get()
			selected := selectedCount.Get()
			keys := videoKeys.Get()
			allSelected := len(keys) > 0 && selected == len(keys)
			label := "全选"
			if allSelected {
				label = "取消全选"
			}
			button(label, components.ButtonOptions{Variant: components.ButtonGhost, Disabled: len(keys) == 0}).Style(mygostyle.Height(32), mygostyle.Padding(0, 6), mygostyle.FontSize(tokens.Font(tokens.FontMeta))).OnClick(func() {
				for _, key := range keys {
					s.selection(key).Set(!allSelected)
				}
			})
			button(fmt.Sprintf("下载已选 (%d)", selected), components.ButtonOptions{Variant: components.ButtonOutline, Disabled: selected == 0}).Style(mygostyle.Height(32), mygostyle.Padding(0, 7), mygostyle.FontSize(tokens.Font(tokens.FontMeta))).OnClick(func() {
				s.stageSelectedLibrary()
				for _, key := range keys {
					s.selection(key).Set(false)
				}
				navigate("/bilibili/download")
			})
			{
				allLabel := "一键下载全部"
				if compact {
					allLabel = "下载全部"
				}
				button(allLabel, components.ButtonOptions{Variant: components.ButtonPrimary, Label: "一键下载全部", Disabled: s.api == nil || len(keys) == 0}).Style(mygostyle.Height(32), mygostyle.Padding(0, 7), mygostyle.FontSize(tokens.Font(tokens.FontMeta))).OnClick(func() { s.stageAllLibrary(navigate) })
			}
		})
	})
}

func (s *State) libraryTitleAndTotal(tab string) (string, int) {
	if tab == "collection" {
		for _, item := range s.library.collections.Data.List {
			if item.ID == s.library.collectionID {
				return item.Title, item.MediaCount
			}
		}

		return "合集", s.collectionTotal()
	}
	for _, item := range s.library.folders.Data.List {
		if item.ID == s.library.folderID {
			return item.Title, int(item.MediaCount)
		}
	}

	return "收藏夹", s.library.folderDetail.Data.Info.MediaCount
}

func (s libraryView) libraryVideoKeys() []string {
	keys := make([]string, 0, s.currentVideoCount())
	if s.tab == "collection" {
		for _, video := range s.library.collectionDetail.Data.Medias {
			if strings.HasPrefix(video.Bvid, "BV") {
				keys = append(keys, video.Bvid)
			}
		}
	} else {
		for _, video := range s.library.folderDetail.Data.Medias {
			bvid := favoriteBvid(video.Bvid, video.BvID)
			if video.Type == 2 && video.Attr != 1 && video.Attr != 9 && strings.HasPrefix(bvid, "BV") {
				keys = append(keys, bvid)
			}
		}
	}

	return keys
}

type libraryGroup struct {
	id       int64
	title    string
	count    int
	selected bool
}

func (s libraryView) libraryGroups() []libraryGroup {
	s.resourceRevision.Get()
	if s.tab == "collection" {
		rows := make([]libraryGroup, 0, len(s.library.collections.Data.List))
		for _, item := range s.library.collections.Data.List {
			rows = append(rows, libraryGroup{int64(item.ID), item.Title, item.MediaCount, item.ID == s.library.collectionID})
		}
		return rows
	}
	rows := make([]libraryGroup, 0, len(s.library.folders.Data.List))
	for _, item := range s.library.folders.Data.List {
		rows = append(rows, libraryGroup{item.ID, item.Title, int(item.MediaCount), item.ID == s.library.folderID})
	}
	return rows
}

func (s libraryView) libraryFolders() {
	collection := s.tab == "collection"
	kind := "收藏夹"
	if collection {
		kind = "合集"
	}
	ui.Show(func() bool { s.resourceRevision.Get(); return collection && s.library.collections.Loading }, func() { caption("正在加载合集列表") })
	ui.Show(func() bool {
		s.resourceRevision.Get()
		if collection {
			return len(s.library.collections.Data.List) == 0
		}
		return len(s.library.folders.Data.List) == 0
	}, func() { caption("暂无" + kind) })
	ui.For(s.libraryGroups, func(g libraryGroup) int64 { return g.id }, func(g libraryGroup) {
		libraryFolder(g.title, kind, g.count, g.selected, func() {
			if collection {
				s.loadCollection(int(g.id), 1, false)
			} else {
				s.loadFavorite(g.id, 1, false)
			}
		})
	})
	ui.DynamicOn(func() string {
		s.resourceRevision.Get()
		if collection {
			return s.library.collections.Error
		}
		return s.library.folders.Error
	}, func(message string) {
		s.errorRow(message, func() {
			if !collection {
				s.loadFavorites()
				return
			}
			if s.library.collections.Loaded {
				s.loadCollections(s.library.collectionPage+1, true)
			} else {
				s.loadCollections(1, false)
			}
		})
	})
	if collection {
		const key = "folders/collection"
		ui.Show(func() bool {
			s.resourceRevision.Get()
			r := &s.library.collections
			return r.Data.HasMore && s.autoPageFallback(key, key) && r.Error == "" && !r.Loading
		}, func() {
			button("继续加载", components.ButtonOptions{Variant: components.ButtonGhost}).OnClick(func() {
				s.continueAutoPage(key, func() { s.loadCollections(s.library.collectionPage+1, true) })
			})
		})
	}
}

func libraryFolder(title, kind string, count int, selected bool, onClick func()) {
	background, border := mygostyle.Palette.Surface, mygostyle.Palette.Border.Alpha(0)
	iconBackground, iconBorder, iconColor := mygostyle.Palette.Background, mygostyle.Palette.Border.Alpha(.7), mygostyle.Palette.Warning.Alpha(.6)
	badgeBackground, badgeColor := mygostyle.Palette.Background, mygostyle.Palette.TextMuted
	if selected {
		background, border = mygostyle.Palette.Selection, mygostyle.Palette.Accent.Alpha(.45)
		iconBackground, iconBorder, iconColor = mygostyle.Palette.Accent.Alpha(.14), mygostyle.Palette.Accent.Alpha(.45), mygostyle.Palette.Accent
		badgeBackground, badgeColor = mygostyle.Palette.Accent.Alpha(.14), mygostyle.Palette.Accent
	}
	entry := ui.ButtonBase().Label("选择"+kind+title).Style(
		libraryListEntry, mygostyle.Height(tokens.LibraryListItemHeight), mygostyle.Padding(0, tokens.SpaceSmall),
		mygostyle.Background(background), mygostyle.BorderColor(border),
	)
	if !selected {
		entry.Style(libraryListHover)
	}
	entry.Children(func() {
		iconName := "star"
		if kind == "合集" {
			iconName = "folder"
		}
		ui.Box().Style(mygostyle.Width(tokens.LibraryListIconSize), mygostyle.Height(tokens.LibraryListIconSize), mygostyle.NoShrink(true), mygostyle.Radius(tokens.RadiusControl), mygostyle.BorderWidth(tokens.BorderWidth), mygostyle.BorderColor(iconBorder), mygostyle.Background(iconBackground), tokens.Center).Children(func() {
			ui.Icon(icons.Must(iconName)).Style(mygostyle.Width(16), mygostyle.Height(16), mygostyle.TextColor(iconColor))
		})
		text := ui.Text(title).Style(tokens.FlexFillX, mygostyle.SingleLine(true), mygostyle.FontWeight(mygostyle.Weight(tokens.WeightSemibold)))
		if selected {
			text.Style(mygostyle.TextColor(mygostyle.Palette.Accent))
		}
		ui.Box().Style(mygostyle.MinWidth(28), mygostyle.Height(23), mygostyle.NoShrink(true), mygostyle.Padding(0, 6), mygostyle.Radius(12), mygostyle.Background(badgeBackground), tokens.Center).Children(func() {
			ui.Text(strconv.Itoa(count)).Style(mygostyle.SingleLine(true), mygostyle.FontSize(tokens.Font(tokens.FontMeta)), mygostyle.FontWeight(mygostyle.Weight(tokens.WeightSemibold)), mygostyle.TextColor(badgeColor))
		})
	}).OnClick(onClick)
}

// Project only the displayed fields. The API also returns arbitrary metadata
// which need not be comparable and should not invalidate a mounted card.
type libraryVideo struct {
	id                                 int64
	kind                               int
	bvid, title, cover, author         string
	duration, play, danmaku, published int
	authorID                           uint64
	picked                             *ui.Signal[bool]
}

func (s libraryView) libraryCards() []libraryVideo {
	s.resourceRevision.Get()
	cards := make([]libraryVideo, 0, s.currentVideoCount())
	if s.tab == "collection" {
		for _, v := range s.library.collectionDetail.Data.Medias {
			cards = append(cards, libraryVideo{
				id: v.ID, bvid: v.Bvid, title: v.Title, cover: v.Cover, author: v.Upper.Name,
				duration: v.Duration, play: v.CntInfo.Play, danmaku: v.CntInfo.Danmaku, published: v.Pubtime,
				authorID: uint64(max(0, v.Upper.Mid)), picked: s.selection(v.Bvid),
			})
		}
	} else {
		for _, v := range s.library.folderDetail.Data.Medias {
			bvid := favoriteBvid(v.Bvid, v.BvID)
			if v.Type != 2 || v.Attr == 1 || v.Attr == 9 {
				bvid = ""
			}
			cards = append(cards, libraryVideo{
				id: int64(v.ID), kind: v.Type, bvid: bvid, title: v.Title, cover: v.Cover, author: v.Upper.Name,
				duration: v.Duration, play: v.CntInfo.Play, danmaku: v.CntInfo.Danmaku, published: v.PubTime,
				authorID: uint64(max(int64(0), v.Upper.Mid)), picked: s.selection(bvid),
			})
		}
	}
	return cards
}

func (s libraryView) libraryVideos(navigate func(string)) {
	ui.DynamicOn(func() [2]string { s.resourceRevision.Get(); return [2]string{s.stage.notice, s.stage.error} }, func(messages [2]string) {
		if messages[0] != "" {
			caption(messages[0])
		}
		s.errorRow(messages[1], nil)
	})
	collection := s.tab == "collection"
	if collection && s.library.collectionID == 0 {
		empty("请选择合集", "star")
		return
	}
	if !collection && s.library.folderID == 0 {
		empty("请选择收藏夹", "star")
		return
	}
	ui.Box().Style(mygostyle.Dynamic(func() mygostyle.Attr { return mygostyle.Columns(mygostyle.Repeat(s.columns(true), mygostyle.Fr(1))) }), tokens.FillWidth, mygostyle.Gap(tokens.SpaceMedium)).Children(func() {
		ui.For(s.libraryCards, func(v libraryVideo) [2]int64 { return [2]int64{v.id, int64(v.kind)} }, func(v libraryVideo) {
			s.mediaCardWithSelection(v.bvid, v.title, v.cover, v.author, duration(v.duration), v.play, v.danmaku, v.published, v.authorID, navigate, v.picked)
		})
	})
	s.libraryVideoFooter(collection)
}

func (s libraryView) libraryVideoFooter(collection bool) {
	key := s.libraryScrollKey()
	type footer struct {
		loading, empty, more bool
		failure              string
	}
	ui.DynamicOn(func() footer {
		s.resourceRevision.Get()
		loading, message, more := s.library.folderDetail.Loading, s.library.folderDetail.Error, s.library.folderDetail.Data.HasMore
		if collection {
			loading, message, more = s.library.collectionDetail.Loading, s.library.collectionDetail.Error, s.library.collectionHasMore
		}
		return footer{loading, s.currentVideoCount() == 0, more && s.autoPageFallback(key, key), message}
	}, func(f footer) {
		if f.loading {
			if collection {
				caption("正在加载合集视频")
			} else {
				caption("正在加载收藏视频")
			}
		}
		next := func() {
			if collection {
				s.loadCollection(s.library.collectionID, s.library.collectionDetailPage+1, s.library.collectionDetail.Loaded)
			} else {
				s.loadFavorite(s.library.folderID, s.library.folderPage+1, s.library.folderDetail.Loaded)
			}
		}
		s.errorRow(f.failure, next)
		if f.empty && !f.loading {
			empty("暂无视频", "play")
		}
		if f.more && f.failure == "" && !f.loading {
			button("继续加载", components.ButtonOptions{Variant: components.ButtonOutline}).OnClick(func() { s.continueAutoPage(key, next) })
		}
	})
}

func favoriteBvid(bvid, legacy string) string {
	if bvid != "" {
		return bvid
	}

	return legacy
}
