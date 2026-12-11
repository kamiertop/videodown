package settings

import (
	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kamiertop/videodown/internal/gui/components"
	"github.com/kamiertop/videodown/internal/gui/icons"
	"github.com/kamiertop/videodown/internal/gui/navigation"
	"github.com/kamiertop/videodown/internal/gui/preferences"
	"github.com/kamiertop/videodown/internal/gui/tokens"
)

// Layout uses a fixed category rail
// and an independently scrolling form, with a centered maximum content width.
func (s *State) Layout(p navigation.Page, path func() string, navigate func(string), content func()) {
	viewport := ui.Current().Size()
	compact := ui.NewMemo(func() bool { return viewport.Get().Width < tokens.CompactBreakpoint })
	activeSection := ui.NewMemo(func() string { return p.CurrentSection(path()) })
	ui.Row().Key("settings-layout").Style(
		mygostyle.Width(mygostyle.Fill), mygostyle.Height(mygostyle.Fill), mygostyle.MinHeight(0), mygostyle.Align(mygostyle.Stretch),
		mygostyle.When(compact, mygostyle.Direction(mygostyle.Vertical)),
	).Children(func() {
		nav := ui.Column().Label("设置分类").Style(
			mygostyle.NoShrink(true), mygostyle.Padding(12), mygostyle.Gap(4), mygostyle.BorderColor(mygostyle.Palette.Border),
			mygostyle.Width(tokens.SettingsNavWidth), mygostyle.BorderWidth(0, tokens.BorderWidth, 0, 0),
			mygostyle.When(compact, mygostyle.Width(mygostyle.Fill), mygostyle.Height(76), mygostyle.BorderWidth(0, 0, tokens.BorderWidth, 0)),
		)
		nav.Children(func() {
			ui.DynamicOn(compact.Get, func(horizontal bool) {
				build := func() {
					names := []string{"settings", "play", "download", "file-text", "video", "info"}
					for i, item := range p.Sections() {
						target := p.Path()
						if item.ID != "" {
							target += "/" + item.ID
						}
						icon, ok := icons.Get(names[i])
						if !ok {
							icon = icons.Must("settings")
						}
						button := components.MenuButton(item.Label, icon, func() bool { return activeSection.Get() == item.ID }).
							Key(item.ID).Style(mygostyle.Justify(mygostyle.Start), mygostyle.Height(44)).
							OnClick(func() { navigate(target) })
						if !horizontal {
							button.Style(mygostyle.Width(mygostyle.Fill))
						}
					}
				}
				if horizontal {
					ui.ScrollView().Style(mygostyle.Direction(mygostyle.Horizontal), mygostyle.Overflow(mygostyle.ScrollX), mygostyle.Width(mygostyle.Fill)).
						Children(func() { ui.Row().Style(mygostyle.Gap(4)).Children(build) })
				} else {
					build()
				}
			})
		})
		content()
	})
}

// Form owns only the scrolling content of a settings subroute.
func (s *State) Form(p navigation.Page, path string, window Services, scroll *ui.ScrollState) {
	components.ScrollArea(scroll, components.ScrollAreaOptions{}, func() {
		ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Padding(24), mygostyle.Align(mygostyle.Center)).Children(func() {
			maximum := float32(672)
			id := p.CurrentSection(path)
			if id == "filename" {
				maximum = 896
			} else if id == "about" {
				maximum = 512
			}
			ui.Column().Label("设置表单").Style(mygostyle.Width(mygostyle.Fill), mygostyle.MaxWidth(maximum), mygostyle.Gap(24)).Children(func() {
				s.settingsPage(id, window)
			})
		})
	}).Style(tokens.FlexFill)
}

func (s *State) settingsPage(id string, w Services) {
	switch id {
	case "":
		s.generalSettings(w)
	case "download":
		s.downloadSettings(w)
	case "bilibili":
		s.bilibiliSettings(w)
	case "filename":
		s.filenameSettings(w)
	case "ffmpeg":
		s.ffmpegSettings(w)
	case "about":
		s.aboutSettings()
	}
}

func settingCard(title, icon string, body func()) {
	ui.Column().
		Style(tokens.PanelSurface, mygostyle.Width(mygostyle.Fill), mygostyle.Padding(24), mygostyle.Gap(16),
			mygostyle.BorderColor(mygostyle.Palette.Border.Alpha(.6))).
		Children(func() {
			if title != "" {
				ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Gap(10)).
					Children(func() {
						svg, ok := icons.Get(icon)
						if !ok {
							svg = icons.Must("settings")
						}
						ui.Icon(svg).Style(mygostyle.Width(20), mygostyle.Height(20), mygostyle.TextColor(mygostyle.Palette.Accent))
						ui.Text(title).Style(mygostyle.FontSize(tokens.Font(tokens.FontHeading)), mygostyle.FontWeight(mygostyle.Weight(tokens.WeightSemibold)))
					})
			}
			body()
		})
}

func saveSetting(w Services, changes preferences.Changes) {
	if w.SaveSetting != nil {
		w.SaveSetting(changes)
	}
}

func toggleCard(title, icon, label, description string, value *bool, w Services, changes func(bool) preferences.Changes) {
	settingCard(title, icon, func() {
		insetToggle(label, description, value, false, func() { saveSetting(w, changes(*value)) })
	})
}

func insetToggle(label, description string, value *bool, disabled bool, changed func()) {
	ui.Row().Style(
		mygostyle.Width(mygostyle.Fill),
		mygostyle.Padding(16),
		mygostyle.Gap(24),
		mygostyle.Radius(tokens.RadiusMenu),
		mygostyle.Background(mygostyle.Palette.Background),
		mygostyle.BorderWidth(tokens.BorderWidth),
		mygostyle.BorderColor(mygostyle.Palette.Border.Alpha(.6)),
	).Children(func() {
		ui.Column().Style(tokens.FlexFillX, mygostyle.Gap(6)).Children(func() {
			ui.Text(label).Style(mygostyle.Width(mygostyle.Fill), mygostyle.FontWeight(mygostyle.Weight(tokens.WeightSemibold)))
			components.Muted(description)
		})
		state := ui.NewSignal(*value)
		components.SettingsSwitch(state, label+"开关", components.SwitchOptions{Disabled: disabled, Description: description}).OnChange(func() {
			*value = state.Get()
			changed()
		})
	})
}
