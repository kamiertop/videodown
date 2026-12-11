package components

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kamiertop/videodown/internal/gui/icons"
	"github.com/kamiertop/videodown/internal/gui/tokens"
)

// ThumbnailOptions describes a fixed image frame or an aspect-ratio tile.
type ThumbnailOptions struct {
	Width, Height float32
	AspectRatio   float32
	Radius        float32
	Avatar        bool
}

// Thumbnail switches between a placeholder and a bitmap supplied by the
// caller. onVisible starts loading when the frame scrolls into view.
func Thumbnail(opts ThumbnailOptions, bitmap func() *ui.Bitmap, onVisible func()) {
	frame := ui.Box().Style(tokens.ImageFrame, s.Radius(opts.Radius))
	if opts.Width == 0 {
		frame.Style(tokens.FillWidth, s.AspectRatio(opts.AspectRatio))
	} else {
		frame.Style(s.Width(opts.Width), s.Height(opts.Height))
	}
	ui.Watch(frame.InView(ui.InViewOptions{}).Get, func(shown, _ bool) {
		if shown {
			onVisible()
		}
	})
	frame.Children(func() {
		ui.Show(func() bool { return bitmap() != nil }, func() {
			CoverImage(func() ui.ImageSource { return bitmap() })
		}, func() {
			name := "image"
			if opts.Avatar {
				name = "user"
			}
			ThumbnailPlaceholder(icons.Must(name))
		})
	})
}

// ThumbnailPlaceholder displays the muted icon used before an image loads.
func ThumbnailPlaceholder(icon *ui.SVG) {
	ui.Icon(icon).Style(s.Width(24), s.Height(24), s.TextColor(s.Palette.TextMuted))
}
