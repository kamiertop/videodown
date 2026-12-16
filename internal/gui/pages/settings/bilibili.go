package settings

import (
	"fmt"

	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kamiertop/videodown/internal/gui/components"
	"github.com/kamiertop/videodown/internal/gui/preferences"
)

func (s *State) bilibiliSettings(w Services) {
	settingCard("同时解析数", "play", func() {
		value := ui.NewSignal(s.Config.ParseConcurrency)
		ui.Text(func() string {
			return fmt.Sprintf("勾选与批量共用的解析并发数 [ %d ]。越小越不容易触发风控，越大解析越快。", int(value.Get()))
		}).Style(mygostyle.TextColor(mygostyle.Palette.TextMuted))
		components.Slider(value, components.SliderOptions{Label: "同时解析数", Min: 1, Max: 5, Step: 1}).
			Key("parse-count").OnChange(func() {
			s.Config.ParseConcurrency = value.Get()
			saveSetting(w, preferences.Changes{ParseConcurrency: new(int(value.Get()))})
		})
	})
	settingCard("请求间隔随机休眠", "moon", func() {
		value := ui.NewSignal(s.Config.ParseSleep)
		ui.Text(func() string {
			return fmt.Sprintf("排队超过并发数的解析请求，随机等待 [0-%d] 秒再发起，降低风控概率", int(value.Get()))
		}).Style(mygostyle.TextColor(mygostyle.Palette.TextMuted))
		save := func(v float64) {
			value.Set(v)
			s.Config.ParseSleep = v
			saveSetting(w, preferences.Changes{ParseSleep: new(int(v))})
		}
		components.Slider(
			value,
			components.SliderOptions{Label: "解析请求间隔", Min: 0, Max: 120, Step: 1},
		).Key("parse-sleep").OnChange(func() { save(value.Get()) })
		presets(value, []int{0, 1, 2, 3, 5, 10, 15, 20, 30, 60}, "ParseSleep", save)
	})
}
