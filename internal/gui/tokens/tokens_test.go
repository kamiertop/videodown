package tokens

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestFontFollowsTextScale(t *testing.T) {
	tester := ui.NewTester(func() {
		UseTheme()
		Apply()
		ui.Column().Style(s.Align(s.Start)).Children(func() {
			ui.Text("VideoDown").Label("sample").Style(s.FontSize(Font(FontHeading)))
		})
	}, 480, 240)

	before, ok := tester.Find("sample")
	if !ok {
		t.Fatal("sample is missing")
	}
	tester.SetPreferences(ui.Preferences{TextScale: 1.5})
	after, ok := tester.Find("sample")
	if !ok || after.W <= before.W {
		t.Fatalf("sample did not grow after changing the system text scale: before=%+v after=%+v", before, after)
	}
	if reads := tester.Untracked(); len(reads) != 0 {
		t.Fatalf("untracked UI reads: %v", reads)
	}
}
