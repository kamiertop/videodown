package components

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PopupSelect builds a select whose trigger and option content come from its caller.
func PopupSelect[T comparable](value *ui.Signal[T]) *ui.SelectParts[T] {
	c := ui.Current()
	parts := ui.SelectBase(value)

	parts.Trigger.Style(s.Dynamic(func() s.Attr {
		t := c.Theme()
		return s.Of(s.Padding(t.Space(1.5), t.Space(6), t.Space(1.5), t.Space(2.5)), s.Radius(t.Radius))
	}), s.Justify(s.Start), s.Background(s.Palette.Surface), s.TextColor(s.Palette.Text),
		s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	parts.Trigger.DrawOver(func(p *ui.Painter, r ui.Rect) {
		t := c.Theme()
		size := t.Space(2)
		x, y := r.X+r.W-t.Space(3), r.Y+r.H/2
		var path ui.Path
		path.MoveTo(x-size*.35, y-size*.15).LineTo(x, y+size*.2).LineTo(x+size*.35, y-size*.15)
		p.StrokePath(&path, 1.5, s.Palette.TextMuted)
	})

	return parts
}

// SelectPopup displays the choices using the shared popup style.
func SelectPopup[T comparable](selectParts *ui.SelectParts[T], build func(ui.Element)) {
	c := ui.Current()

	selectParts.Popup(func(panel ui.Element) {
		panel.Style(s.Dynamic(func() s.Attr {
			t := c.Theme()

			return s.Of(s.Padding(t.Space(1)), s.Radius(t.Radius*1.5), s.Shadow(s.BoxShadow{
				Y: t.Space(1), Blur: t.Space(4), Color: s.RGBA(0, 0, 0, 0.14),
			}))
		}), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
		build(panel)
	})
}

// SelectItem styles one option and leaves its content to the caller.
func SelectItem[T comparable](selectParts *ui.SelectParts[T], value T, selected *ui.Signal[T]) ui.Element {
	c := ui.Current()

	return selectParts.Item(value).Style(s.Dynamic(func() s.Attr {
		t := c.Theme()
		return s.Of(s.Padding(t.Space(1.5), t.Space(2.5)), s.Radius(t.Radius))
	}), s.TextColor(s.Palette.Text), s.Hover(s.Background(s.Palette.SurfaceHover)),
		s.When(func() bool { return selected.Get() == value }, s.Background(s.Palette.Selection)))
}
