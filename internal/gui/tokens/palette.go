package tokens

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LightPalette returns MyGo's light theme with a stable window accent.
func LightPalette() *ui.Theme {
	t := ui.LightTheme()
	keepAccent(t)
	return t
}

// DarkPalette returns MyGo's dark theme with a stable window accent.
func DarkPalette() *ui.Theme {
	t := ui.DarkTheme()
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
