package tokens

import (
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// accentPatch paints the window's theme accent over its whole area.
func accentPatch(theme func() *ui.Theme) *ui.Tester {
	return ui.NewTester(func() {
		ui.Current().SetTheme(theme())
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.Palette.Accent))
	}, 40, 40)
}

// TestAccentStaysWhileInactive pins that the app's palettes keep their accent
// in a window drawn inactive. The desktop reports a window inactive while its
// title bar is dragged, and MyGo then draws a theme whose accent faded to
// InactiveAccent: every selected navigation button and primary button would
// turn gray for the length of the drag, which reads as buttons turning black.
func TestAccentStaysWhileInactive(t *testing.T) {
	for _, tc := range []struct {
		name  string
		theme func() *ui.Theme
		base  func() *ui.Theme
	}{
		{"light", LightPalette, ui.LightTheme},
		{"dark", DarkPalette, ui.DarkTheme},
	} {
		t.Run(tc.name, func(t *testing.T) {
			base := tc.base().Accent
			accent := color.RGBA{R: base.R, G: base.G, B: base.B, A: base.A}
			tester := accentPatch(tc.theme)
			t.Cleanup(tester.Close)
			tester.Frame()
			if before := tester.Image().RGBAAt(20, 20); before != accent {
				t.Fatalf("active accent = %v, want %v", before, accent)
			}
			tester.SetWindowActive(false)
			if after := tester.Image().RGBAAt(20, 20); after != accent {
				t.Fatalf("inactive accent = %v, want the accent kept %v", after, accent)
			}
			tester.SetWindowActive(true)
			if again := tester.Image().RGBAAt(20, 20); again != accent {
				t.Fatalf("accent after the window is active again = %v, want %v", again, accent)
			}
		})
	}
}

// TestDefaultThemeFadesItsAccent shows the mechanism the palettes opt out of:
// MyGo's own theme fades its accent while the window is inactive.
func TestDefaultThemeFadesItsAccent(t *testing.T) {
	tester := accentPatch(ui.LightTheme)
	t.Cleanup(tester.Close)
	tester.Frame()
	before := tester.Image().RGBAAt(20, 20)
	tester.SetWindowActive(false)
	if after := tester.Image().RGBAAt(20, 20); after == before {
		t.Fatalf("MyGo's default theme kept its accent %v while inactive; the opt-out above would prove nothing", after)
	}
}
