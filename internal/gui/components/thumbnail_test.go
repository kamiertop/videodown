package components

import (
	"image"
	"image/color"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kamiertop/videodown/internal/gui/imagecache"
)

func TestThumbnailBackRestoresFirstFrame(t *testing.T) {
	for _, tc := range []struct {
		name    string
		options ThumbnailOptions
	}{
		{"avatar", ThumbnailOptions{Width: 48, Height: 48, Radius: 24, Avatar: true}},
		{"cover", ThumbnailOptions{Width: 144, Height: 81}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			router := ui.NewRouter("/library/items")
			router.Transition = ui.PageNone
			var cache imagecache.Cache
			var loading *imagecache.Entry
			requests := 0
			request := func(entry *imagecache.Entry) {
				if !entry.Loading && entry.Bitmap.Peek() == nil {
					requests++
					loading = entry
					entry.Loading = true
				}
			}
			section := func(r *ui.Route) {
				if !r.Match("/items") {
					ui.Text("details")
					return
				}
				ui.Column().Label("tile").Children(func() { Thumbnail(tc.options, &cache, "picture", request) })
			}
			tt := ui.NewTester(func() {
				router.View(func(page *ui.Route) {
					if page.Match("/library/{section...}") {
						page.View(section)
					}
				})
			}, 360, 240)
			t.Cleanup(tt.Close)
			tt.Advance(64 * time.Millisecond)
			if loading == nil {
				t.Fatal("missing initial request")
			}
			red := color.RGBA{R: 220, G: 30, A: 255}
			img := image.NewRGBA(image.Rect(0, 0, 1, 1))
			img.SetRGBA(0, 0, red)
			loading.Loading = false
			loading.Bitmap.Set(ui.NewBitmap(img))
			tt.Frame()
			check := func() {
				t.Helper()
				r, ok := tt.Find("tile")
				if !ok {
					t.Fatal("missing tile")
				}
				got := tt.Image().RGBAAt(int(r.X+tc.options.Width/2), int(r.Y+tc.options.Height/2))
				if got != red || requests != 1 {
					t.Fatalf("pixel %v, requests %d", got, requests)
				}
			}
			check()
			for range 2 {
				router.Push("/library/details")
				tt.Advance(100 * time.Millisecond)
				if !tt.HasText("details") {
					t.Fatal("did not navigate away")
				}
				cache.Delete("picture") // Other pages may evict the image.
				router.Back()
				tt.Frame()
				check()
				tt.Advance(64 * time.Millisecond)
				check()
			}
		})
	}
}

func TestThumbnailDropsScrolledOutEntry(t *testing.T) {
	var cache imagecache.Cache
	scroll := ui.NewScrollState()
	var seen *imagecache.Entry
	tt := ui.NewTester(func() {
		ui.ScrollView().TrackScroll(scroll).Style(s.Height(160)).Children(func() {
			Thumbnail(ThumbnailOptions{Width: 64, Height: 64}, &cache, "picture", func(e *imagecache.Entry) {
				seen = e
				e.Bitmap.Set(ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 1, 1))))
			})
			ui.Box().Style(s.Height(800), s.NoShrink(true))
		})
	}, 320, 240)
	t.Cleanup(tt.Close)
	tt.Advance(64 * time.Millisecond)
	initial := seen
	if initial == nil || scroll.MaxY() == 0 {
		t.Fatal("thumbnail or scroll area missing")
	}
	scroll.ScrollTo(0, scroll.MaxY())
	tt.Advance(64 * time.Millisecond)
	cache.Delete("picture")
	scroll.ScrollTo(0, 0)
	tt.Advance(64 * time.Millisecond)
	if seen == initial || seen != cache.Get("picture") {
		t.Fatal("scrolled-out row retained an evicted bitmap")
	}
}
