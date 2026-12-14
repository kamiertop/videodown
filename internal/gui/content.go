package gui

import (
	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kamiertop/videodown/internal/gui/navigation"
	"github.com/kamiertop/videodown/internal/gui/pages/home"
)

func (s *Shell) content() {
	ui.Watch(s.router.Path, func(path, _ string) {
		if s.win != nil && !s.win.IsDestroyed() {
			s.activatePlatform()
		}
		current, _ := navigation.ByPath(path)
		if current.ID == "bilibili" {
			s.pages.Bilibili.Enter(path)
		} else {
			s.pages.Bilibili.Leave()
		}
		if current.ID == "douyin" {
			s.pages.Douyin.Enter(path)
		} else {
			s.pages.Douyin.Leave()
		}
	})
	ui.Watch(s.router.Path, func(path, previous string) {
		s.router.Transition = ui.PageFade
		current, _ := navigation.ByPath(path)
		prior, _ := navigation.ByPath(previous)
		if current.ID == prior.ID {
			switch current.ID {
			case "bilibili", "douyin", "youtube":
				s.router.Transition = ui.PageNone
			}
		}
	})
	s.router.View(s.renderRoute)
}

func (s *Shell) renderRoute(r *ui.Route) {
	p, ok := navigation.ByPath(r.Path())
	if !ok {
		r.Title("未找到")
		ui.Text("页面不存在：" + r.Path())
		return
	}
	r.Title(p.Label)
	if p.ID == "home" {
		home.Render(s.router.Push)
		return
	}
	if r.Match("/youtube/{section...}") {
		s.pages.YouTube.Layout(s.router.Path, s.router.Push, func() {
			r.View(func(part *ui.Route) {
				path := "/youtube"
				if part.Path() != "/" {
					path += part.Path()
				}
				s.pages.YouTube.Form(path, s.scroll(path))
			})
		})

		return
	}
	if r.Match("/settings/{section...}") {
		s.pages.Settings.Layout(p, s.router.Path, s.router.Push, func() {
			// Sections are peers, including /settings itself (the general page).
			// Apply one fade to this nested view instead of inferring depth.
			r.View(func(section *ui.Route) {
				path := "/settings"
				if section.Path() != "/" {
					path += section.Path()
				}
				ui.DynamicOn(s.settingsSignal().Get, func(_ uint64) { s.pages.Settings.Form(p, path, s.settingsServices(), s.scroll(path)) })
			})
		})

		return
	}
	if r.Match("/bilibili/{section...}") {
		s.pages.Bilibili.Layout(s.router.Path, s.router.Push, func() {
			r.View(func(section *ui.Route) {
				path := "/bilibili"
				if section.Path() != "/" {
					path += section.Path()
				}
				s.pages.Bilibili.Form(path, s.router.Push, func() {
					if s.router.CanGoBack() {
						s.router.Back()
					} else {
						s.router.Push("/bilibili/up")
					}
				})
			})
		})

		return
	}
	if r.Match("/douyin/{section...}") {
		s.pages.Douyin.Layout(s.router.Path, s.router.Push, func() {
			r.View(func(section *ui.Route) {
				path := "/douyin" + section.Path()
				if section.Match("/favorite/{selection...}") {
					// Keep the catalog mounted. Each selection gets a history
					// entry, while Enter updates the shared video list in place.
					path = "/douyin/favorite"
					section.View(func(*ui.Route) {}).Style(mygostyle.Grow(0), mygostyle.Height(0))
				}
				s.pages.Douyin.Form(path, s.router.Push, func() {
					if s.router.CanGoBack() {
						s.router.Back()
					} else {
						s.router.Push("/douyin/user")
					}
				})
			})
		})

		return
	}

	ui.Text("页面不存在：" + r.Path())
}

// Activate only the current route, never pages retained for a transition.
// Each platform guards its own initialization so returning preserves its state.
func (s *Shell) activatePlatform() {
	page, ok := navigation.ByPath(s.router.Path())
	if !ok {
		return
	}
	switch page.ID {
	case "bilibili":
		s.pages.Bilibili.Start()
	case "douyin":
		s.pages.Douyin.Start()
	case "youtube":
		s.pages.YouTube.Start()
	}
}
