// Package components 进度指示：支持标签、百分比与不定进度。
package components

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kamiertop/videodown/internal/gui/tokens"
)

// ProgressOptions configure a Progress.
type ProgressOptions struct {
	// Indeterminate shows work of unknown length; the value is ignored.
	Indeterminate bool
	// Label names the indicator and shows beside it.
	Label string
	// LabelFunc, when set, is followed in place of Label, as a phase that changes.
	LabelFunc func() string
	ShowValue bool
}

// Progress shows work done, value 0 to 1; indeterminate ones hold still
// under reduced motion.
func Progress(value float64, opts ProgressOptions) ui.Element {
	return ProgressOf(func() float64 {
		if opts.Indeterminate {
			return -1
		}

		return value
	}, opts)
}

// ProgressOf is Progress with a value that is followed: value runs tracked,
// as a function reading a signal, and returns the fraction done, 0 to 1, or a
// negative number while the work is of unknown length. Only the bar and its
// text run again as it changes; what surrounds them is not rebuilt, so a
// download's reports cost one binding each however many cards show.
func ProgressOf(value func() float64, opts ProgressOptions) ui.Element {
	label := opts.LabelFunc
	if label == nil {
		label = func() string { return opts.Label }
	}
	if opts.Label == "" && opts.LabelFunc == nil && !opts.ShowValue {
		return ui.ProgressBar(value)
	}
	row := ui.Row().Style(tokens.FillWidth, s.Gap(8))
	row.Children(func() {
		ui.ProgressBar(value).Style(tokens.FlexFillX)
		ui.Text(func() string {
			text := label()
			if fraction := value(); opts.ShowValue && fraction >= 0 {
				if text != "" {
					text += " "
				}
				text += fmt.Sprintf("%.0f%%", fraction*100)
			}

			return text
		}).Style(s.SingleLine(true), s.NoShrink(true), s.FontSize(12), s.TextColor(s.Palette.TextMuted))
	})

	return row
}
