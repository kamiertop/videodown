package douyin

import (
	"cmp"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"time"

	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kamiertop/videodown/douyin/download"
	"github.com/kamiertop/videodown/douyin/model"
	"github.com/kamiertop/videodown/internal/gui/components"
	"github.com/kamiertop/videodown/internal/gui/icons"
	"github.com/kamiertop/videodown/internal/gui/tokens"
)

func panel(label string, body func()) ui.Element {
	return ui.Column().Label(label).Style(tokens.FullWidth, tokens.PanelSurface, mygostyle.Overflow(mygostyle.Clip)).Children(body)
}

func button(text string, opts components.ButtonOptions) ui.Element {
	return components.Button(text, opts)
}

func caption(text string) {
	ui.Text(text).Style(tokens.Metadata(), mygostyle.MaxLines(2))
}

// field edits a draft the State holds, so the text outlives view rebuilds.
// Use the native editor in an app-sized rounded frame, including its clear action.
func field(draft *ui.Signal[string], label, placeholder string, submit func(), showClear bool) ui.Element {
	frame, editor := components.RoundedInput(draft, label, placeholder, showClear, mygostyle.Padding(0, tokens.SpaceMedium), mygostyle.Gap(tokens.SpaceSmall))
	if submit != nil {
		editor.OnSubmit(submit)
	}

	return frame
}

func (s *State) errorRow(message string, retry func()) {
	if message == "" {
		return
	}
	ui.Row().Style(tokens.FillWidth, mygostyle.Gap(tokens.SpaceSmall)).Children(func() {
		ui.Text(message).Style(tokens.FlexFillX, mygostyle.MaxLines(3), mygostyle.TextColor(mygostyle.Palette.Danger))
		if retry != nil {
			button("重试", components.ButtonOptions{Variant: components.ButtonOutline}).OnClick(retry)
		}
	})
}

func empty(message string) {
	ui.Column().Style(
		tokens.FillWidth,
		mygostyle.Grow(1),
		mygostyle.MinHeight(200),
		tokens.Center,
		mygostyle.Gap(tokens.SpaceMedium),
	).Children(func() {
		ui.Icon(icons.Must("play")).Style(mygostyle.Width(28), mygostyle.Height(28), mygostyle.TextColor(mygostyle.Palette.TextMuted))
		caption(message)
	})
}

func section(path string) string {
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) < 2 {
		return "download"
	}

	return parts[1]
}

type routeItem struct {
	id    string
	label string
	icon  string
}

var routes = []routeItem{
	{"download", "下载", "download"},
	{"user", "用户", "user"},
	{"dynamic", "动态", "play"},
	{"favorite", "收藏 / 合集", "star"},
	{"play-history", "播放历史", "history"},
	{"history", "下载历史", "clock"},
}

// libraryTab is one tab of the video toolbar; the library and an author page have their own sets.
type libraryTab struct {
	id, label string
}

var favoriteTabs = []libraryTab{{"favorite", "收藏视频"}, {"folder", "收藏夹"}, {"collection", "合集"}}

var authorTabs = []libraryTab{{"posts", "作品"}, {"series", "合集"}}

func (s *State) Layout(path func() string, navigate func(string), content func()) {
	activeSection := ui.NewMemo(func() string { return section(path()) })
	ui.Box().Key("douyin-layout").Style(tokens.PlatformColumns).Children(func() {
		ui.Column().Key("rail").
			Label("抖音导航").
			Style(tokens.PlatformRail).
			Children(func() {
				components.PlatformRailHeading("抖音")
				components.ScrollArea(s.scroll("menu"), components.ScrollAreaOptions{}, func() {
					ui.Column().Style(tokens.FillWidth, mygostyle.Gap(6)).Children(func() {
						ui.For[routeItem](routes,
							func(item routeItem) string { return item.id },
							func(item routeItem) {
								components.PlatformNavButton(item.label, "抖音"+item.label, icons.Must(item.icon), func() bool {
									return activeSection.Get() == item.id
								}).Key(item.id).OnClick(func() { navigate("/douyin/" + item.id) })
							},
						)
					})
				}).Key("menu").Style(tokens.FlexFillY)
				ui.DynamicOn(func() string {
					s.resourceRevision.Get()
					if !s.loggedIn() {
						return ""
					}

					return s.accountAvatar(false)
				}, func(avatar string) {
					if avatar != "" {
						ui.Column().Key("account-avatar").Label("抖音账号头像").Style(tokens.FillWidth, mygostyle.Align(mygostyle.Center)).Children(func() { s.image(avatar, 32, 32, true) })
					}
				})
				components.PlatformNavButton("账号", "抖音账号", icons.Must("user"), func() bool {
					return activeSection.Get() == "profile"
				}).Key("profile").OnClick(func() { navigate("/douyin/profile") })
			})
		ui.Column().Style(tokens.PlatformPane).Children(content)
	})
}

func (s *State) Form(path string, navigate func(string), back func()) {
	ui.Column().
		Key("content").
		Label("抖音内容").
		Style(tokens.FlexFill, tokens.PageContent, mygostyle.FontSize(tokens.Body())).
		Children(func() {
			ui.DynamicOn(s.actionError.Get, func(message string) { s.errorRow(message, nil) })
			if s.notice != "" {
				caption(s.notice)
			}
			if section(path) == "download" {
				s.downloadPage()
				return
			}
			switch section(path) {
			case "profile":
				s.accountPage()
				return
			case "history":
				s.historyPage()
				return
			}
			ui.DynamicOn(func() bool {
				s.resourceRevision.Get()
				return s.loggedIn()
			}, func(loggedIn bool) {
				if !loggedIn {
					ui.Column().Style(tokens.FillWidth, tokens.FlexFillY, tokens.Center).Children(func() {
						panel("登录提示", func() {
							ui.Column().Style(tokens.FillWidth, mygostyle.Padding(tokens.SpaceXLarge), mygostyle.Gap(tokens.SpaceMedium), tokens.Center).Children(func() {
								caption("请先设置抖音 Cookie")
								button("前往账号", components.ButtonOptions{Variant: components.ButtonOutline}).OnClick(func() { navigate("/douyin/profile") })
							})
						}).Style(mygostyle.MaxWidth(tokens.ProfileLoginMaxWidth))
					})

					return
				}

				if section(path) == "user" && len(strings.Split(strings.Trim(path, "/"), "/")) == 2 {
					s.authorsPage(navigate)
					return
				}
				if section(path) == "user" {
					panel("抖音作者资料", func() {
						ui.Row().Style(tokens.Toolbar).Children(func() {
							ui.DynamicOn(func() string {
								s.resourceRevision.Get()
								return first(s.author.Data.AvatarThumb.UrlList)
							}, func(avatar string) { s.image(avatar, 36, 36, true) })
							ui.Text(func() string {
								s.resourceRevision.Get()
								return s.author.Data.NickName
							}).Style(mygostyle.FontWeight(mygostyle.Weight(tokens.WeightSemibold)))
							ui.Text(func() string {
								s.resourceRevision.Get()
								return s.author.Data.Signature
							}).Style(tokens.FlexFillX, mygostyle.MaxLines(1))
							button("返回", components.ButtonOptions{Variant: components.ButtonOutline}).OnClick(back)
						})
					})
					ui.DynamicOn(
						func() string {
							s.resourceRevision.Get()
							return s.author.Error
						},
						func(message string) { s.errorRow(message, nil) },
					)
				}
				s.libraryPage(path, navigate)
			})
		})
}

func (s *State) Render(id string, navigate func(string)) {
	s.Form("/douyin/"+id, navigate, func() { navigate("/douyin/user") })
}

func (s *State) accountAvatar(large bool) string {
	profile := s.profile.Data
	thumb := first(profile.AvatarThumb.UrlList)
	medium := first(profile.AvatarMedium.UrlList)
	larger := first(profile.AvatarLarger.UrlList)
	if large {
		return cmp.Or(larger, medium, thumb)
	}

	return cmp.Or(thumb, medium, larger)
}

func (s *State) accountPage() {
	c := ui.Current()
	ui.Column().Style(tokens.FullWidth, tokens.FillHeight, tokens.Center).Children(func() {
		panel("抖音账号信息", func() {
			ui.Column().Style(tokens.FillWidth, mygostyle.Padding(tokens.SpaceXLarge), mygostyle.Gap(tokens.SpaceLarge)).Children(func() {
				loggedIn := func() bool {
					s.resourceRevision.Get()
					return s.loggedIn()
				}
				ui.Show(func() bool {
					s.resourceRevision.Get()
					return s.profile.Loading
				}, func() { caption("正在读取账号") })
				ui.DynamicOn(func() string {
					s.resourceRevision.Get()
					return s.profile.Error
				}, func(message string) { s.errorRow(message, s.loadProfile) })
				ui.Show(loggedIn, func() {
					ui.Row().Style(tokens.FillWidth, mygostyle.Gap(tokens.SpaceLarge)).Children(func() {
						ui.DynamicOn(func() string {
							s.resourceRevision.Get()
							return s.accountAvatar(true)
						}, func(avatar string) { s.image(avatar, 64, 64, true) })
						ui.Column().Style(tokens.FlexFillX, mygostyle.Gap(6)).Children(func() {
							caption("当前登录账号")
							ui.Text(func() string {
								s.resourceRevision.Get()
								return s.profile.Data.NickName
							}).Style(mygostyle.FontSize(tokens.Font(tokens.FontTitle)), mygostyle.FontWeight(mygostyle.Weight(tokens.WeightSemibold)))
							ui.Text(func() string {
								s.resourceRevision.Get()
								return s.profile.Data.Signature
							}).Style(tokens.Metadata(), mygostyle.MaxLines(2))
							ui.Text(func() string {
								s.resourceRevision.Get()
								return "抖音号：" + s.profile.Data.UniqueId
							}).Style(tokens.Metadata(), mygostyle.MaxLines(2))
						})
					})
					ui.DynamicOn(s.resourceRevision.Get, func(_ uint64) {
						ui.Row().Style(tokens.FillWidth, mygostyle.Gap(tokens.SpaceSmall)).Children(func() {
							button("刷新账号", components.ButtonOptions{Variant: components.ButtonOutline, Disabled: s.authBusy}).OnClick(s.loadProfile)
							button("更新 Cookie", components.ButtonOptions{Variant: components.ButtonOutline, Disabled: s.PendingDownloadCount() > 0}).OnClick(func() { s.editCookie.Set(true) })
							button("退出登录", components.ButtonOptions{Variant: components.ButtonGhost, Disabled: s.authBusy || s.PendingDownloadCount() > 0}).OnClick(func() { s.saveCookie(true) })
						})
					})
				})
				// The editor shows for a signed-out account, or once "更新 Cookie" opens it.
				ui.Show(func() bool { return !loggedIn() || s.editCookie.Get() }, func() {
					ui.DynamicOn(s.resourceRevision.Get, func(_ uint64) {
						cookie := s.cookie
						components.TextArea(cookie, components.TextAreaOptions{Label: "抖音 Cookie", Placeholder: "粘贴抖音网页 Cookie", MinHeight: 110, MaxHeight: 160, Disabled: s.authBusy}).Key("cookie").Style(tokens.FillWidth)
						ui.Row().Style(tokens.FillWidth, mygostyle.Gap(tokens.SpaceSmall)).Children(func() {
							button("保存并验证", components.ButtonOptions{Variant: components.ButtonPrimary, Loading: s.authBusy, Disabled: s.api == nil || s.PendingDownloadCount() > 0}).Disabled(func() bool {
								return strings.TrimSpace(cookie.Get()) == "" || s.api == nil || s.PendingDownloadCount() > 0
							}).OnClick(func() { s.saveCookie(false) })
							if s.loggedIn() {
								button("取消", components.ButtonOptions{Variant: components.ButtonGhost, Disabled: s.authBusy}).OnClick(s.cancelEditCookie)
							}

							button("打开抖音", components.ButtonOptions{Variant: components.ButtonOutline}).OnClick(func() { c.OpenURL("https://www.douyin.com/") })
						})
					})
				})
			})
		}).Style(mygostyle.MaxWidth(tokens.ProfileCardMaxWidth))
	})
}

func (s *State) libraryPage(path string, navigate func(string)) {
	authorMode := section(path) == "user"
	libraryMode := section(path) == "favorite"
	folderWidth := ui.NewSignal(tokens.LibraryListWidth)
	type viewSource struct {
		list    *listSection
		folders *folderCatalog
	}
	ui.DynamicOn(func() viewSource {
		s.resourceRevision.Get()
		var catalogs *folderCatalog
		if libraryMode && s.libraryTab != "favorite" || authorMode && s.authorTab == "series" {
			catalogs = s.currentFolderCatalog(path)
		}

		return viewSource{s.activeList(path), catalogs}
	}, func(view viewSource) {
		// 列表状态跟着路由走：每个板块一份，切走再回来原样恢复。
		list := view.list
		if list == nil {
			return
		}

		s.libraryToolbar(path, list, navigate)
		if view.folders == nil {
			s.libraryVideos(list, navigate)
			return
		}
		components.LibrarySplit(folderWidth, func() { s.libraryFolders(view.folders, authorMode, navigate) }, func() { s.libraryVideos(list, navigate) })
	})
}

func (s *State) libraryTabs(authorMode bool, navigate func(string)) {
	tabs := favoriteTabs
	if authorMode {
		tabs = authorTabs
	}
	ui.For(tabs,
		func(tab libraryTab) string { return tab.id },
		func(tab libraryTab) {
			active := s.libraryTab == tab.id
			if authorMode {
				active = s.authorTab == tab.id
			}
			variant := components.ButtonOutline
			if active {
				variant = components.ButtonPrimary
			}
			button(tab.label, components.ButtonOptions{Variant: variant}).OnClick(func() {
				if authorMode {
					s.authorTab = tab.id
					defer s.refreshResources()
					if tab.id == "posts" {
						s.openList(&s.authorFeed, s.authorSource(s.author.Data.SecUid, s.author.Data.NickName))
					} else {
						s.openList(&s.folderFeed, source{})
						s.ensureAuthorSeries(s.author.Data.SecUid)
					}
				} else {
					target := "/douyin/favorite"
					if tab.id != "favorite" {
						target += "/" + tab.id
					}
					navigate(target)
				}
			})
		},
	)
}

func (s *State) libraryToolbar(path string, list *listSection, navigate func(string)) {
	ui.DynamicOn(func() [2]uint64 {
		return [2]uint64{s.resourceRevision.Get(), s.selectionRevision.Get()}
	}, func(_ [2]uint64) {
		panel("抖音视频工具栏", func() {
			ui.Row().Style(tokens.Toolbar, mygostyle.Wrap(true)).Children(func() {
				switch section(path) {
				case "user":
					s.libraryTabs(true, navigate)
				case "favorite":
					s.libraryTabs(false, navigate)
				}
				ui.Row().Style(tokens.FlexFillX)
				caption(fmt.Sprintf("已加载 %d", len(list.videos.Data.Items)))
				button("刷新视频", components.ButtonOptions{Variant: components.ButtonOutline, Icon: icons.Must("refresh-cw"), Loading: list.videos.Loading, Disabled: list.src.Load == nil}).OnClick(func() {
					if !list.videos.Loading && list.src.Load != nil {
						s.resetList(list, list.src)
						s.refreshResources()
					}
				})
				count := 0
				for _, v := range list.videos.Data.Items {
					if s.selected[v.AwemeId] {
						count++
					}
				}
				all := count == len(list.videos.Data.Items) && count > 0
				label := "全选"
				if all {
					label = "取消全选"
				}
				button(label, components.ButtonOptions{Variant: components.ButtonGhost, Disabled: len(list.videos.Data.Items) == 0}).OnClick(func() {
					for _, v := range list.videos.Data.Items {
						s.selected[v.AwemeId] = !all
					}
					s.refreshSelection()
				})
				button(fmt.Sprintf("下载已选 (%d)", count), components.ButtonOptions{Variant: components.ButtonPrimary, Disabled: count == 0}).OnClick(func() { s.stageSelected(list, navigate) })
				if list.src.Load != nil && section(path) != "dynamic" && section(path) != "play-history" {
					button("一键下载全部", components.ButtonOptions{Variant: components.ButtonGhost, Disabled: s.backend == nil}).OnClick(func() { s.requestAll(list, navigate) })
				}
			})
		})
	})
}

func (s *State) libraryFolders(folders *folderCatalog, authorMode bool, navigate func(string)) {
	directory := panel("抖音来源列表", func() {
		ui.Row().Style(tokens.FillWidth, mygostyle.Padding(tokens.SpaceSmall), mygostyle.Gap(tokens.SpaceSmall)).Children(func() {
			ui.Text(func() string {
				s.resourceRevision.Get()
				return fmt.Sprintf("列表 · %d", len(folders.folders.Data))
			}).Style(tokens.FlexFillX, mygostyle.SingleLine(true))
			button("刷新列表", components.ButtonOptions{
				Variant: components.ButtonGhost, Icon: icons.Must("refresh-cw"), Disabled: s.api == nil,
				LoadingFn: func() bool {
					s.resourceRevision.Get()
					return folders.folders.Loading
				},
			}).Style(mygostyle.NoShrink(true)).OnClick(func() { s.reloadFolders(folders) })
		})
		ui.DynamicOn(func() string {
			s.resourceRevision.Get()
			return folders.folders.Error
		}, func(message string) {
			s.errorRow(message, func() {
				s.loadFolders(folders, folders.folders.Loaded)
				s.refreshResources()
			})
		})
		components.ScrollArea(s.scroll(folders.scrollKey), components.ScrollAreaOptions{}, func() {
			ui.Column().Style(tokens.FillWidth, mygostyle.Padding(tokens.SpaceSmall), mygostyle.Gap(4)).Children(func() {
				s.folderItems(folders, authorMode, navigate)
			})
		}).Key("folders-scroll").Style(tokens.FlexFillY)
	}).Style(tokens.FullFill)
	s.maybeMoreFolders(folders, directory.InView(ui.InViewOptions{}).Get)
}

func (s *State) folderItems(folders *folderCatalog, authorMode bool, navigate func(string)) {
	type row struct {
		folder

		selected bool
	}
	kind := folders.sourceKind()
	ui.For(func() []row {
		s.resourceRevision.Get()
		rows := make([]row, len(folders.folders.Data))
		for i, f := range folders.folders.Data {
			rows[i] = row{f, s.folderFeed.src.Key == kind+":"+f.Key}
		}
		return rows
	}, func(r row) string { return r.Key }, func(r row) {
		f := r.folder
		variant := components.ButtonGhost
		if r.selected {
			variant = components.ButtonSecondary
		}
		button(fmt.Sprintf("%s (%d)", f.Title, f.Count), components.ButtonOptions{Variant: variant, Icon: icons.Must("folder")}).Style(tokens.FullWidth, mygostyle.Justify(mygostyle.Start)).OnClick(func() {
			if authorMode {
				s.openList(&s.folderFeed, s.folderSource(kind, f))
				s.refreshResources()
			} else {
				navigate("/douyin/favorite/" + kind + "/" + url.PathEscape(f.Key))
			}
		})
	})
	ui.Show(func() bool {
		s.resourceRevision.Get()
		return folders.folders.Loading
	}, func() {
		components.Spinner(components.SpinnerOptions{Size: 16, Label: "正在加载列表", ShowLabel: true})
	})
	ui.Show(func() bool {
		s.resourceRevision.Get()
		return len(folders.folders.Data) == 0 && !folders.folders.Loading
	}, func() { caption("暂无列表") })
}

// Virtualize rows rather than fixed-height cells. Portrait covers grow with
// their column, and the metadata below them can take a different height.
func (s *State) libraryVideos(list *listSection, navigate func(string)) {
	pane := ui.Column().Style(tokens.FlexFill, mygostyle.Gap(tokens.SpaceSmall))
	size := pane.Size()
	pane.Children(func() {
		ui.DynamicOn(func() string { s.resourceRevision.Get(); return list.videos.Error }, func(message string) { s.errorRow(message, func() { s.loadList(list, false) }) })
		columns := ui.NewMemo(func() int {
			width := size.Get().Width
			if width <= 0 {
				return 0
			}
			return videoColumns(width - tokens.ScrollbarGutter)
		})
		type videoRow struct {
			start, cols int
			items       []model.AwemeItem
		}
		rows := func() []videoRow {
			cols := columns.Get()
			if cols == 0 {
				return nil
			}
			s.resourceRevision.Get()
			items := list.videos.Data.Items
			out := make([]videoRow, 0, (len(items)+cols-1)/cols+1)
			for start := 0; start < len(items); start += cols {
				out = append(out, videoRow{start, cols, items[start:min(start+cols, len(items))]})
			}
			return append(out, videoRow{start: -1})
		}
		dragging, observe := videoScrollGesture()
		grid := ui.List(rows, func(row videoRow) int { return row.start }, func(row videoRow, cell ui.ListRow) {
			// The list owns its scroll handler. Observe the gesture on its
			// rows and let the event continue to the virtual scroller.
			cell.Element().OnScroll(observe)
			if row.start < 0 {
				ui.Column().Style(tokens.FillWidth, mygostyle.Gap(tokens.SpaceSmall)).Children(func() {
					ui.DynamicOn(s.resourceRevision.Get, func(_ uint64) {
						if len(list.videos.Data.Items) == 0 && !list.videos.Loading {
							empty("暂无作品")
						}
						if list.videos.Loading || list.more.Loading {
							caption("正在加载作品")
						}
						s.errorRow(list.more.Error, func() { s.loadList(list, true) })
						if list.videos.Data.More && (s.runtime.After == nil || list.autoFill >= 6) {
							button("加载更多作品", components.ButtonOptions{Variant: components.ButtonOutline, Loading: list.more.Loading}).OnClick(func() { list.autoFill = 0; s.loadList(list, true) })
						}
					})
				})
				return
			}
			ui.Box().Style(tokens.FillWidth, mygostyle.Columns(mygostyle.Repeat(row.cols, mygostyle.Fr(1))), mygostyle.GapX(tokens.SpaceMedium)).Children(func() {
				for _, video := range row.items {
					s.videoCard(video, navigate)
				}
			})
		}).EstimatedRowHeight(380).RowStyle(mygostyle.Of(mygostyle.Padding(0), mygostyle.Align(mygostyle.Stretch)))
		grid.Key("videos").Label("抖音作品列表").TrackScroll(s.scroll(list.scrollKey)).Style(tokens.FlexFill, mygostyle.Gap(tokens.DouyinMediaRowGap), mygostyle.Padding(0, tokens.ScrollbarGutter, tokens.SpaceMedium, 0))
		visible := grid.InView(ui.InViewOptions{})
		s.maybeMoreList(list, func() bool { return visible.Get() && !dragging() })
	})
}

// Defer paging while the fingers are down. A gesture can leave the
// viewport before its end event arrives, so also settle after a pause.
func videoScrollGesture() (func() bool, func(ui.ScrollEvent) bool) {
	c := ui.Current()
	active := ui.NewSignal(false)
	var cancel func()
	ui.OnCleanup(func() {
		if cancel != nil {
			cancel()
		}
	})
	return active.Get, func(ev ui.ScrollEvent) bool {
		if cancel != nil {
			cancel()
			cancel = nil
		}
		moving := ev.Phase == ui.ScrollBegan || ev.Phase == ui.ScrollMoved
		active.Set(moving)
		if moving {
			cancel = c.After(160*time.Millisecond, func() { active.Set(false); cancel = nil })
		}
		return false
	}
}

// linkParsing is whether the share link is being parsed, for the download
// toolbar's button to follow: the toolbar keeps its input and is not rebuilt.
func (s *State) linkParsing() bool {
	s.downloadRevision.Get()
	return s.parsing
}

// historyLoading is whether the download history loads, for its toolbar's
// refresh button to follow.
func (s *State) historyLoading() bool {
	s.resourceRevision.Get()
	return s.history.Loading
}

func (s *State) downloadPage() {
	draft := s.link
	panel("抖音视频输入栏", func() {
		ui.Row().Style(tokens.FillWidth, mygostyle.Padding(tokens.SpaceSmall), mygostyle.Gap(tokens.SpaceSmall)).Children(func() {
			field(draft, "抖音视频链接", "视频 ID、链接或分享文本", s.parse, false).Style(mygostyle.Grow(1))
			button("解析", components.ButtonOptions{Variant: components.ButtonPrimary, LoadingFn: s.linkParsing, Disabled: s.api == nil}).Disabled(func() bool {
				s.downloadRevision.Get()
				return s.api == nil || s.parsing || strings.TrimSpace(draft.Get()) == ""
			}).OnClick(s.parse)
			button("清空", components.ButtonOptions{Variant: components.ButtonOutline}).OnClick(func() { draft.Set(""); s.parseSeq++; s.parsing = false; s.refreshDownloads() })
		})
	})
	ui.DynamicOn(s.downloadRevision.Get, func(_ uint64) {
		if len(s.staged) > 0 {
			panel("抖音下载操作栏", func() {
				ui.Row().Style(tokens.FillWidth, mygostyle.Padding(tokens.SpaceSmall), mygostyle.Gap(tokens.SpaceSmall)).Children(func() {
					ui.Textf("待下载 · %d", len(s.staged)).Style(mygostyle.Grow(1))
					button("开始下载", components.ButtonOptions{Variant: components.ButtonPrimary, Disabled: s.backend == nil}).OnClick(func() { s.request(s.staged) })
					button("清空列表", components.ButtonOptions{Variant: components.ButtonGhost, Disabled: s.PendingDownloadCount() > 0}).OnClick(func() { s.staged = nil; s.refreshDownloads() })
				})
			})
		}
	})
	s.downloadQueue()
}

type downloadRow struct {
	group     *downloadGroup
	item      *queuedVideo
	showError bool
}

func (s *State) makeDownloadRows() []downloadRow {
	var rows []downloadRow
	for _, group := range s.groups {
		if group.Title == "" {
			continue
		}
		rows = append(rows, downloadRow{group: group})
		if !group.Open {
			continue
		}
		if group.Error != "" {
			rows = append(rows, downloadRow{group: group, showError: true})
		}
		for _, item := range group.Items {
			if item.Status != "done" {
				rows = append(rows, downloadRow{group: group, item: item})
			}
		}
	}
	for _, item := range s.staged {
		rows = append(rows, downloadRow{item: item})
	}

	return rows
}

func (s *State) refreshDownloads() {
	s.downloadRevision.Update(func(v uint64) uint64 { return v + 1 })
}

func (s *State) downloadQueue() {
	rows := func() []downloadRow {
		s.downloadRevision.Get()
		return s.makeDownloadRows()
	}
	ui.Show(func() bool { return len(rows()) == 0 }, func() { empty("下载列表为空") })
	list := ui.List(rows, func(entry downloadRow) any { return entry }, func(entry downloadRow, _ ui.ListRow) {
		switch {
		case entry.item != nil:
			s.downloadCard(entry.item, entry.group != nil)
		case entry.showError:
			panel("抖音批量错误", func() {
				s.errorRow(entry.group.Error, nil)
			})
		default:
			s.downloadGroupHeader(entry.group)
		}
	}).Label("抖音下载任务区域").
		Style(tokens.FlexFill, mygostyle.Gap(tokens.SpaceSmall), mygostyle.Padding(0, tokens.ScrollbarGutter, tokens.SpaceMedium, 0))
	s.downloadList = list
}

func (s *State) downloadGroupHeader(g *downloadGroup) {
	// Rebuilt as the group's state changes; the toggle bindings follow the revision.
	ui.DynamicOn(s.downloadRevision.Get, func(_ uint64) {
		s.downloadGroupHeaderBody(g)
	})
}

func (s *State) downloadGroupHeaderBody(g *downloadGroup) {
	panel("抖音批量："+g.Title, func() {
		ui.Row().Style(tokens.FillWidth, mygostyle.Padding(tokens.SpaceSmall), mygostyle.Gap(tokens.SpaceSmall)).Children(func() {
			ui.ButtonBase().Key("open").Style(mygostyle.Direction(mygostyle.Horizontal), tokens.FlexFillX, mygostyle.Gap(tokens.SpaceSmall), mygostyle.Align(mygostyle.Center)).Label(func() string {
				s.downloadRevision.Get()
				if g.Open {
					return "收起抖音批量：" + g.Title
				}

				return "展开抖音批量：" + g.Title
			}).
				FocusRing(true).Children(func() {
				ui.Icon(icons.Must("chevron-right")).Style(mygostyle.Width(16), mygostyle.Height(16), mygostyle.Rotate(func() float32 {
					s.downloadRevision.Get()
					if g.Open {
						return 90
					}

					return 0
				}))
				ui.Text(g.Title).Style(tokens.FlexFillX, mygostyle.MaxLines(1), mygostyle.FontWeight(mygostyle.Weight(tokens.WeightSemibold)))
			}).OnClick(func() { g.Open = !g.Open; s.refreshDownloads() })
			if g.Status == "active" || g.Status == "queued" {
				button("停止", components.ButtonOptions{Variant: components.ButtonOutline, Disabled: g.Stop}).OnClick(func() { s.stopGroup(g) })
			} else {
				if g.Failed > 0 || g.Status == "stopped" {
					button("继续 / 重试", components.ButtonOptions{Variant: components.ButtonPrimary}).OnClick(func() { s.resume(g) })
				}
				button("关闭", components.ButtonOptions{Variant: components.ButtonGhost}).OnClick(func() { s.dismiss(g) })
			}
		})
		ui.Row().Style(tokens.FillWidth, mygostyle.Padding(0, tokens.SpaceSmall, tokens.SpaceSmall)).Children(func() {
			caption(fmt.Sprintf("%s · 运行 %d · 完成 %d · 失败 %d", groupStatus(g), g.InFlight, g.Done, g.Failed))
		})
	})
}

func groupStatus(g *downloadGroup) string {
	if g.Stop && g.Status == "active" {
		return "停止中"
	}

	return map[string]string{"queued": "排队中", "active": "下载中", "done": "已完成", "stopped": "已停止"}[g.Status]
}

func (s *State) downloadCard(item *queuedVideo, batch bool) {
	// Rebuilt as the queue's discrete state changes; a download report only
	// moves the item's progress signal.
	viewport := ui.Current().Size()
	compact := ui.NewMemo(func() bool { return viewport.Get().Width < tokens.DownloadCompactBreakpoint })
	stacked := ui.NewMemo(func() bool { return viewport.Get().Width < tokens.DownloadInlineBreakpoint })
	ui.DynamicOn(s.downloadRevision.Get, func(_ uint64) {
		queued := item.Status == "active" || item.Status == "queued"
		panel("抖音下载作品："+title(item.Data), func() {
			row := ui.Row().Style(tokens.DownloadCard, mygostyle.When(compact, mygostyle.Direction(mygostyle.Vertical)))
			row.Children(func() {
				s.image(cover(item.Data), tokens.DownloadCoverWidth, tokens.DownloadCoverHeight, false)
				details := ui.Column().Key("details").Style(mygostyle.MinWidth(0), mygostyle.Gap(tokens.SpaceSmall))
				details.Style(
					mygostyle.Grow(1),
					mygostyle.When(compact, mygostyle.Grow(0), tokens.FillWidth),
				)
				details.Children(func() {
					ui.Column().Key("info").Style(tokens.FullWidth, mygostyle.Gap(tokens.DownloadCardGap)).Children(func() {
						ui.Text(title(item.Data)).Style(tokens.FillWidth, mygostyle.MaxLines(1), mygostyle.FontWeight(mygostyle.Weight(tokens.WeightSemibold))).Tooltip(title(item.Data)).TooltipFollowsPointer()
						if item.Data.Author.Nickname != "" {
							caption(item.Data.Author.Nickname)
						}
					})
					ui.Row().Key("actions").Label("抖音下载选项").Style(tokens.DownloadActions).Children(func() {
						options := []components.SelectOption[int]{{Value: -1, Label: "默认画质"}}
						for i, track := range item.Data.Video.BitRate {
							if first(track.PlayAddr.UrlList) != "" {
								label := downloadQualityLabel(track)
								options = append(options, components.SelectOption[int]{Value: i, Label: label})
							}
						}
						if len(item.Data.Images) == 0 {
							ui.Row().Key("quality-field").Style(mygostyle.Gap(tokens.SpaceSmall)).Children(func() {
								caption("画质")
								track := ui.NewSignal(item.Track)
								quality := components.Select(track, options, components.SelectOptions{Label: "抖音下载画质", Disabled: queued || batch}).Key("quality").OnChange(func() { item.Track = track.Get() })
								quality.Style(mygostyle.Width(tokens.DouyinDownloadQualityWidth), tokens.CompactDownloadControl, mygostyle.MinWidth(0), mygostyle.Radius(tokens.RadiusControl), mygostyle.FontSize(tokens.Font(tokens.FontButton)))
							})
						} else {
							caption(fmt.Sprintf("图集 · %d 张", len(item.Data.Images)))
						}

						ui.Show(func() bool { return !stacked.Get() }, func() { ui.Spacer() })
						// The area appears with the first report and follows the rest.
						ui.Show(func() bool { return item.progressSignal().Get().Phase != "" }, func() {
							status := ui.Column().Key("progress").Label("抖音下载进度").Style(mygostyle.MinWidth(0))
							status.Style(mygostyle.Width(tokens.DouyinDownloadProgressWidth), mygostyle.NoShrink(true),
								mygostyle.When(stacked, tokens.FillWidth, mygostyle.NoShrink(false)))
							status.Children(func() { progressView(item.progressSignal().Get) })
						})
						ui.Show(func() bool { return !stacked.Get() }, func() { ui.Spacer() })

						buttons := ui.Row().Key("buttons").Style(mygostyle.Gap(4))
						buttons.Style(mygostyle.When(stacked, tokens.FillWidth, mygostyle.Justify(mygostyle.End)))
						buttons.Children(func() {
							if !batch {
								label := "下载"
								if item.Status == "queued" {
									label = "已排队"
								} else if item.Status == "active" {
									label = "下载中"
								}
								components.CompactDownloadButton("封面", components.ButtonOptions{Variant: components.ButtonGhost, Disabled: s.backend == nil || queued || item.CoverBusy, Loading: item.CoverBusy}).OnClick(func() { s.saveCover(item) })
								components.CompactDownloadButton("移除", components.ButtonOptions{Variant: components.ButtonGhost, Disabled: queued || item.CoverBusy}).OnClick(func() {
									s.staged = slices.DeleteFunc(s.staged, func(v *queuedVideo) bool { return v == item })
									s.refreshDownloads()
								})
								components.CompactDownloadButton(label, components.ButtonOptions{Variant: components.ButtonPrimary, Disabled: queued || item.CoverBusy || s.backend == nil}).OnClick(func() { s.request([]*queuedVideo{item}) })
							}
						})
					})
					s.errorRow(item.Error, nil)
				})
			})
		})
	})
}

// historyKey names a download record. One path can be logged more than once,
// so the nth record with it counts, as the YouTube history does.
// Fields are exported so the unused linter counts them as used: they are only
// compared and hashed as a whole, never read one by one.
type historyKey struct {
	Path, ID string
	Nth      int
}

type historyRow struct {
	key  historyKey
	item download.HistoryItem
}

func (s *State) historyRows() []historyRow {
	s.resourceRevision.Get()
	items := s.history.Data.Items
	rows := make([]historyRow, 0, len(items))
	seen := make(map[historyKey]int, len(items))
	for _, item := range items {
		key := historyKey{Path: item.Path, ID: item.AwemeID}
		n := seen[key]
		seen[key] = n + 1
		key.Nth = n
		rows = append(rows, historyRow{key, item})
	}

	return rows
}

func (s *State) historyPage() {
	ui.Watch(func() string { return strings.TrimSpace(s.historySearch.Get()) }, func(query, previous string) {
		if query != previous || query != s.historyQuery {
			s.scheduleHistorySearch()
		}
	})
	panel("抖音历史工具栏", func() {
		ui.Row().Style(tokens.FillWidth, mygostyle.Padding(tokens.SpaceSmall), mygostyle.Gap(tokens.SpaceSmall)).Children(func() {
			ui.Text(func() string {
				s.resourceRevision.Get()
				return fmt.Sprintf("下载历史 · %d", s.history.Data.Total)
			}).Style(mygostyle.NoShrink(true), mygostyle.FontWeight(mygostyle.Weight(tokens.WeightSemibold)))
			field(s.historySearch, "搜索抖音下载历史", "搜索标题或作者", func() { s.loadHistory(false) }, true).Style(mygostyle.Grow(1))
			button("刷新历史", components.ButtonOptions{Variant: components.ButtonOutline, LoadingFn: s.historyLoading, Disabled: s.backend == nil}).OnClick(func() { s.loadHistory(false) })
			button("清空历史", components.ButtonOptions{Variant: components.ButtonGhost, Disabled: s.backend == nil}).Disabled(func() bool {
				s.resourceRevision.Get()
				return s.backend == nil || s.history.Data.Total == 0 || s.historyBusy
			}).OnClick(func() { s.clearOpen.Set(true) })
		})
	})
	ui.DynamicOn(func() string { s.resourceRevision.Get(); return s.history.Error }, func(message string) { s.errorRow(message, func() { s.loadHistory(false) }) })
	components.ScrollArea(s.scroll("history"), components.ScrollAreaOptions{}, func() {
		ui.Column().Style(tokens.FillWidth, mygostyle.Gap(tokens.SpaceSmall)).Children(func() {
			ui.For(s.historyRows,
				func(row historyRow) historyKey { return row.key },
				func(row historyRow) {
					v := row.item
					panel("抖音下载历史："+v.Title, func() {
						ui.Row().Style(tokens.FillWidth, mygostyle.Padding(tokens.DownloadCardPadding), mygostyle.Gap(tokens.SpaceMedium)).Children(func() {
							s.image(v.Cover, tokens.DownloadCoverWidth, tokens.DownloadCoverHeight, false)
							ui.Column().Style(tokens.FlexFillX, mygostyle.Gap(tokens.SpaceSmall)).Children(func() {
								ui.Row().Style(tokens.FillWidth, mygostyle.Gap(tokens.SpaceSmall)).Children(func() {
									ui.Text(v.Title).TooltipTruncated().TooltipFollowsPointer().Style(tokens.FlexFillX, mygostyle.MaxLines(2), mygostyle.FontWeight(mygostyle.Weight(tokens.WeightSemibold)))
									// 与 B 站、YouTube 的历史卡片同款紧凑操作按钮。
									components.CompactDownloadButton("本地打开", components.ButtonOptions{Variant: components.ButtonPrimary, Icon: icons.Must("play"), Disabled: s.runtime.OpenFile == nil}).OnClick(func() { s.openFile(v.Path, false) })
									components.CompactDownloadButton("打开目录", components.ButtonOptions{Variant: components.ButtonOutline, Icon: icons.Must("folder"), Disabled: s.runtime.OpenLocation == nil}).OnClick(func() { s.openFile(v.Path, true) })
									components.CompactDownloadButton("删除记录", components.ButtonOptions{Variant: components.ButtonGhost}).Disabled(func() bool { s.resourceRevision.Get(); return s.historyBusy }).OnClick(func() { s.changeHistory(func() error { return s.backend.DeleteDownloadHistory(v.AwemeID) }) })
								})
								caption(v.AuthorName + " · " + v.Downloaded)
								ui.Text(v.Path).Style(tokens.Metadata(), mygostyle.MaxLines(2)).TooltipTruncated().TooltipFollowsPointer()
							})
						})
					})
				},
			)
			s.historyFooter()
		})
	}).Key("history").HighlightText(components.SearchHighlight(s.historySearch.Get)).Style(tokens.FlexFillY)
	components.Dialog(s.clearOpen, components.DialogOptions{Title: "清空抖音下载历史", Description: "清空下载记录？本地文件会保留。", HideClose: s.historyBusy, KeepOnEscape: s.historyBusy}, func() {
		ui.Row().Style(mygostyle.Gap(tokens.SpaceSmall)).Children(func() {
			button("取消", components.ButtonOptions{Variant: components.ButtonOutline, Disabled: s.historyBusy}).OnClick(func() { s.clearOpen.Set(false) })
			button("确认清空", components.ButtonOptions{Variant: components.ButtonDanger, Loading: s.historyBusy}).OnClick(func() { s.changeHistory(s.backend.ClearDownloadHistory) })
		})
	})
}

// Only re-arm the visibility watcher for a new page or a change of load state.
func (s *State) historyFooter() {
	type footer struct {
		empty, failure string
		loading        bool
		offset         int
	}
	ui.DynamicOn(func() footer {
		s.resourceRevision.Get()
		count := len(s.history.Data.Items)
		f := footer{failure: s.historyMore.Error, offset: -1}
		if s.history.Loading || s.history.Error != "" {
			return f
		}
		if count == 0 {
			f.empty = "暂无下载历史"
			if s.historyQuery != "" {
				f.empty = "没有匹配的下载历史"
			}
		}
		if s.history.Data.HasMore && f.failure == "" && !s.historyBusy && !s.historySearchPending {
			f.loading = s.historyMore.Loading
			f.offset = count
		}
		return f
	}, func(f footer) {
		if f.empty != "" {
			empty(f.empty)
		}
		s.errorRow(f.failure, func() { s.loadHistory(true) })
		if f.loading {
			caption("正在加载更多")
		} else if f.offset >= 0 {
			components.AutoPageFooter(func() {
				s.loadHistory(true)
				if s.historyMore.Loading {
					s.refreshResources()
				}
			})
		}
	})
}
