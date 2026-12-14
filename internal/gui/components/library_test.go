package components

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/kamiertop/videodown/internal/gui/imagecache"
	"github.com/kamiertop/videodown/internal/gui/tokens"
)

func TestLibrarySplitKeepsDirectory(t *testing.T) {
	builds := 0
	tt := ui.NewTester(func() {
		tokens.UseTheme()
		LibrarySplit(ui.NewSignal(tokens.LibraryListWidth), func() { builds++; ui.Column().Label("folders").Style(tokens.FullFill) }, func() { ui.Column().Label("videos").Style(tokens.FullFill) })
	}, 1100, 680)
	t.Cleanup(tt.Close)
	bounds := func(label string) ui.Rect {
		t.Helper()
		tt.Advance(50 * time.Millisecond)
		r, ok := tt.Find(label)
		if !ok || r.H < 300 {
			t.Fatalf("missing %s: %v", label, r)
		}
		return r
	}
	start := bounds("folders")
	p := ui.Point{X: start.X + start.W + tokens.SpaceSmall/2, Y: start.Y + 100}
	tt.Drag(p, ui.Point{X: p.X + 64, Y: p.Y})
	resized := bounds("folders")
	if resized.W <= start.W {
		t.Fatalf("divider did not move: %v to %v", start, resized)
	}
	tt.Resize(760, 680)
	if r := bounds("videos"); r.W < 300 || r.X < resized.W {
		t.Fatalf("video pane does not fit beside directory: %v", r)
	}
	if r := bounds("folders"); r.W != resized.W || builds != 1 {
		t.Fatalf("lost width or recreated directory: %v builds=%d", r, builds)
	}
	tt.Resize(1100, 680)
	if r := bounds("folders"); r.W != resized.W || builds != 1 {
		t.Fatalf("lost wide layout: %v builds=%d", r, builds)
	}
}

func TestSearchHighlightFollowsQuery(t *testing.T) {
	query := ui.NewSignal("  视频 ")
	var h *ui.TextHighlight
	tt := ui.NewTester(func() {
		h = SearchHighlight(query.Get)
		ui.Column().HighlightText(h).Children(func() { ui.Text("视频 A"); ui.Text("视频 B") })
	}, 360, 240)
	t.Cleanup(tt.Close)
	tt.Frame()
	before := tt.Stats().Made
	for _, tc := range []struct {
		q     string
		count int
	}{{"视频", 2}, {"a", 1}, {"", 0}} {
		query.Set(tc.q)
		tt.Advance(48 * time.Millisecond)
		if h.Count() != tc.count || tt.Stats().Made != before {
			t.Fatalf("query %q matches %d, made %d", tc.q, h.Count(), tt.Stats().Made-before)
		}
	}
}

func TestThumbnailTracksScale(t *testing.T) {
	var cache imagecache.Cache
	var sides []int
	tt := ui.NewTester(func() {
		Thumbnail(ThumbnailOptions{Width: 48, Height: 48}, &cache, "face", func(e *imagecache.Entry) { sides = append(sides, e.Side) })
	}, 240, 160)
	t.Cleanup(tt.Close)
	tt.Advance(50 * time.Millisecond)
	tt.SetScale(2)
	tt.Advance(50 * time.Millisecond)
	if len(sides) != 2 || sides[0] != 64 || sides[1] != 96 {
		t.Fatalf("requested sizes %v", sides)
	}
}
