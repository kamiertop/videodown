package components

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kamiertop/videodown/internal/gui/tokens"
)

var platformNavButton = s.Of(
	s.Width(s.Fill), s.Height(tokens.PlatformNavItemHeight),
	s.Direction(s.Vertical), s.Align(s.Center), s.Justify(s.Center),
	s.Gap(7), s.Padding(4), s.BorderWidth(tokens.BorderWidth),
	s.BorderColor(s.Palette.Border), s.Background(s.Palette.Background),
)

var platformNavActive = s.Of(
	s.Background(s.Palette.Selection), s.TextColor(s.Palette.Text), s.BorderColor(s.Palette.Accent),
)

// PlatformNavButton renders a sidebar button with route-driven highlighting.
func PlatformNavButton(caption, label string, icon *ui.SVG, active func() bool, attrs ...s.Attr) ui.Element {
	return Button(caption, ButtonOptions{Variant: ButtonGhost, Icon: icon, Label: label}).
		Style(platformNavButton, s.FontSize(tokens.Font(tokens.FontCompact))).
		Style(attrs...).
		Style(s.When(active, platformNavActive))
}
