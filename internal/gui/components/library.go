package components

import (
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/kamiertop/videodown/internal/gui/tokens"
)

// SearchHighlight marks the literal search string without changing text or
// scrolling to a match. Each results container needs its own highlight.
func SearchHighlight(query func() string) *ui.TextHighlight {
	return &ui.TextHighlight{Terms: func() []string {
		term := strings.TrimSpace(query())
		if term == "" {
			return nil
		}
		return []string{term}
	}}
}

// LibrarySplit keeps the folder list accessible even at the minimum window width.
func LibrarySplit(width *ui.Signal[float32], directory, videos func()) {
	ui.Split(width, directory, videos).
		Limits(ui.SplitLimits{FirstMin: 176, FirstMax: 400, SecondMin: 300}).
		Gap(tokens.SpaceSmall).Reset(tokens.LibraryListWidth).
		Style(tokens.FillWidth, tokens.FlexFillY)
}
