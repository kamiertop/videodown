package youtube

import (
	"context"
	"errors"
	"image"
	"image/color"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	yt "github.com/kamiertop/videodown/youtube"
)

func TestThumbnailShowsResultAndRetriesInPlace(t *testing.T) {
	state := NewState()
	pixel := color.RGBA{R: 220, A: 255}
	img := image.NewRGBA(image.Rect(0, 0, 1, 1))
	img.SetRGBA(0, 0, pixel)
	state.thumbnailLoader = func(context.Context, []string) (*ui.Bitmap, error) {
		return ui.NewBitmap(img), nil
	}
	var pending []func(error)
	state.runtime.Image = func(work func() error, done func(error)) {
		pending = append(pending, func(err error) {
			if err == nil {
				err = work()
			}
			done(err)
		})
	}
	test := ui.NewTester(func() {
		state.thumbnailFrame(yt.Video{ID: "video"}, 100, 60, "封面")
	}, 200, 120)
	t.Cleanup(test.Close)
	test.Frame()
	if len(pending) != 1 {
		t.Fatalf("queued %d thumbnail requests", len(pending))
	}
	pending[0](errors.New("network error"))
	test.Frame()
	if err := test.Click("重试封面：video"); err != nil {
		t.Fatal(err)
	}
	test.Frame()
	if len(pending) != 2 {
		t.Fatalf("queued %d thumbnail requests after retry", len(pending))
	}
	pending[1](nil)
	test.Frame()
	r, ok := test.Find("封面")
	if !ok || test.Image().RGBAAt(int(r.X+10), int(r.Y+10)) != pixel {
		t.Fatal("completed request did not paint its bitmap")
	}

	// A proxy change replaces the mounted entry and invalidates old jobs.
	invalidate := func() {
		state.thumbnails = nil
		state.thumbnailEpoch.Update(func(epoch uint64) uint64 { return epoch + 1 })
		test.Frame()
	}
	invalidate()
	invalidate()
	if len(pending) != 4 {
		t.Fatalf("proxy changes queued %d total requests, want 4", len(pending))
	}
	pending[2](errors.New("obsolete proxy failed"))
	test.Frame()
	if _, ok := test.Find("重试封面：video"); ok {
		t.Fatal("a stale reply replaced the current thumbnail state")
	}
	pending[3](nil)
	test.Frame()
	if test.Image().RGBAAt(int(r.X+10), int(r.Y+10)) != pixel {
		t.Fatal("thumbnail did not repaint after the proxy change")
	}
}

func TestThumbnailVisibleOnFirstFrameBack(t *testing.T) {
	state := NewState()
	router := ui.NewRouter("/playlist")
	router.Transition = ui.PageNone
	img := image.NewRGBA(image.Rect(0, 0, 1, 1))
	pixel := color.RGBA{R: 220, A: 255}
	img.SetRGBA(0, 0, pixel)
	requests := 0
	state.thumbnailLoader = func(context.Context, []string) (*ui.Bitmap, error) {
		requests++
		return ui.NewBitmap(img), nil
	}
	state.runtime.Image = func(work func() error, done func(error)) { done(work()) }
	tt := ui.NewTester(func() {
		router.View(func(page *ui.Route) {
			if page.Match("/playlist") {
				state.thumbnailFrame(yt.Video{ID: "v"}, 144, 81, "封面")
			} else {
				ui.Text("详情")
			}
		})
	}, 320, 240)
	t.Cleanup(tt.Close)
	tt.Advance(64 * time.Millisecond)
	check := func() {
		t.Helper()
		r, ok := tt.Find("封面")
		if !ok || tt.Image().RGBAAt(int(r.X+10), int(r.Y+10)) != pixel || requests != 1 {
			t.Fatalf("thumbnail missing, requests=%d", requests)
		}
	}
	check()
	router.Push("/details")
	tt.Advance(64 * time.Millisecond)
	router.Back()
	tt.Frame()
	check()
}
