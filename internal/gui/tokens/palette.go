// The original warm palette is adapted from Onevra. See LICENSE.onevra.
package tokens

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Onevra pairs warm white and warm charcoal surfaces with a terracotta accent.
// Dark mode lifts the accent for legibility without changing its color family.
// Spacing and font size keep following MyGo.

// LightPalette returns the app's light palette.
func LightPalette() *ui.Theme {
	t := ui.LightTheme()
	accent := s.Hex("#bd481b")
	black := s.RGB(0, 0, 0)
	t.Background = s.Hex("#fcfbf9")
	t.Surface = s.Hex("#fefefd")
	t.SurfaceHover = s.Hex("#eceae4")
	t.SurfacePressed = s.Hex("#d9d7d2")
	t.Border = s.Hex("#deded5")
	t.Text = s.Hex("#33332f")
	t.TextMuted = s.Hex("#72726a")
	t.Accent = accent
	t.AccentHover = accent.Mix(black, 0.12)
	t.AccentPressed = accent.Mix(black, 0.25)
	t.AccentText = s.Hex("#ffffff")
	t.Danger = s.Hex("#b4444c")
	// Amber complements the warm accent while remaining distinct from danger.
	t.Warning = s.Hex("#b45309")
	t.Success = s.Hex("#059669")
	t.Selection = s.RGBA(230, 101, 43, 0.22)
	t.Focus = s.RGBA(185, 71, 22, 0.55)
	t.Scrollbar = t.Text.Alpha(.30)
	t.Radius = 8
	keepAccent(t)

	return t
}

// DarkPalette returns the app's dark palette.
// MyGo widgets branch on the Dark flag, so it stays set.
func DarkPalette() *ui.Theme {
	t := ui.DarkTheme()
	t.Dark = true
	accent := s.Hex("#ed986e")
	black := s.RGB(0, 0, 0)
	white := s.RGB(255, 255, 255)
	t.Background = s.Hex("#211f1c")
	t.Surface = s.Hex("#2b2925")
	t.SurfaceHover = s.Hex("#36332e")
	t.SurfacePressed = s.Hex("#403c36")
	t.Border = s.Hex("#504b43")
	t.Text = s.Hex("#eeeae2")
	t.TextMuted = s.Hex("#bdb6aa")
	t.Accent = accent
	t.AccentHover = accent.Mix(white, 0.12)
	t.AccentPressed = accent.Mix(black, 0.12)
	t.AccentText = s.Hex("#291b14")
	t.Danger = s.Hex("#e58f95")
	// Muted semantic colors stay readable without overpowering the accent.
	t.Warning = s.Hex("#e6b567")
	t.Success = s.Hex("#79bea1")
	t.Selection = accent.Alpha(0.24)
	t.Focus = accent.Alpha(0.8)
	t.Scrollbar = t.Text.Alpha(.35)
	t.Radius = 8
	keepAccent(t)

	return t
}

// keepAccent has the theme keep its accent in a window drawn inactive. MyGo
// otherwise draws such a window with the accent faded to InactiveAccent, as
// AppKit's controls turn gray. The desktop reports a window inactive while its
// title bar is dragged: every selected navigation button and primary button
// would turn gray for the length of the drag, which reads as buttons turning
// black. The zero color keeps the accent.
func keepAccent(t *ui.Theme) { t.InactiveAccent = s.Color{} }

// Palette returns the app's default colors for the requested appearance.
func Palette(dark bool) *ui.Theme {
	if dark {
		return DarkPalette()
	}

	return LightPalette()
}
