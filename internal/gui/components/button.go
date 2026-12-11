package components

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kamiertop/videodown/internal/gui/tokens"
)

// ButtonVariant selects a button's emphasis. The zero value is primary.
type ButtonVariant int

const (
	ButtonPrimary ButtonVariant = iota
	ButtonSecondary
	ButtonOutline
	ButtonGhost
	ButtonDanger
)

// ButtonOptions configure a Button.
type ButtonOptions struct {
	Variant ButtonVariant
	// Icon goes before the label.
	Icon    *ui.SVG
	Loading bool
	// LoadingFn, when set, is followed in place of Loading, for a button in a
	// part of a view that is not rebuilt as the load state changes, as a
	// toolbar that keeps its text input: read the page's revision signal in
	// it. The button is disabled while it says the button loads.
	LoadingFn func() bool
	Disabled  bool
	// Label names an icon-only button for assistive technology; required without a label.
	Label string
}

// buttonSpinnerSize is the leading icon slot, which the spinner takes while loading.
const buttonSpinnerSize float32 = 16

// Button renders an app action with the shared control metrics.
func Button(label string, opts ButtonOptions) ui.Element {
	if label == "" && opts.Label == "" {
		panic("components: Button without a label needs Label to name it")
	}
	// LoadingFn is read in bindings alone, never as the button is made.
	b := buttonFace(opts.Variant, opts.Disabled || opts.Loading)
	if opts.LoadingFn != nil {
		b.Disabled(func() bool { return opts.Disabled || opts.LoadingFn() })
	}
	if opts.Label != "" {
		b.Label(opts.Label)
	}
	b.Style(s.Gap(func() float32 { return ui.Current().Theme().Space(2) }),
		s.MinHeight(tokens.InputHeight), s.MinWidth(tokens.MinHitSize),
		s.Radius(tokens.RadiusControl), s.FontSize(tokens.Font(tokens.FontButton)),
		s.FontWeight(tokens.WeightSemibold))
	b.Children(func() {
		// The spinner takes the icon's slot while loading, and gives it back.
		ui.Show(func() bool {
			if opts.LoadingFn != nil {
				return opts.LoadingFn()
			}

			return opts.Loading
		}, func() {
			ui.Spinner().Style(s.Width(buttonSpinnerSize), s.Height(buttonSpinnerSize))
		}, func() {
			if opts.Icon != nil {
				ui.Icon(opts.Icon).Style(s.Width(buttonSpinnerSize), s.Height(buttonSpinnerSize))
			}
		})
		if label != "" {
			ui.Text(label).Style(s.SingleLine(true))
		}
	})

	return b
}

// CompactDownloadButton styles an action in a download card or history row.
func CompactDownloadButton(label string, opts ButtonOptions) ui.Element {
	return Button(label, opts).Style(tokens.CompactDownloadControl)
}

func buttonFace(variant ButtonVariant, disabled bool) ui.Element {
	b := ui.ButtonBase().Style(s.Dynamic(func() s.Attr {
		t := ui.Current().Theme()
		return s.Padding(t.Space(1.5), t.Space(3.5))
	})).FocusRing(true).Disabled(disabled)
	bg, fg, border := s.Palette.Accent, s.Palette.AccentText, s.Color{}
	hover, pressed := s.Palette.AccentHover, s.Palette.AccentPressed
	switch variant {
	case ButtonPrimary:
		// Primary uses the default accent colors.
	case ButtonSecondary, ButtonOutline, ButtonGhost:
		bg, fg = s.Palette.Surface, s.Palette.Text
		hover, pressed = s.Palette.SurfaceHover, s.Palette.SurfacePressed
		if variant != ButtonSecondary {
			bg = s.Color{}
		}
		if variant == ButtonOutline {
			border = s.Palette.Border
		}
	case ButtonDanger:
		bg, fg = s.Palette.Danger, s.Hex("#FFF8EE")
	}
	b.Style(s.Background(bg), s.TextColor(fg), s.BorderWidth(1), s.BorderColor(border))
	if variant == ButtonDanger {
		return b.Style(s.Dynamic(func() s.Attr {
			color := ui.Current().Theme().Danger
			black := s.RGB(0, 0, 0)

			return s.Of(s.Hover(s.Background(color.Mix(black, 0.12))), s.Pressed(s.Background(color.Mix(black, 0.25))))
		}))
	}

	return b.Style(s.Hover(s.Background(hover)), s.Pressed(s.Background(pressed)))
}

// IconButtonOptions configure an IconButton.
type IconButtonOptions struct {
	// Tooltip shows on hover; empty uses the button's name.
	Tooltip  string
	Loading  bool
	Disabled bool
	Compact  bool
}

// IconButton is a square button showing only an icon; label names its action.
func IconButton(icon *ui.SVG, label string, opts IconButtonOptions) ui.Element {
	if icon == nil {
		panic("components: IconButton needs an icon")
	}
	if label == "" {
		panic("components: IconButton needs a label naming its action")
	}
	controlSize := func() float32 {
		t := ui.Current().Theme()
		if opts.Compact {
			return max(20, t.Rem(1.25))
		}

		return max(32, t.Rem(2))
	}
	glyphSize := func() float32 {
		t := ui.Current().Theme()
		if opts.Compact {
			return t.Rem(0.875)
		}

		return t.Rem(1.25)
	}
	b := ui.ButtonBase().Style(s.Width(func() s.Length { return s.Px(controlSize()) }), s.Height(func() s.Length { return s.Px(controlSize()) }),
		s.Radius(func() float32 { return ui.Current().Theme().Radius }),
		s.TextColor(s.Palette.TextMuted),
		s.Hover(s.Background(s.Palette.Text.Alpha(0.08))),
		s.Pressed(s.Background(s.Palette.Text.Alpha(0.14)))).
		Label(label).Disabled(opts.Disabled || opts.Loading)
	b.Children(func() {
		ui.Icon(icon).Style(s.Width(func() s.Length { return s.Px(glyphSize()) }), s.Height(func() s.Length { return s.Px(glyphSize()) }))
	})

	tooltip := opts.Tooltip
	if tooltip == "" {
		tooltip = label
	}

	return b.Tooltip(tooltip)
}
