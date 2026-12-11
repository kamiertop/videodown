package bilibili

import (
	"testing"
	"time"

	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kamiertop/videodown/internal/gui/components"
	"github.com/kamiertop/videodown/internal/gui/guiruntime"
)

func TestAutoPageFollowsScrollWithoutRebuildingContent(t *testing.T) {
	state := NewState()
	var pending []func()
	state.Configure(nil, guiruntime.Runtime{
		After: func(_ time.Duration, fn func()) func() {
			pending = append(pending, fn)
			return func() {}
		},
	})
	scroll := state.scroll("items")
	builds, loads := 0, 0
	tester := ui.NewTester(func() {
		ui.Dynamic(func() {
			state.resourceRevision.Get()
			builds++
			components.ScrollArea(scroll, components.ScrollAreaOptions{}, func() {
				ui.Box().Style(mygostyle.Height(2400), mygostyle.NoShrink(true))
			}).Style(mygostyle.Height(300))
			state.maybeAutoPage("items", "items", func() bool { return true }, func() { loads++ })
		})
	}, 500, 400)
	tester.Frame()
	// Let a first-layout timer check the now measured scroll range.
	for _, fn := range pending {
		fn()
	}
	pending = nil
	tester.Frame()
	if builds != 1 || loads != 0 {
		t.Fatalf("initial layout ran %d builds and %d loads", builds, loads)
	}

	scroll.ScrollTo(0, scroll.MaxY())
	tester.Frame()
	if len(pending) != 1 || builds != 1 {
		t.Fatalf("scroll queued %d timers and ran %d builds", len(pending), builds)
	}
	pending[0]()
	tester.Frame()
	if builds != 1 || loads != 1 || scroll.Y() != scroll.MaxY() {
		t.Fatalf("pagination ran %d builds and %d loads, scroll = %.1f/%.1f", builds, loads, scroll.Y(), scroll.MaxY())
	}
	if reads := tester.Untracked(); len(reads) != 0 {
		t.Fatalf("untracked reads: %v", reads)
	}
}
