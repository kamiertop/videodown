package home

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kamiertop/videodown/internal/gui/assets"
	"github.com/kamiertop/videodown/internal/gui/tokens"
)

// routeItem is one platform entry on the home page.
type routeItem struct {
	id, label, path string
}

// routes is the static list of platform entries, keyed by id in ui.For.
var routes = []routeItem{
	{id: "bilibili", label: "进入BiliBili", path: "/bilibili/profile"},
	{id: "douyin", label: "进入抖音", path: "/douyin/profile"},
	{id: "youtube", label: "进入YouTube", path: "/youtube/download"},
}

// Render  shows centered platform links, no copy
// or cards. Buttons keep the icon-only entries accessible to the keyboard.
func Render(navigate func(string)) {
	viewport := ui.Current().Size()
	size := func() s.Length {
		width := viewport.Get().Width
		return s.Px(min(256, max(32, (width-2*24-6*32-32)/3)))
	}

	ui.Column().Key("home").
		Label("平台入口").
		Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).
		Children(func() {
			ui.Row().
				Style(s.Gap(24)).
				Children(func() {
					ui.For[routeItem](routes,
						func(item routeItem) string { return item.id },
						func(item routeItem) {
							ui.ButtonBase().
								Key(item.id).
								Label(item.label).
								Style(s.Padding(24, 32), s.Radius(tokens.RadiusPanel)).
								Children(func() {
									ui.Image(assets.Platform(item.id)).Style(s.Width(size), s.Height(size))
								}).
								OnClick(func() { navigate(item.path) })
						},
					)
				})
		})
}
