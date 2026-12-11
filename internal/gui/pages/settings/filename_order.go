package settings

import (
	"math"
	"slices"
	"strings"

	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kamiertop/videodown/internal/gui/components"
	"github.com/kamiertop/videodown/internal/gui/tokens"
)

// Occurrences keep repeated fields independently draggable in edited templates.
type filenamePart struct {
	Token      string
	Occurrence int
}

func filenameParts(template string) []filenamePart {
	counts := map[string]int{}
	fields := filenameTokens.FindAllString(template, -1)
	parts := make([]filenamePart, 0, len(fields))
	for _, token := range fields {
		parts = append(parts, filenamePart{Token: token, Occurrence: counts[token]})
		counts[token]++
	}

	return parts
}

func (s *State) filenameOrder(template *ui.Signal[string], disabled bool) {
	items := make(map[filenamePart]ui.Element)
	region := ui.Column().Key("order").Label("文件名字段排序区").Style(
		mygostyle.Width(mygostyle.Fill), mygostyle.MinHeight(52), mygostyle.Padding(8),
		mygostyle.BorderWidth(tokens.BorderWidth), mygostyle.BorderColor(mygostyle.Palette.Border),
		mygostyle.Radius(tokens.RadiusMenu)).Disabled(disabled)
	region.Children(func() {
		ui.Row().Key("fields").Style(mygostyle.Wrap(true), mygostyle.Width(mygostyle.Fill),
			mygostyle.MinHeight(tokens.InputHeight), mygostyle.Gap(8)).Children(func() {
			ui.For(func() []filenamePart { return filenameParts(template.Get()) }, func(part filenamePart) filenamePart {
				return part
			}, func(part filenamePart) {
				chip := components.Button(part.Token, components.ButtonOptions{Variant: components.ButtonSecondary, Disabled: disabled}).
					Label("排序字段 "+part.Token).Style(
					mygostyle.Radius(tokens.RadiusMenu), mygostyle.Cursor(mygostyle.CursorGrab),
					mygostyle.BorderWidth(tokens.BorderWidth), mygostyle.BorderColor(mygostyle.Palette.Border),
				).
					Drag(part)
				items[part] = chip
				ui.OnCleanup(func() { delete(items, part) })
			})
		})
	})
	if disabled {
		return
	}
	bounds := func() []ui.Rect {
		parts := filenameParts(template.Get())
		result := make([]ui.Rect, 0, len(parts))
		for _, part := range parts {
			result = append(result, items[part].Bounds())
		}

		return result
	}
	var marker ui.Rect
	region.OnDragMove(func(_ filenamePart, at ui.Point) {
		_, marker = filenameInsertion(at, bounds())
		region.Repaint()
	}).OnDragOver(func(_ filenamePart, over bool) {
		if !over {
			marker = ui.Rect{}
			region.Repaint()
		}
	}).OnDrop(func(source filenamePart, at ui.Point) {
		insertion, _ := filenameInsertion(at, bounds())
		s.moveFilenamePart(source, insertion)
		template.Set(s.Config.Filename)
	}).DrawOver(func(p *ui.Painter, _ ui.Rect) {
		if marker.H > 0 {
			p.Fill(marker, mygostyle.Palette.Accent, 1)
		}
	})
}

// filenameInsertion finds the nearest before/after slot in a wrapping row.
// Distance to the vertical marker makes blank space after a row an end slot.
func filenameInsertion(pointer ui.Point, bounds []ui.Rect) (int, ui.Rect) {
	best := math.Inf(1)
	index := 0
	marker := ui.Rect{X: pointer.X, Y: pointer.Y, W: 2, H: 36}
	for i, r := range bounds {
		for side := range 2 {
			x := r.X - 4
			if side == 1 {
				x = r.X + r.W + 4
			}
			dy := max(r.Y-pointer.Y, float32(0), pointer.Y-r.Y-r.H)
			dx := pointer.X - x
			distance := float64(dx*dx + dy*dy)
			if distance < best {
				best, index = distance, i+side
				marker = ui.Rect{X: x - 1, Y: r.Y, W: 2, H: r.H}
			}
		}
	}

	return index, marker
}

func (s *State) moveFilenamePart(source filenamePart, insertion int) {
	parts := filenameParts(s.Config.Filename)
	from := slices.Index(parts, source)
	if from < 0 {
		return
	}
	insertion = max(0, min(insertion, len(parts)))
	if insertion > from {
		insertion--
	}
	if insertion == from {
		return
	}
	parts = slices.Delete(parts, from, from+1)
	parts = slices.Insert(parts, insertion, source)
	t := make([]string, len(parts))
	for i, part := range parts {
		t[i] = part.Token
	}
	s.Config.Filename = strings.Join(t, s.separator)
}
