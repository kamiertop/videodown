package youtube

import (
	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kamiertop/videodown/internal/gui/components"
	"github.com/kamiertop/videodown/internal/gui/icons"
	"github.com/kamiertop/videodown/internal/gui/navigation"
	"github.com/kamiertop/videodown/internal/gui/tokens"
)

func (s *State) Layout(path func() string, navigate func(string), content func()) {
	page, _ := navigation.ByPath("/youtube")
	section := ui.NewMemo(func() string { return page.CurrentSection(path()) })
	ui.Box().Key("youtube-layout").Style(tokens.PlatformColumns).Children(func() {
		ui.Column().Key("rail").
			Label("YouTube 导航").Style(tokens.PlatformRail).
			Children(func() {
				components.PlatformRailHeading("YouTube")
				for _, item := range []struct{ id, label, icon string }{{"download", "下载", "download"}, {"playlist", "播放列表", "list"}, {"history", "下载历史", "clock"}} {
					components.PlatformNavButton(item.label, "YouTube"+item.label, icons.Must(item.icon), func() bool {
						return section.Get() == item.id
					}).Key(item.id).OnClick(func() { navigate("/youtube/" + item.id) })
				}
				ui.Column().Style(mygostyle.Grow(1))
				components.PlatformNavButton("账号", "YouTube账号", icons.Must("user"), func() bool {
					return section.Get() == "profile"
				}).Key("profile").OnClick(func() { navigate("/youtube/profile") })
			})
		ui.Column().Key("body").Label("YouTube 功能区域").Style(tokens.PlatformPane).Children(content)
	})
}
