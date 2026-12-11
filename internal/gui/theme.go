package gui

import (
	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kamiertop/videodown/internal/gui/tokens"
)

// applyTheme follows the configured appearance and desktop contrast.
func (s *Shell) applyTheme() {
	c := ui.Current()
	type appearance struct {
		theme     string
		contrast  bool
		textScale float32
	}
	ui.Watch(func() appearance {
		s.settingsSignal().Get()
		prefs := c.Preferences()

		return appearance{s.pages.Settings.Config.Theme, prefs.HighContrast, prefs.TextScale}
	}, func(pref, _ appearance) {
		configure := func(t *ui.Theme) *ui.Theme {
			tokens.ConfigureTheme(t, pref.textScale)
			if pref.contrast {
				t.Border = t.Border.Mix(t.Text, 0.45)
				t.TextMuted = t.TextMuted.Mix(t.Text, 0.4)
				t.Selection = t.Surface.Mix(t.Text, 0.18)
				t.Focus.A = 255
				t.Scrollbar = t.Scrollbar.Alpha(1.6)
			}

			return t
		}
		switch pref.theme {
		case "cupcake":
			c.SetTheme(configure(cupcakeTheme()))
		case "caramellatte":
			c.SetTheme(configure(caramellatteTheme()))
		case "system":
			c.SetThemes(configure(tokens.LightPalette()), configure(tokens.DarkPalette()))
		default:
			c.SetTheme(configure(tokens.Palette(pref.theme == "dark")))
		}
	})
}

// cupcakeTheme is the pastel cupcake appearance on the default light palette.
func cupcakeTheme() *ui.Theme {
	t := tokens.LightPalette()
	t.Background = mygostyle.Hex("#FAF7F5")
	t.Surface = mygostyle.Hex("#FFFFFF")
	t.SurfaceHover = mygostyle.Hex("#F3E6E9")
	t.SurfacePressed = mygostyle.Hex("#D9EFEF")
	t.Border = mygostyle.Hex("#E7DCD8")
	t.Accent = mygostyle.Hex("#65C3C8")
	t.AccentHover = mygostyle.Hex("#52A9AF")
	t.AccentPressed = mygostyle.Hex("#438C91")
	t.AccentText = mygostyle.Hex("#123538")
	t.Selection = mygostyle.Hex("#D9EFEF")
	t.Focus = t.Accent

	return t
}

// caramellatteTheme is the warm caramel appearance on the default light palette.
func caramellatteTheme() *ui.Theme {
	t := tokens.LightPalette()
	t.Background = mygostyle.Hex("#F6EDE2")
	t.Surface = mygostyle.Hex("#FFFAF5")
	t.Accent = mygostyle.Hex("#A45A32")
	t.AccentHover = mygostyle.Hex("#8E4C29")
	t.AccentPressed = mygostyle.Hex("#753E21")
	t.AccentText = mygostyle.Hex("#FFF8EE")
	t.Selection = mygostyle.Hex("#F3DDC4")
	t.Focus = t.Accent

	return t
}
