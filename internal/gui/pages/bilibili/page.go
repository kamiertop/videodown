// Package bilibili owns the native Bilibili views and their persistent UI state.
package bilibili

import (
	"context"

	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	biliapi "github.com/kamiertop/videodown/bilibili/api"
	bilidownload "github.com/kamiertop/videodown/bilibili/download"
	"github.com/kamiertop/videodown/internal/gui/components"
	"github.com/kamiertop/videodown/internal/gui/guiruntime"
	"github.com/kamiertop/videodown/internal/gui/icons"
	"github.com/kamiertop/videodown/internal/gui/imagecache"
	"github.com/kamiertop/videodown/internal/gui/navigation"
	"github.com/kamiertop/videodown/internal/gui/tokens"
)

// State contains data only: no frame-scoped elements or UI contexts.
// 各板块状态按域拆入子结构（定义在对应板块的文件里），不再全部平铺；
// 顶层只保留基础设施与跨板块共享的输入、选择状态。
type State struct {
	// 基础设施与生命周期。
	routeSeq, epoch uint64
	ctx             context.Context
	cancel          context.CancelFunc

	api             *biliapi.BiliBili
	downloadBackend *bilidownload.Service
	runtime         guiruntime.Runtime

	started, stopped    bool
	activePath, section string

	auth   authState        // 登录、二维码、账号资料（account.go）
	images imagecache.Cache // 封面与头像缓存

	follows followsState // 关注列表（authors.go）
	author  authorState  // UP 主主页：投稿、合集、系列（authors.go）
	library libraryState // 收藏夹与合集（favorites.go）
	dynamic dynamicState // 关注动态（dynamic.go）
	play    playState    // 播放历史（play_history.go）
	history historyState // 下载历史（library.go）
	stage   stageState   // 待下载暂存队列（staging.go）
	queue   queueState   // 暂存队列的解析与下载调度（download_queue.go）
	manual  manualState  // 链接解析（manual_download.go）
	batches batchState   // 批量下载会话（batch_download.go）

	// 顶层输入草稿与跨板块共享的卡片选择都是信号，由视图绑定跟随；
	// 页面重建时草稿和选择随 State 保留。
	link, authorInput *ui.Signal[string]
	selected          map[string]*ui.Signal[bool]
	searches          map[string]*ui.Signal[string]
	scrolls           map[string]*ui.ScrollState
	autoPages         map[string]*autoPageState
	downloadKeys      []any
	downloadRevision  *ui.Signal[uint64]
	resourceRevision  *ui.Signal[uint64]
	downloadList      *ui.ListElement[downloadRow, any]
}

func NewState() *State {
	return &State{
		downloadRevision: ui.NewSignal(uint64(0)), resourceRevision: ui.NewSignal(uint64(0)), history: historyState{actionError: ui.NewSignal("")},
		images:      make(imagecache.Cache),
		author:      authorState{tab: "uploads"},
		library:     libraryState{tab: "favorite"},
		dynamic:     dynamicState{picked: make(map[string]*ui.Signal[bool])},
		play:        playState{picked: make(map[string]*ui.Signal[bool])},
		stage:       stageState{keys: make(map[string]bool), sourceNames: make(map[string]string)},
		queue:       queueState{resolves: make(map[string]*queueResolve), progress: make(map[string]*ui.Signal[stagedProgress]), extraBusy: make(map[string]string), requested: make(map[string]bool)},
		link:        ui.NewSignal(""),
		authorInput: ui.NewSignal(""),
		selected:    make(map[string]*ui.Signal[bool]),
		searches:    make(map[string]*ui.Signal[string]),
		scrolls:     make(map[string]*ui.ScrollState),
		autoPages:   make(map[string]*autoPageState),
	}
}

// Link is the download-link draft, shared with deep links.
func (s *State) Link() *ui.Signal[string] { return s.link }

// Layout has a narrow left rail, a separate account
// entry at its foot, and a right pane that owns all content scrolling.
func (s *State) Layout(path func() string, navigate func(string), content func()) {
	p, _ := navigation.ByPath("/bilibili")
	section := ui.NewMemo(func() string { return p.CurrentSection(path()) })
	ui.Box().Key("bilibili-layout").Style(tokens.PlatformColumns).Children(func() {
		ui.Column().Key("rail").Label("哔哩哔哩导航").Style(tokens.PlatformRail).Children(func() {
			components.PlatformRailHeading("B 站")
			components.ScrollArea(s.scroll("menu"), components.ScrollAreaOptions{}, func() {
				ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Gap(6)).Children(func() {
					names := []string{"download", "user", "play", "star", "history", "clock"}
					labels := []string{"下载", "UP 主", "动态", "收藏 / 合集", "播放历史", "下载历史"}
					for i, item := range p.Sections()[:6] {
						navButton(item.Label, labels[i], names[i], func() bool {
							current := section.Get()
							return current == item.ID || item.ID == "favorite" && current == "collection"
						}, func() { navigate("/bilibili/" + item.ID) })
					}
				})
			}).Key("menu-scroll").Style(tokens.FlexFillY)
			ui.DynamicOn(func() string {
				s.resourceRevision.Get()
				if s.auth.loggedIn {
					return s.auth.account.Face
				}

				return ""
			}, func(face string) {
				if face != "" {
					ui.Column().Key("account-avatar").Style(mygostyle.Width(mygostyle.Fill), mygostyle.Align(mygostyle.Center), mygostyle.Gap(4)).Children(func() { s.image(face, 32, 32, true) })
				}
			})
			navButton("账号", "账号", "user", func() bool { return section.Get() == "profile" }, func() { navigate("/bilibili/profile") })
		})
		ui.Column().Style(tokens.PlatformPane).Children(content)
	})
}

// Enter updates the active section when the router changes paths.
func (s *State) Enter(path string) {
	p, _ := navigation.ByPath("/bilibili")
	section := p.CurrentSection(path)
	if s.activePath != path {
		s.routeSeq++
	}
	s.activePath = path
	if (section == "favorite" || section == "collection") && s.library.tab != section {
		s.library.tab = section
		s.selected = resetSelection(s.selected)
	}
	s.enter(section)
}

// Form scrolls independently of the rail and of other subroutes.
func (s *State) Form(path string, navigate func(string), goBack func()) {
	c := ui.Current()
	p, _ := navigation.ByPath("/bilibili")
	section := p.CurrentSection(path)
	mid, detail := navigation.BilibiliAuthorID(path)
	ui.Column().Key("content").Label("哔哩哔哩内容").Style(tokens.FlexFill).Children(func() {
		// download、history 与 up 自管内容滚动：up 的工具栏固定在顶部，
		// 仅关注列表在面板内滚动；up 的深层路由（UP 主主页）走下面的 detail 分支。
		if section == "download" || section == "history" || section == "up" && !detail {
			ui.Column().Key(path).Style(tokens.FillPane, tokens.PageContent, mygostyle.FontSize(tokens.Body())).Children(func() {
				switch section {
				case "history":
					s.watchHistorySearch()
					ui.DynamicOn(s.resourceRevision.Get, func(_ uint64) { s.downloadHistory() })
				case "up":
					s.authors(navigate)
				default:
					s.download()
				}
			})

			return
		}
		if detail {
			ui.Column().Key(path).Style(tokens.FillPane, tokens.PageContent, mygostyle.FontSize(tokens.Body())).Children(func() {
				s.authorRoute(mid, navigate, goBack)
			})

			return
		}
		ui.Show(detail, func() {
			ui.Column().Key(path).Style(tokens.FillPane, tokens.PageContent, mygostyle.FontSize(tokens.Body())).Children(func() {
				s.authorRoute(mid, navigate, goBack)
			})
		})
		components.ScrollArea(s.scroll(path), components.ScrollAreaOptions{}, func() {
			height := c.Size()
			body := ui.Column().Key(section).Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinHeight(func() mygostyle.Length {
				return mygostyle.Px(max(0, height.Get().Height-tokens.TitlebarHeight-2*tokens.BorderWidth))
			}), tokens.PageContent, mygostyle.FontSize(tokens.Body()))
			body.Children(func() {
				switch section {
				case "dynamic":
					s.dynamicPage(navigate)
				case "play-history":
					s.playHistoryPage(navigate)
				default:
					ui.DynamicOn(s.resourceRevision.Get, func(_ uint64) { s.Render(section, navigate) })
				}
			})
		}).Key(path).Style(tokens.FlexFill)
	})
}

func navButton(label, caption, icon string, active func() bool, action func()) {
	components.PlatformNavButton(caption, label, icons.Must(icon), active,
		mygostyle.NoShrink(true), mygostyle.Radius(tokens.RadiusMenu),
		mygostyle.BorderColor(mygostyle.Palette.Border.Alpha(.6)), mygostyle.TextColor(mygostyle.Palette.Text),
		mygostyle.Hover(mygostyle.Background(mygostyle.Palette.Selection)),
	).OnClick(action)
}

func (s *State) Render(section string, navigate func(string)) {
	switch section {
	case "download":
		s.download()
	case "up":
		s.authors(navigate)
	case "dynamic":
		s.dynamicPage(navigate)
	case "favorite", "collection":
		s.favorites(navigate)
	case "play-history":
		s.playHistoryPage(navigate)
	case "history":
		s.watchHistorySearch()
		s.downloadHistory()
	case "profile":
		s.profile()
	}
}

func (s *State) scroll(key string) *ui.ScrollState {
	if s.scrolls[key] == nil {
		s.scrolls[key] = ui.NewScrollState()
	}

	return s.scrolls[key]
}

// search is a list's filter draft; it lives in State so it survives rebuilds.
func (s *State) search(key string) *ui.Signal[string] {
	if s.searches[key] == nil {
		s.searches[key] = ui.NewSignal("")
	}

	return s.searches[key]
}
