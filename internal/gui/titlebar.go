package gui

import (
	"runtime"
	"strings"

	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kamiertop/videodown/internal/gui/assets"
	"github.com/kamiertop/videodown/internal/gui/components"
	"github.com/kamiertop/videodown/internal/gui/icons"
	"github.com/kamiertop/videodown/internal/gui/tokens"
)

// ellipsisVertical is the vertical three-dots control, as Lucide's
// more-vertical.
var ellipsisVertical = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="5" r="1"/><circle cx="12" cy="12" r="1"/><circle cx="12" cy="19" r="1"/></svg>`))

// arrowLeft and arrowRight point through history, as a browser toolbar's.
var (
	arrowLeft  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round"><path d="m12 19-7-7 7-7"/><path d="M19 12H5"/></svg>`))
	arrowRight = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round"><path d="m12 5 7 7-7 7"/><path d="M5 12h14"/></svg>`))
)

var (
	titleBarSide   = mygostyle.Of(tokens.FlexFillX, mygostyle.Align(mygostyle.Center))
	navigationIcon = mygostyle.Of(mygostyle.Width(20), mygostyle.Height(20))
	titleBarIcon   = mygostyle.Of(mygostyle.Width(16), mygostyle.Height(16))
)

// Equal side columns keep the brand at the window center independently of
// navigation and control widths.
func (s *Shell) titleBar() {
	c := ui.Current()
	space := func(multiplier float32) float32 { return c.Theme().Space(multiplier) }
	ui.Row().Style(
		tokens.FullWidth,
		mygostyle.MinHeight(tokens.TitlebarHeight),
		mygostyle.NoShrink(true),
		mygostyle.Dynamic(func() mygostyle.Attr { return mygostyle.Of(mygostyle.Padding(0, space(3)), mygostyle.Gap(space(2))) }),
		mygostyle.Background(mygostyle.Palette.
			Surface),
		mygostyle.BorderColor(mygostyle.Palette.
			Border),
		mygostyle.BorderWidth(0, 0, tokens.BorderWidth, 0),
	).
		DragWindow().Children(func() {
		ui.Row().Style(titleBarSide, mygostyle.Gap(func() float32 { return space(1) })).Children(func() {
			s.historyButton(-1)
			s.historyButton(1)
			s.topNavigation()
		})
		titleBrand()
		ui.Row().Style(titleBarSide, mygostyle.Justify(mygostyle.End), mygostyle.Gap(8)).Children(func() {
			s.githubButton()
			s.windowButtons()
		})
	})
}

func titleBrand() {
	c := ui.Current()
	ui.Row().Label("应用标识").Style(mygostyle.NoShrink(true), mygostyle.Gap(func() float32 { return c.Theme().Space(1.5) })).Children(func() {
		ui.Image(assets.AppIcon).Style(mygostyle.Width(25), mygostyle.Height(25))
		ui.Text(appName).
			Style(mygostyle.Font(tokens.SerifFont), mygostyle.FontSize(tokens.Font(tokens.FontHeading)), mygostyle.FontWeight(mygostyle.Weight(
				tokens.WeightSemibold)), mygostyle.SingleLine(true))
	})
}

// topNavigation links the main application pages. All hit areas
// are buttons, so clicking them never starts a title-bar window drag.
func (s *Shell) topNavigation() {
	c := ui.Current()
	showLabels := ui.NewMemo(func() bool {
		// Reserve room for both the larger labels and the centered brand.
		scale := max(1, c.Preferences().TextScale)
		return c.Size().Get().Width >= 1000+300*(scale-1)
	})
	ui.Row().Key("top-nav").Style(mygostyle.NoShrink(true), mygostyle.Gap(4), mygostyle.Margin(0, 8, 0, 0)).Children(func() {
		for _, item := range []struct{ path, label, icon string }{
			{"/", "首页", "home"}, {"/bilibili", "B 站", "bilibili"}, {"/douyin", "抖音", "douyin"}, {"/youtube", "YouTube", "youtube"},
		} {
			button := ui.ButtonBase().Key(item.path).Style(mygostyle.Height(32), mygostyle.NoShrink(true), mygostyle.Padding(0, 8), mygostyle.Gap(5), mygostyle.Radius(tokens.RadiusChrome), mygostyle.FontWeight(mygostyle.Weight(
				tokens.WeightSemibold))).Label("前往" + item.label).Tooltip(item.label)
			button.Style(mygostyle.TextColor(mygostyle.Palette.Text),
				mygostyle.Hover(mygostyle.Background(mygostyle.Palette.SurfaceHover), mygostyle.TextColor(mygostyle.Palette.Text)),
				mygostyle.When(func() bool {
					path := s.router.Path()
					return path == item.path || item.path != "/" && strings.HasPrefix(path, item.path+"/")
				}, mygostyle.Background(mygostyle.Palette.Selection), mygostyle.TextColor(mygostyle.Palette.Text)),
			).Children(func() {
				if item.icon == "home" {
					ui.Icon(homeIcon).Style(navigationIcon)
				} else {
					ui.Image(assets.Platform(item.icon)).Style(navigationIcon)
				}
				ui.Show(showLabels, func() { ui.Text(item.label).Style(mygostyle.SingleLine(true)) })
			})
			button.OnClick(func() {
				path := s.router.Path()
				if path != item.path && (item.path == "/" || !strings.HasPrefix(path, item.path+"/")) {
					s.router.Push(item.path)
				}
			})
		}
	})
}

func (s *Shell) githubButton() {
	c := ui.Current()
	components.IconButton(assets.GitHub, "打开 GitHub 仓库", components.IconButtonOptions{Tooltip: "GitHub"}).Key("github").
		Style(mygostyle.Width(32), mygostyle.Height(32)).OnClick(func() { c.OpenURL(assets.RepositoryURL) })
}

var homeIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m3 10 9-7 9 7v10a1 1 0 0 1-1 1h-5v-8H9v8H4a1 1 0 0 1-1-1Z"/></svg>`))

// historyButton goes d pages through the router's history, disabled at its
// ends.
func (s *Shell) historyButton(d int) {
	back, forward := "Alt+←", "Alt+→"
	if runtime.GOOS == "darwin" {
		back, forward = "⌘[", "⌘]"
	}
	key, label, icon, shortcut := "back", "后退", arrowLeft, back
	if d > 0 {
		key, label, icon, shortcut = "forward", "前进", arrowRight, forward
	}
	// Router.View handles both the platform shortcuts and mouse side buttons.
	ui.ButtonBase().Key(key).Label(label).Tooltip(label+"（"+shortcut+" · 鼠标侧键）").
		Style(mygostyle.Width(32), mygostyle.Height(32), mygostyle.NoShrink(true),
			mygostyle.Radius(tokens.RadiusChrome),
			mygostyle.TextColor(mygostyle.Palette.Text),
			mygostyle.Hover(mygostyle.Background(mygostyle.Palette.SurfaceHover)),
			mygostyle.Pressed(mygostyle.Background(mygostyle.Palette.Selection)),
			mygostyle.Disabled(mygostyle.TextColor(mygostyle.Palette.TextMuted))).
		Disabled(func() bool {
			if d > 0 {
				return !s.router.CanGoForward()
			}
			return !s.router.CanGoBack()
		}).Children(func() { ui.Icon(icon).Style(navigationIcon) }).OnClick(func() { s.router.Go(d) })
}

// windowButtons draws the app's settings control and the window's.
func (s *Shell) windowButtons() {
	ui.Row().Style(mygostyle.Gap(4), mygostyle.NoShrink(true)).Children(func() {
		components.IconButton(ellipsisVertical, "打开设置", components.IconButtonOptions{}).
			Style(mygostyle.Margin(0, 4, 0, 0)).OnClick(func() { s.router.Push("/settings") })

		windowButton("win-min", icons.Must("minus"), "最小化", false).OnClick(func() {
			s.win.Minimize()
		})
		isMax := s.win != nil && s.win.IsMaximized()
		icon, label := icons.Must("square"), "最大化"
		if isMax {
			icon, label = icons.Must("copy"), "还原"
		}
		windowButton("win-max", icon, label, false).OnClick(func() {
			if isMax {
				s.win.Unmaximize()
			} else {
				s.win.Maximize()
			}
		})
		windowButton("win-close", icons.Must("x"), "关闭", true).OnClick(func() {
			// Closing during the view's build destroys the window on its
			// own render stack, which crashes GTK's teardown of the
			// transparent surface; Update defers past this frame.
			s.win.Update(func() { s.win.Close() })
		})
	})
}

// windowButton is one borderless chrome control, tinted red on hover when
// danger, as the close button's, and muted when disabled.
func windowButton(key string, icon *ui.SVG, label string, danger bool) ui.Element {
	b := ui.ButtonBase().Key(key).
		Style(mygostyle.Width(tokens.MinHitSize), mygostyle.Height(tokens.MinHitSize), mygostyle.Radius(tokens.RadiusChrome)).
		Label(label)
	b.Style(mygostyle.TextColor(mygostyle.Palette.TextMuted))
	if danger {
		b.Style(mygostyle.Hover(mygostyle.Background(mygostyle.Palette.Danger), mygostyle.TextColor(mygostyle.Hex("#FFF8EE"))),
			mygostyle.Dynamic(func() mygostyle.Attr {
				color := ui.Current().Theme().Danger.Mix(mygostyle.RGB(0, 0, 0), .25)
				return mygostyle.Pressed(mygostyle.Background(color), mygostyle.TextColor(mygostyle.Hex("#FFF8EE")))
			}))
	} else {
		b.Style(mygostyle.Hover(mygostyle.Background(mygostyle.Palette.SurfaceHover), mygostyle.TextColor(mygostyle.Palette.Text)),
			mygostyle.Pressed(mygostyle.Background(mygostyle.Palette.Selection), mygostyle.TextColor(mygostyle.Palette.Text)))
	}
	b.Children(func() { ui.Icon(icon).Style(titleBarIcon) })

	return b
}
