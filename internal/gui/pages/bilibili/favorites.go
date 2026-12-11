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

func (s *State) favorites(navigate func(string)) {
	c := ui.Current()
	if s.requiresLogin(navigate) {
		return
	}
	panel("我的视频库", func() {
		ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Padding(tokens.SpaceSmall), mygostyle.Gap(tokens.SpaceSmall), mygostyle.BorderColor(mygostyle.Palette.Border), mygostyle.BorderWidth(0, 0, tokens.BorderWidth, 0)).Children(func() {
			for _, tab := range []struct{ id, label string }{{"favorite", "收藏夹"}, {"collection", "合集"}} {
				variant := components.ButtonSecondary
				if s.library.tab == tab.id {
					variant = components.ButtonPrimary
				}
				button(tab.label, components.ButtonOptions{Variant: variant}).Style(mygostyle.MinWidth(84), mygostyle.Height(tokens.InputHeight)).OnClick(func() {
					if s.library.tab != tab.id {
						navigate("/bilibili/" + tab.id)
					}
				})
			}
		})
		title := "收藏夹"
		count := int(s.library.folders.Data.Count)
		busy := s.library.folders.Loading
		if s.library.tab == "collection" {
			title = "合集"
			count = s.library.collections.Data.Count
			busy = s.library.collections.Loading
		}
		folderWidth := func() mygostyle.Length {
			if c.Size().Get().Width < tokens.AuthorControlsDownloadBreakpoint {
				return mygostyle.Px(tokens.LibraryListWidth - tokens.SpaceLarge)
			}

			return mygostyle.Px(tokens.LibraryListWidth)
		}
		ui.Row().Key(s.library.tab).Style(mygostyle.Width(mygostyle.Fill), tokens.FlexFillY, mygostyle.Align(mygostyle.Stretch)).Children(func() {
			ui.Column().Key("folders").Label("视频库分组").Style(mygostyle.Width(folderWidth), mygostyle.NoShrink(true), mygostyle.MinHeight(0), mygostyle.BorderColor(mygostyle.Palette.
				Border), mygostyle.BorderWidth(0, tokens.BorderWidth, 0, 0)).Children(func() {
				ui.Row().Label("视频库列表标题").Style(librarySectionHeader).Children(func() {
					ui.Text(title).Style(mygostyle.FontWeight(mygostyle.Weight(tokens.WeightSemibold)), mygostyle.NoShrink(true))
					ui.Box().Style(mygostyle.MinWidth(28), mygostyle.Height(24), mygostyle.Padding(0, 6), mygostyle.Radius(12), mygostyle.Background(mygostyle.Palette.Accent.Alpha(.12)), mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center)).Children(func() {
						ui.Text(strconv.Itoa(count)).Style(mygostyle.SingleLine(true), mygostyle.FontSize(tokens.Font(tokens.FontMeta)), mygostyle.FontWeight(mygostyle.Weight(tokens.WeightSemibold)), mygostyle.TextColor(mygostyle.Palette.Accent))
					})
					ui.Spacer()
					button("刷新", components.ButtonOptions{Variant: components.ButtonGhost, Icon: icons.Must("refresh-cw"), Label: "刷新" + title, Loading: busy, Disabled: s.api == nil}).Style(mygostyle.Height(30), mygostyle.Padding(0, 4)).OnClick(func() {
						if s.library.tab == "collection" {
							s.loadCollections(1, false)
						} else {
							s.loadFavorites()
						}
					})
				})
				components.ScrollArea(s.scroll("folders/"+s.library.tab), components.ScrollAreaOptions{}, func() {
					ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Padding(tokens.SpaceSmall), mygostyle.Gap(4)).Children(func() { s.libraryFolders() })
				}).Key("folders-scroll").Style(tokens.FlexFillY)
				s.maybeAutoLibraryFolders()
			})
			ui.Column().Style(tokens.FlexFill).Children(func() {
				s.libraryHeader(navigate)
				key := s.libraryScrollKey()
				components.ScrollArea(s.scroll(key), components.ScrollAreaOptions{}, func() {
					ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Padding(tokens.SpaceMedium, tokens.ScrollbarGutter, tokens.SpaceMedium, tokens.SpaceMedium), mygostyle.Gap(tokens.SpaceMedium)).Children(func() { s.libraryVideos(navigate) })
				}).Key(key).Style(tokens.FlexFillY)
				s.maybeAutoLibraryVideos()
			})
		})
	}).Style(mygostyle.Height(func() mygostyle.Length {
		return mygostyle.Px(max(400, c.Size().Get().Height-tokens.TitlebarHeight-2*tokens.PagePadding-2*tokens.BorderWidth))
	}))
}

func (s *State) libraryHeader(navigate func(string)) {
	c := ui.Current()
	compactLayout := ui.NewMemo(func() bool { return c.Size().Get().Width < tokens.AuthorControlsDownloadBreakpoint })
	title, total := s.libraryTitleAndTotal()
	loaded := s.currentVideoCount()
	ui.Row().Label("视频库内容标题").Style(librarySectionHeader).Children(func() {
		ui.Row().Style(tokens.FlexFillX, mygostyle.Gap(6), mygostyle.Align(mygostyle.Center)).Children(func() {
			ui.Text(title).Style(mygostyle.MinWidth(0), mygostyle.SingleLine(true), mygostyle.FontWeight(mygostyle.Weight(tokens.WeightSemibold)))
			if total > 0 || loaded > 0 {
				ui.Text(func() string {
					if compactLayout.Get() {
						return fmt.Sprintf("%d 个 · 已加载 %d", max(total, loaded), loaded)
					}

					return fmt.Sprintf("%d 个视频（已加载 %d）", max(total, loaded), loaded)
				}).Style(mygostyle.NoShrink(true), mygostyle.SingleLine(true), mygostyle.FontSize(tokens.Font(tokens.FontMeta)), mygostyle.TextColor(mygostyle.Palette.Warning))
			}
		})
		ui.Dynamic(func() {
			compact := compactLayout.Get()
			selected := s.selectedCount()
			keys := s.libraryVideoKeys()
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

func (s *State) libraryTitleAndTotal() (string, int) {
	if s.library.tab == "collection" {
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

func (s *State) libraryVideoKeys() []string {
	keys := make([]string, 0, s.currentVideoCount())
	if s.library.tab == "collection" {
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

func (s *State) libraryFolders() {
	if s.library.tab == "collection" {
		if s.library.collections.Loading {
			caption("正在加载合集列表")
		}
		if len(s.library.collections.Data.List) == 0 {
			caption("暂无合集")
		}
		for _, item := range s.library.collections.Data.List {
			libraryFolder(item.Title, "合集", item.MediaCount, s.library.collectionID == item.ID, func() { s.loadCollection(item.ID, 1, false) })
		}
		s.errorRow(s.library.collections.Error, func() {
			if s.library.collections.Loaded {
				s.loadCollections(s.library.collectionPage+1, true)
			} else {
				s.loadCollections(1, false)
			}
		})
		if s.library.collections.Data.HasMore {
			const key = "folders/collection"
			if s.autoPageFallback(key, key) && s.library.collections.Error == "" && !s.library.collections.Loading {
				button("继续加载", components.ButtonOptions{Variant: components.ButtonGhost}).OnClick(func() {
					s.continueAutoPage(key, func() { s.loadCollections(s.library.collectionPage+1, true) })
				})
			}
		}
	} else {
		s.errorRow(s.library.folders.Error, s.loadFavorites)
		if len(s.library.folders.Data.List) == 0 {
			caption("暂无收藏夹")
		}
		for _, item := range s.library.folders.Data.List {
			libraryFolder(item.Title, "收藏夹", int(item.MediaCount), s.library.folderID == item.ID, func() { s.loadFavorite(item.ID, 1, false) })
		}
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
		ui.Box().Style(mygostyle.Width(tokens.LibraryListIconSize), mygostyle.Height(tokens.LibraryListIconSize), mygostyle.NoShrink(true), mygostyle.Radius(tokens.RadiusControl), mygostyle.BorderWidth(tokens.BorderWidth), mygostyle.BorderColor(iconBorder), mygostyle.Background(iconBackground), mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center)).Children(func() {
			ui.Icon(icons.Must(iconName)).Style(mygostyle.Width(16), mygostyle.Height(16), mygostyle.TextColor(iconColor))
		})
		text := ui.Text(title).Style(tokens.FlexFillX, mygostyle.SingleLine(true), mygostyle.FontWeight(mygostyle.Weight(tokens.WeightSemibold)))
		if selected {
			text.Style(mygostyle.TextColor(mygostyle.Palette.Accent))
		}
		ui.Box().Style(mygostyle.MinWidth(28), mygostyle.Height(23), mygostyle.NoShrink(true), mygostyle.Padding(0, 6), mygostyle.Radius(12), mygostyle.Background(badgeBackground), mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center)).Children(func() {
			ui.Text(strconv.Itoa(count)).Style(mygostyle.SingleLine(true), mygostyle.FontSize(tokens.Font(tokens.FontMeta)), mygostyle.FontWeight(mygostyle.Weight(tokens.WeightSemibold)), mygostyle.TextColor(badgeColor))
		})
	}).OnClick(onClick)
}

func (s *State) libraryVideos(navigate func(string)) {
	s.stagingNotice()
	s.errorRow(s.stage.error, nil)
	if s.library.tab == "collection" {
		if s.library.collectionID == 0 {
			empty("请选择合集", "star")
			return
		}
		ui.Box().Style(mygostyle.Dynamic(func() mygostyle.Attr { return mygostyle.Columns(mygostyle.Repeat(s.columns(true), mygostyle.Fr(1))) }), mygostyle.Width(mygostyle.Fill), mygostyle.Gap(tokens.SpaceMedium)).Children(func() {
			for _, video := range s.library.collectionDetail.Data.Medias {
				s.mediaCardWithAuthor(video.Bvid, video.Title, video.Cover, video.Upper.Name, duration(video.Duration), video.CntInfo.Play, video.CntInfo.Danmaku, video.Pubtime, uint64(max(0, video.Upper.Mid)), navigate)
			}
		})
		if s.library.collectionDetail.Loading {
			caption("正在加载合集视频")
		}
		s.errorRow(s.library.collectionDetail.Error, func() {
			s.loadCollection(s.library.collectionID, s.library.collectionDetailPage+1, s.library.collectionDetail.Loaded)
		})
		if len(s.library.collectionDetail.Data.Medias) == 0 && !s.library.collectionDetail.Loading {
			empty("暂无视频", "play")
		}
		if s.library.collectionHasMore {
			key := s.libraryScrollKey()
			if s.autoPageFallback(key, key) && s.library.collectionDetail.Error == "" && !s.library.collectionDetail.Loading {
				button("继续加载", components.ButtonOptions{Variant: components.ButtonOutline}).OnClick(func() {
					s.continueAutoPage(key, func() { s.loadCollection(s.library.collectionID, s.library.collectionDetailPage+1, true) })
				})
			}
		}
	} else {
		if s.library.folderID == 0 {
			empty("请选择收藏夹", "star")
			return
		}
		ui.Box().Style(mygostyle.Dynamic(func() mygostyle.Attr { return mygostyle.Columns(mygostyle.Repeat(s.columns(true), mygostyle.Fr(1))) }), mygostyle.Width(mygostyle.Fill), mygostyle.Gap(tokens.SpaceMedium)).Children(func() {
			for _, video := range s.library.folderDetail.Data.Medias {
				bvid := favoriteBvid(video.Bvid, video.BvID)
				if video.Type != 2 || video.Attr == 1 || video.Attr == 9 {
					bvid = ""
				}
				s.mediaCardWithAuthor(bvid, video.Title, video.Cover, video.Upper.Name, duration(video.Duration), video.CntInfo.Play, video.CntInfo.Danmaku, video.PubTime, uint64(max(int64(0), video.Upper.Mid)), navigate)
			}
		})
		if s.library.folderDetail.Loading {
			caption("正在加载收藏视频")
		}
		s.errorRow(s.library.folderDetail.Error, func() { s.loadFavorite(s.library.folderID, s.library.folderPage+1, s.library.folderDetail.Loaded) })
		if len(s.library.folderDetail.Data.Medias) == 0 && !s.library.folderDetail.Loading {
			empty("暂无视频", "play")
		}
		if s.library.folderDetail.Data.HasMore {
			key := s.libraryScrollKey()
			if s.autoPageFallback(key, key) && s.library.folderDetail.Error == "" && !s.library.folderDetail.Loading {
				button("继续加载", components.ButtonOptions{Variant: components.ButtonOutline}).OnClick(func() {
					s.continueAutoPage(key, func() { s.loadFavorite(s.library.folderID, s.library.folderPage+1, true) })
				})
			}
		}
	}
}

func favoriteBvid(bvid, legacy string) string {
	if bvid != "" {
		return bvid
	}

	return legacy
}
