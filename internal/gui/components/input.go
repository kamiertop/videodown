package components

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kamiertop/videodown/internal/gui/icons"
	"github.com/kamiertop/videodown/internal/gui/tokens"
)

type CheckboxOptions struct {
	Disabled bool
}

func Checkbox(value *ui.Signal[bool], label string, opts CheckboxOptions) ui.Element {
	return ui.Checkbox(value, label).Disabled(opts.Disabled)
}

type ToggleOptions struct {
	Icon     *ui.SVG
	Disabled bool
	Label    string
}

func Toggle(on *ui.Signal[bool], label string, opts ToggleOptions) ui.Element {
	b := ui.ToggleBase(on).Disabled(opts.Disabled).Style(
		s.Dynamic(func() s.Attr {
			t := ui.Current().Theme()
			return s.Of(s.Padding(t.Space(1.5), t.Space(3.5)), s.Gap(t.Space(2)), s.Radius(t.Radius))
		}),
		s.TextColor(s.Palette.Text), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Hover(s.Background(s.Palette.SurfaceHover)), s.Pressed(s.Background(s.Palette.SurfacePressed)),
		s.Checked(s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText), s.BorderColor(s.Palette.Accent)),
	)
	name := opts.Label
	if name == "" {
		name = label
	}

	return b.Label(name).Children(func() {
		if opts.Icon != nil {
			ui.Icon(opts.Icon).Style(s.Width(buttonSpinnerSize), s.Height(buttonSpinnerSize))
		}
		if label != "" {
			ui.Text(label).Style(s.SingleLine(true))
		}
	})
}

type SliderOptions struct {
	Min, Max float64
	Step     float64
	Disabled bool
	Label    string
}

func Slider(value *ui.Signal[float64], opts SliderOptions) ui.Element {
	lo, hi := opts.Min, opts.Max
	if lo == 0 && hi == 0 {
		lo, hi = 0, 100
	}
	step := opts.Step
	if step == 0 {
		step = 1
	}

	return ui.Slider(value, lo, hi).Step(step).Label(opts.Label).Disabled(opts.Disabled)
}

type NumberInputOptions struct {
	Min, Max float64
	Step     float64
	Label    string
	Disabled bool
}

func NumberInput(value *ui.Signal[float64], opts NumberInputOptions) ui.Element {
	lo, hi := opts.Min, opts.Max
	if lo == 0 && hi == 0 {
		lo, hi = -1e9, 1e9
	}
	step := opts.Step
	if step == 0 {
		step = 1
	}

	return ui.NumberInput(value, lo, hi, step).Label(opts.Label).Disabled(opts.Disabled).Element
}

type SelectOption[T comparable] struct {
	Value    T
	Label    string
	Disabled bool
}

type SelectOptions struct {
	Disabled bool
	Label    string
}

func SelectLabel[T comparable](options []SelectOption[T], v T) (string, bool) {
	for _, option := range options {
		if option.Value == v {
			return option.Label, true
		}
	}

	return "", false
}

func Select[T comparable](value *ui.Signal[T], options []SelectOption[T], opts SelectOptions) ui.Element {
	parts := PopupSelect(value)
	trigger := parts.Trigger.Style(s.MinHeight(tokens.InputHeight), s.MinWidth(0)).
		Label(opts.Label).Disabled(opts.Disabled)
	trigger.Children(func() {
		ui.Text(func() string {
			if label, ok := SelectLabel(options, value.Get()); ok {
				return label
			}

			return "请选择"
		}).Style(s.SingleLine(true), s.Grow(1))
	})
	if !opts.Disabled {
		SelectPopup(parts, func(ui.Element) {
			ui.ScrollView().Style(tokens.FillWidth, s.MaxHeight(280)).Children(func() {
				if len(options) == 0 {
					ui.Text("没有可选项").Style(s.TextColor(s.Palette.TextMuted))
				}
				for _, option := range options {
					SelectItem(parts, option.Value).Label(option.Label).Disabled(option.Disabled).Children(func() {
						ui.Text(option.Label).Style(s.SingleLine(true))
					})
				}
			})
		})
	}

	return trigger
}

var roundedInputFrame = s.Of(
	s.MinWidth(0), s.MinHeight(tokens.InputHeight), s.Padding(0, 12),
	s.Radius(tokens.RadiusControl), s.BorderWidth(tokens.BorderWidth), s.BorderColor(s.Palette.Border),
	s.Background(s.Palette.Surface),
)

// RoundedInput wraps an editor with the app's input frame and an optional clear button.
func RoundedInput(draft *ui.Signal[string], label, placeholder string, showClear bool, attrs ...s.Attr) (ui.Element, *ui.TextInputElement) {
	frame := ui.Row().Style(roundedInputFrame).Style(attrs...)
	var editor *ui.TextInputElement
	frame.Children(func() {
		editor = ui.TextInputBase(draft).Placeholder(placeholder)
		editor.Key("editor").Label(label).Style(tokens.FlexFillX).FocusRing(false)
		if showClear {
			ui.Show(func() bool { return draft.Get() != "" }, func() {
				Button("", ButtonOptions{Variant: ButtonGhost, Icon: icons.Must("x"), Label: "清除" + label}).
					Style(s.Width(24), s.Height(24), s.MinHeight(24), s.MinWidth(24), s.Padding(0)).
					OnClick(func() { draft.Set(""); editor.Focus() })
			})
		}
	})
	frame.Style(s.When(editor.Focused, s.BorderColor(s.Palette.Focus)))

	return frame, editor
}

type TextInputOptions struct {
	Placeholder string
	Label       string
	Disabled    bool
}

func TextInput(value *ui.Signal[string], opts TextInputOptions) *ui.TextInputElement {
	field := ui.TextInput(value)
	field.Placeholder(opts.Placeholder)
	field.Label(opts.Label).Disabled(opts.Disabled)
	return field
}

type TextAreaOptions struct {
	Placeholder string
	Label       string
	MinHeight   float32
	MaxHeight   float32
	Disabled    bool
}

func TextArea(value *ui.Signal[string], opts TextAreaOptions) ui.Element {
	field := ui.TextArea(value)
	field.Placeholder(opts.Placeholder)
	if opts.MinHeight > 0 {
		field.Style(s.MinHeight(opts.MinHeight))
	}
	if opts.MaxHeight > 0 {
		field.Style(s.MaxHeight(opts.MaxHeight))
	}

	return field.Element.Label(opts.Label).Disabled(opts.Disabled)
}
