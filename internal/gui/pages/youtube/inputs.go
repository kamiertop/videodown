package youtube

import (
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/kamiertop/videodown/internal/gui/components"
)

// Use the same six-unit control radius as the other native platform pages.
func roundedInput(value *string, label, placeholder string, disabled bool) (ui.Element, *ui.TextInputElement, *ui.Signal[string]) {
	draft := ui.NewSignal(*value)
	frame, editor := components.RoundedInput(draft, label, placeholder, false)
	ui.Watch(draft.Get, func(next, _ string) { *value = next })
	frame.Disabled(disabled).OnClick(func() {
		if !disabled {
			editor.Focus()
		}
	})

	return frame, editor, draft
}

// The clear button sits beside the parse action and returns focus to the editor.
func clearLinkButton(editor *ui.TextInputElement, draft *ui.Signal[string], disabled func() bool) {
	components.Button("清空", components.ButtonOptions{Variant: components.ButtonOutline}).
		Disabled(func() bool { return disabled() || strings.TrimSpace(draft.Get()) == "" }).
		OnClick(func() {
			draft.Set("")
			editor.Focus()
		})
}
