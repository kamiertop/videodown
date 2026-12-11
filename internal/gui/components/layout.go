// Package components 滚动区域：绑定应用管理的滚动状态。
package components

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kamiertop/videodown/internal/gui/icons"
	"github.com/kamiertop/videodown/internal/gui/tokens"
)

// ScrollAreaOptions configure a ScrollArea.
type ScrollAreaOptions struct {
	// Label names the region for assistive technology.
	Label string
}

// ScrollArea scrolls children, optionally exposing the offset to its caller.
func ScrollArea(state *ui.ScrollState, opts ScrollAreaOptions, children func()) ui.Element {
	if children == nil {
		panic("layout: ScrollArea needs children")
	}
	view := ui.ScrollView()
	if state != nil {
		view.TrackScroll(state)
	}
	if opts.Label != "" {
		view.Label(opts.Label)
	}

	return view.Children(children)
}

// Disclosure shows or hides content under a keyboard-accessible header. The
// title is followed, so a count in it changes with what it counts.
func Disclosure(title func() string, open *ui.Signal[bool], content func()) ui.Element {
	c := ui.Current()

	return ui.Column().Style(tokens.FullWidth, s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Children(func() {
		ui.ButtonBase().Key("header").Label(title).Expanded(open).FocusRing(true).
			Style(tokens.FullWidth, s.Align(s.Center), s.Hover(s.Background(s.Palette.SurfaceHover)),
				s.Dynamic(func() s.Attr {
					space := c.Theme().Space(2)
					return s.Of(s.Padding(space), s.Gap(space))
				})).
			Children(func() {
				ui.Text(title).Style(tokens.FlexFillX)
				ui.Icon(func() *ui.SVG {
					if open.Get() {
						return icons.Must("chevron-down")
					}

					return icons.Must("chevron-right")
				}).Style(s.Width(16), s.Height(16), s.NoShrink(true))
			}).OnClick(func() { open.Update(func(v bool) bool { return !v }) })
		ui.Show(open, func() {
			ui.Column().Key("body").Style(tokens.FullWidth,
				s.Dynamic(func() s.Attr { return s.Padding(c.Theme().Space(2)) })).Children(content)
		})
	})
}
