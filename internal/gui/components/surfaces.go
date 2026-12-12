// Package components provides shared themed UI elements.
package components

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kamiertop/videodown/internal/gui/tokens"
)

func Muted(text string) {
	ui.Text(text).
		Style(tokens.FillWidth, s.FontSize(tokens.Body()), s.LineHeight(tokens.LineHeight), s.TextColor(s.Palette.TextMuted))
}

// PathInput shows a path the user can select and copy but not edit, next to
// a browse button.
func PathInput(key string, value *ui.Signal[string], label, placeholder string) ui.Element {
	frame := ui.Row().Key(key).Style(tokens.FullWidth)
	frame.Children(func() {
		ui.TextInput(value).
			Placeholder(placeholder).ReadOnly(true).
			Label(label).
			Style(tokens.FullWidth, s.Radius(tokens.RadiusControl))
	})

	return frame
}

// CoverImage fills its frame while preserving the source aspect ratio.
func CoverImage[V ui.ImageValue](source V) {
	ui.Image(source).Fit(ui.Cover).Style(tokens.FillWidth, tokens.FillHeight)
}

// PlatformRailHeading labels the navigation above its buttons.
func PlatformRailHeading(label string) {
	ui.Text(label).Style(tokens.FillWidth, s.TextAlign(s.Center),
		s.FontSize(tokens.Font(tokens.FontCompact)), s.TextColor(s.Palette.TextMuted))
}

// AutoPageFooter requests the next page once its placeholder approaches the viewport.
// Mount only while another page is available and no request is in flight.
func AutoPageFooter(load func()) {
	footer := ui.Text("加载更多…").Style(tokens.MutedMeta())
	near := footer.InView(ui.InViewOptions{Margin: s.Pad(tokens.DynamicAutoLoadThreshold)})
	ui.Watch(near.Get, func(visible, _ bool) {
		if visible {
			load()
		}
	})
}
