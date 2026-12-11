package tokens

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// near tells whether two shown sizes or offsets are the same to within half a DIP.
func near(a, b float32) bool { return a-b < .5 && b-a < .5 }

// requireRect fails unless label shows at exactly want, to within half a DIP.
func requireRect(t *testing.T, tester *ui.Tester, label string, want ui.Rect) {
	t.Helper()
	r, ok := tester.Find(label)
	if !ok {
		t.Fatalf("%s not found", label)
	}
	if !near(r.X, want.X) || !near(r.Y, want.Y) || !near(r.W, want.W) || !near(r.H, want.H) {
		t.Errorf("%s shows at %v, want %v", label, r, want)
	}
}

// requireShown is requireRect for an element whose height is its text's: the
// place and width must match, and some height must show.
func requireShown(t *testing.T, tester *ui.Tester, label string, x, y, w float32) {
	t.Helper()
	r, ok := tester.Find(label)
	if !ok {
		t.Fatalf("%s not found", label)
	}
	if !near(r.X, x) || !near(r.Y, y) || !near(r.W, w) || r.H < 1 {
		t.Errorf("%s shows at %v, want x=%v y=%v w=%v and a height", label, r, x, y, w)
	}
}

// TestPlatformColumnsFillTheirCells pins the platform layout: the rail is the
// fixed first column and the pane the rest, both the full height. Each is a
// grid cell, so its size comes from the track; a Width(0)/Height(0) on either
// is a zero size, not a minimum, and leaves the rail as its padding and the
// pane (which clips) empty.
func TestPlatformColumnsFillTheirCells(t *testing.T) {
	const w, h = 1000.0, 700.0
	tester := ui.NewTester(func() {
		UseTheme()
		ui.Box().Style(PlatformColumns).Children(func() {
			ui.Column().Key("rail").Label("rail").Style(PlatformRail).Children(func() {
				ui.Text("RAIL-TEXT").Style(s.Width(s.Fill))
			})
			ui.Column().Key("pane").Label("pane").Style(PlatformPane).Children(func() {
				ui.Text("PANE-TEXT").Style(s.Width(s.Fill), s.Height(s.Fill))
			})
		})
	}, w, h)
	tester.Frame()
	requireRect(t, tester, "rail", ui.Rect{W: PlatformNavWidth, H: h})
	requireRect(t, tester, "pane", ui.Rect{X: PlatformNavWidth, W: w - PlatformNavWidth, H: h})
	// What the cells hold shows in full: the heading spans the rail's content
	// box (inside its padding and right border), the pane's text the pane.
	requireShown(t, tester, "RAIL-TEXT", 8, 8, PlatformNavWidth-8-8-BorderWidth)
	requireRect(t, tester, "PANE-TEXT", ui.Rect{X: PlatformNavWidth, W: w - PlatformNavWidth, H: h})
}

// TestFullPacksYieldToSiblings pins why Full* carry MinWidth(0)/MinHeight(0):
// a flex item's default minimum is the lesser of its given size and its
// content, so a Width(Fill) item keeps its 100% and pushes a sibling out of
// the row; with the minimum at 0 it shrinks to make room. Dropping the mins
// from these packs as "redundant with Fill" brings that back.
func TestFullPacksYieldToSiblings(t *testing.T) {
	tester := ui.NewTester(func() {
		UseTheme()
		ui.Row().Style(s.Width(200), s.Height(100)).Children(func() {
			ui.Column().Label("wide").Style(FullWidth).Children(func() {
				ui.Text("AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA").Style(s.NoWrap(true))
			})
			ui.Box().Label("fixed").Style(s.Width(50), s.Height(s.Fill))
		})
	}, 200, 100)
	tester.Frame()
	// A Row centers its items across the axis by default, so only the
	// horizontal facts are pinned: the Fill item gave up 50 to the sibling.
	wide, _ := tester.Find("wide")
	fixed, _ := tester.Find("fixed")
	if !near(wide.W, 150) || !near(fixed.X, 150) || !near(fixed.W, 50) {
		t.Errorf("wide shows at %v and fixed at %v, want wide 150 wide and fixed at x=150", wide, fixed)
	}

	tester = ui.NewTester(func() {
		UseTheme()
		ui.Column().Style(s.Width(200), s.Height(100)).Children(func() {
			ui.Box().Label("tall").Style(FullFill).Children(func() {
				ui.Box().Style(s.Width(s.Fill), s.Height(400))
			})
			ui.Box().Label("foot").Style(s.Width(s.Fill), s.Height(50))
		})
	}, 200, 100)
	tester.Frame()
	// Both items are Width(Fill), so their full rects are pinned: tall shrank
	// from 100 to 50 above the foot.
	requireRect(t, tester, "tall", ui.Rect{W: 200, H: 50})
	requireRect(t, tester, "foot", ui.Rect{Y: 50, W: 200, H: 50})
}

// TestMediaCardFillsItsCell pins the video tile: it stretches to its grid cell
// and may shrink below its content, as a MinWidth(0) says. A Width(0) there
// made every card zero wide, with its text wrapping down the edge.
func TestMediaCardFillsItsCell(t *testing.T) {
	const w, gap = 600.0, 8.0
	const cell = (w - 2*gap) / 3
	tester := ui.NewTester(func() {
		UseTheme()
		ui.Box().Style(s.Width(s.Fill), s.Columns(s.Repeat(3, s.Fr(1))), s.Gap(gap)).Children(func() {
			for _, label := range []string{"CARD-A", "CARD-B", "CARD-C"} {
				ui.ButtonBase().Style(MediaCard).Children(func() {
					ui.Text(label).Style(s.Width(s.Fill), s.Height(60))
				})
			}
		})
	}, w, 300)
	tester.Frame()
	for i, label := range []string{"CARD-A", "CARD-B", "CARD-C"} {
		requireRect(t, tester, label, ui.Rect{X: float32(i) * (cell + gap), W: cell, H: 60})
	}
}
