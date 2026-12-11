package components

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kamiertop/videodown/internal/gui/tokens"
)

// MenuButton shares stable geometry and selected decoration across page menus.
func MenuButton(label string, icon *ui.SVG, active func() bool) ui.Element {
	return Button(label, ButtonOptions{Variant: ButtonGhost, Icon: icon, Label: label}).
		Style(s.FontSize(tokens.Body()), s.Radius(tokens.RadiusMenu), s.BorderWidth(tokens.BorderWidth),
			s.BorderColor(s.Transparent), s.NoShrink(true), s.When(active, platformNavActive))
}

// SwitchOptions configure a SettingsSwitch.
type SwitchOptions struct {
	Disabled bool
	// Description is read out after the label.
	Description string
}

// SettingsSwitch gives a settings row an accessible switch.
func SettingsSwitch(value *ui.Signal[bool], label string, opts SwitchOptions) ui.Element {
	sw := ui.Switch(value, label).Style(s.NoShrink(true)).Disabled(opts.Disabled)
	if opts.Description != "" {
		sw.Description(opts.Description)
	}

	return sw
}

// SpinnerOptions configure a Spinner. Size is 16 DIPs when zero.
type SpinnerOptions struct {
	Size float32
	// Label is read out and shown beside the mark.
	Label string
	// LabelFunc, when set, is followed in place of Label, as a countdown that changes.
	LabelFunc func() string
	ShowLabel bool
}

// Spinner turns a ring while work is pending.
func Spinner(opts SpinnerOptions) ui.Element {
	size := opts.Size
	if size == 0 {
		size = 16
	}
	label := opts.LabelFunc
	if label == nil {
		label = func() string {
			if opts.Label == "" {
				return "加载中"
			}

			return opts.Label
		}
	}
	row := ui.Row().Style(s.Gap(8))
	row.Children(func() {
		ui.Spinner().Style(s.Width(size), s.Height(size), s.NoShrink(true)).Label(label)
		if opts.ShowLabel {
			ui.Text(label).Style(s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
		}
	})

	return row
}
