package components

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kamiertop/videodown/internal/gui/icons"
	"github.com/kamiertop/videodown/internal/gui/imagecache"
	"github.com/kamiertop/videodown/internal/gui/tokens"
)

// ThumbnailOptions describes a fixed image frame or an aspect-ratio tile.
type ThumbnailOptions struct {
	Width, Height float32
	AspectRatio   float32
	Radius        float32
	Avatar        bool
}

// Thumbnail loads a size bucket when the frame becomes visible or needs
// more pixels. A mounted row keeps its own reference across LRU eviction.
func Thumbnail(opts ThumbnailOptions, cache *imagecache.Cache, url string, request func(*imagecache.Entry)) {
	c := ui.Current()
	current := ui.NewSignal(cache.Get(url))
	bitmap := func() *ui.Bitmap {
		if e := current.Get(); e != nil {
			return e.Bitmap.Get()
		}
		return nil
	}
	frame := ui.Box().Style(tokens.ImageFrame, s.Radius(opts.Radius))
	if opts.Width == 0 {
		frame.Style(tokens.FillWidth, s.AspectRatio(opts.AspectRatio))
	} else {
		frame.Style(s.Width(opts.Width), s.Height(opts.Height))
	}
	visible, size := frame.InView(ui.InViewOptions{}), frame.Size()
	ui.Watch(func() int {
		if !visible.Get() || url == "" {
			return 0
		}
		bounds := size.Get()
		if bounds.Width <= 0 || bounds.Height <= 0 {
			return 0
		}
		return imagecache.Side(max(bounds.Width, bounds.Height), c.Scale().Get()*c.Zoom())
	}, func(side, previous int) {
		old := current.Peek()
		if side == 0 {
			// InView also goes false for a hidden router page. Keep the
			// image there for the first frame of Back, before InView updates.
			// Only drop rows scrolled outside their clipping rectangle.
			if old != nil && previous != 0 && frame.Shown().Empty() {
				old.Release()
				current.Set(nil)
			}
			return
		}
		entry := cache.Get(url)
		if entry == nil && old != nil && old.Bitmap.Peek() != nil {
			entry = old
		}
		if entry == nil || (entry.Side != 0 && entry.Side < side) {
			entry = cache.Add(url)
			entry.Side = side
		}
		current.Set(entry)
		request(entry)
	})
	ui.OnCleanup(func() {
		if e := current.Peek(); e != nil {
			e.Release()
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
