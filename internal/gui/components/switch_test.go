package components

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/kamiertop/videodown/internal/gui/tokens"
)

func TestSettingsSwitchPointerAndKeyboard(t *testing.T) {
	on, disabled := ui.NewSignal(false), ui.NewSignal(false)
	test := ui.NewTester(func() {
		tokens.UseTheme()
		SettingsSwitch(on, "测试开关", SwitchOptions{}).Disabled(disabled)
	}, 200, 100)
	if err := test.Click("测试开关"); err != nil {
		t.Fatal(err)
	}
	test.Advance(150 * time.Millisecond)
	if !on.Get() {
		t.Fatal("pointer did not turn switch on")
	}
	test.Key(0, ui.KeySpace)
	test.Advance(150 * time.Millisecond)
	if on.Get() {
		t.Fatal("Space did not turn switch off")
	}
	disabled.Set(true)
	test.Frame()
	if err := test.Click("测试开关"); err != nil {
		t.Fatal(err)
	}
	test.Key(0, ui.KeySpace)
	test.Advance(150 * time.Millisecond)
	if on.Get() {
		t.Fatal("disabled switch accepted input")
	}
}
