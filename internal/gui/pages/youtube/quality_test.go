package youtube

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/kamiertop/videodown/internal/gui/tokens"
	yt "github.com/kamiertop/videodown/youtube"
)

func TestQualitySelectKeyboard(t *testing.T) {
	value := 1
	formats := []yt.Format{
		{ID: 1, Label: "720p · AVC", Summary: "720p"},
		{ID: 2, Label: "1080p · VP9", Summary: "1080p"},
	}
	tt := ui.NewTester(func() {
		tokens.UseTheme()
		ui.Column().Children(func() { qualitySelect(&value, formats, 240, "Quality", "Formats", false) })
	}, 400, 400)
	t.Cleanup(tt.Close)
	if err := tt.Click("Quality"); err != nil {
		t.Fatal(err)
	}
	r, ok := tt.Find(formats[1].Label)
	if !ok {
		t.Fatal("missing second format")
	}
	x, y := int(r.X+4), int(r.Y+r.H/2)
	idle := tt.Image().RGBAAt(x, y)
	tt.Key(0, ui.KeyDown)
	if !tt.Focused(formats[1].Label) || tt.Image().RGBAAt(x, y) == idle {
		t.Error("keyboard focus did not highlight the second format")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if value != 2 || !tt.HasText("1080p") || tt.HasText("720p") {
		t.Errorf("trigger did not follow selection, value=%d", value)
	}
}
