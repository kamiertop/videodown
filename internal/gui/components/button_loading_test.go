package components

import (
	"hash/fnv"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/kamiertop/videodown/internal/gui/icons"
)

// look hashes what the tester shows in r: a spinner, an icon or an empty
// slot there each give another look.
func look(tt *ui.Tester) uint64 {
	const label = "刷新"
	box, ok := tt.Find(label)
	if !ok {
		return 0
	}
	img := tt.Image()
	h := fnv.New64a()
	for y := int(box.Y); y < int(box.Y+box.H); y++ {
		for x := int(box.X); x < int(box.X+box.W); x++ {
			c := img.RGBAAt(x, y)
			h.Write([]byte{c.R, c.G, c.B, c.A})
		}
	}

	return h.Sum64()
}

// TestButtonFollowsLoadingFn covers a button whose loading state is a function,
// for a toolbar that is built once and not rebuilt as a load ends: it is
// disabled and shows a spinner while the function says so, and neither after.
func TestButtonFollowsLoadingFn(t *testing.T) {
	loading := ui.NewSignal(false)
	icon := icons.Must("refresh-cw")
	tt := ui.NewTester(func() {
		Button("刷新", ButtonOptions{Variant: ButtonOutline, Icon: icon, Label: "刷新", LoadingFn: loading.Get}).Key("refresh")
	}, 320, 120)
	tt.Frame()
	state := func() (disabled bool, ok bool) {
		a, ok := tt.AccessByRole(ui.RoleButton, "刷新")
		return a.Disabled, ok
	}
	idle := look(tt)
	if disabled, ok := state(); !ok || disabled {
		t.Fatalf("idle: found=%v disabled=%v", ok, disabled)
	}
	loading.Set(true)
	tt.Frame()
	busy := look(tt)
	if disabled, ok := state(); !ok || !disabled || busy == idle {
		t.Fatalf("loading: found=%v disabled=%v look changed=%v", ok, disabled, busy != idle)
	}
	if !tt.HasText("刷新") {
		t.Fatalf("the label left while loading: %v", tt.Texts())
	}
	loading.Set(false)
	tt.Frame()
	if disabled, ok := state(); !ok || disabled || look(tt) != idle {
		t.Fatalf("settled: found=%v disabled=%v look restored=%v", ok, disabled, look(tt) == idle)
	}
	if reads := tt.Untracked(); len(reads) != 0 {
		t.Fatalf("LoadingFn was read outside a binding: %v", reads)
	}
}
