package youtube

import (
	"strings"

	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kamiertop/videodown/internal/gui/components"
	"github.com/kamiertop/videodown/internal/gui/tokens"
	yt "github.com/kamiertop/videodown/youtube"
)

// Keep the closed control short while the popup preserves every format detail.
func (s *State) qualitySelect() {
	ui.Dynamic(func() {
		c := ui.Current()
		width := c.Size().Get().Width
		compactWidth := float32(260)
		if width < 1000 {
			compactWidth = 180
		}
		qualitySelect(&s.format, formatOptions(s.video, s.audioOnly), compactWidth, "YouTube 下载画质", "YouTube 画质选项", s.busy || len(s.formats()) == 0)
	})
}

func qualitySelect(value *int, formats []yt.Format, compactWidth float32, controlLabel, popupLabel string, disabled bool) ui.Element {
	selected := ui.NewSignal(*value)
	sel := components.PopupSelect(selected)
	sel.Trigger.OnChange(func() { *value = selected.Get() })
	label, detail := "选择画质", ""
	if len(formats) == 0 {
		label = "没有可用格式"
	}
	for _, format := range formats {
		if format.ID == *value {
			label = format.Summary
			if label == "" {
				parts := strings.Split(format.Label, " · ")
				label = strings.Join(parts[:min(2, len(parts))], " · ")
			}
			detail = format.Label
			break
		}
	}
	sel.Trigger.Label(controlLabel).Disabled(disabled).Tooltip(detail).Style(mygostyle.Width(compactWidth), mygostyle.MinWidth(0), mygostyle.MinHeight(tokens.DownloadControlHeight), mygostyle.Radius(tokens.RadiusControl))
	sel.Trigger.Children(func() { ui.Text(label).Style(mygostyle.SingleLine(true), mygostyle.Grow(1)) })
	if disabled {
		return sel.Trigger
	}
	components.SelectPopup(sel, func(panel ui.Element) {
		panel.Label(popupLabel).Style(mygostyle.Width(compactWidth), mygostyle.Radius(tokens.RadiusMenu))
		ui.ScrollView().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MaxHeight(320)).Children(func() {
			for _, format := range formats {
				row := components.SelectItem(sel, format.ID, selected)
				row.Label(format.Label).Style(tokens.FullWidth, mygostyle.Padding(8), mygostyle.Gap(8), mygostyle.Align(mygostyle.Center), mygostyle.Radius(tokens.RadiusControl))
				heading, details := qualityLines(format.Label)
				row.Children(func() {
					ui.Column().Style(tokens.FlexFillX, mygostyle.Gap(3)).Children(func() {
						ui.Text(heading).Style(tokens.MediaTitle)
						if details != "" {
							ui.Text(details).Style(mygostyle.Width(mygostyle.Fill), mygostyle.MaxLines(3), tokens.Metadata())
						}
					})
				})
			}
		})
	})

	return sel.Trigger
}

func qualityLines(label string) (string, string) {
	parts := strings.Split(label, " · ")
	split := min(3, len(parts))

	return strings.Join(parts[:split], " · "), strings.Join(parts[split:], " · ")
}
