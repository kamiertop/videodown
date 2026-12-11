package bilibili

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kamiertop/videodown/internal/gui/components"
	"github.com/kamiertop/videodown/internal/gui/icons"
	"github.com/kamiertop/videodown/internal/gui/tokens"
)

var librarySectionHeader = s.Of(
	tokens.LibraryHeader, s.BorderColor(s.Palette.Border), s.BorderWidth(0, 0, tokens.BorderWidth, 0),
)

var libraryListEntry = s.Of(
	tokens.FullWidth, s.Gap(tokens.SpaceSmall), s.Radius(tokens.RadiusMenu),
	s.BorderWidth(tokens.BorderWidth), s.TextColor(s.Palette.Text), s.Overflow(s.Clip),
)

var libraryListHover = s.Of(
	s.Hover(s.Background(s.Palette.SurfaceHover)),
	s.FocusVisible(s.Background(s.Palette.SurfaceHover)),
)

func panel(label string, body func()) ui.Element {
	return ui.Column().Label(label).Style(
		tokens.PanelSurface, s.AlignSelf(s.Stretch), s.MinWidth(0), s.Overflow(s.Clip),
		s.BorderColor(s.Palette.Border.Alpha(.7)),
	).Children(body)
}

func button(label string, opts components.ButtonOptions) ui.Element {
	return components.Button(label, opts)
}

func unavailable(label, icon string) { //nolint:unused // 占位用的禁用按钮，后续页面会用到，保留备用
	button(label, components.ButtonOptions{Variant: components.ButtonOutline, Icon: icons.Must(icon), Disabled: true})
}

// textInput edits a draft the State holds, so the text outlives view rebuilds.
// Use the native editor in a rounded frame with the app's control radius.
func textInput(draft *ui.Signal[string], label, placeholder string, submit func(), showClear bool) ui.Element {
	frame, editor := components.RoundedInput(draft, label, placeholder, showClear, s.Width(s.Fill), s.Gap(6))
	if submit != nil {
		editor.OnSubmit(submit)
	}

	return frame
}

func empty(text, icon string) {
	ui.Column().Key("empty").Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(260), s.Padding(tokens.SpaceXLarge), s.Align(s.Center), s.Justify(s.Center), s.Gap(tokens.SpaceMedium)).Children(func() {
		ui.Icon(icons.Must(icon)).Style(s.Width(32), s.Height(32), s.TextColor(s.Palette.TextMuted))
		ui.Text(text).Style(s.FontSize(tokens.Body()), s.TextColor(s.Palette.TextMuted))
	})
}

func caption(text string) {
	ui.Text(text).Style(s.FontSize(tokens.Body()), s.TextColor(s.Palette.TextMuted))
}
