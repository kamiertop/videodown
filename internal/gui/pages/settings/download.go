package settings

import (
	"fmt"

	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kamiertop/videodown/internal/gui/components"
	"github.com/kamiertop/videodown/internal/gui/preferences"
	"github.com/kamiertop/videodown/internal/gui/tokens"
)

func (s *State) downloadSettings(w Services) {
	settingCard("并发数量", "zap", func() {
		value := ui.NewSignal(s.Config.Concurrency)
		ui.Text(func() string { return fmt.Sprintf("同时下载视频的数量 [ %d ]", int(value.Get())) }).
			Style(mygostyle.TextColor(mygostyle.Palette.TextMuted))
		components.Slider(value, components.SliderOptions{Label: "并发下载数量", Min: 1, Max: 10, Step: 1}).
			Key("concurrency").OnChange(func() {
			s.Config.Concurrency = value.Get()
			saveSetting(w, preferences.Changes{Concurrency: new(int(value.Get()))})
		})
	})
	settingCard("下载后休眠", "moon", func() {
		value := ui.NewSignal(s.Config.Sleep)
		sliderValue := ui.NewSignal(min(s.Config.Sleep, 600))
		ui.Watch(value.Get, func(v, _ float64) { sliderValue.Set(min(v, 600)) })
		save := func(v float64) {
			value.Set(v)
			s.Config.Sleep = v
			saveSetting(w, preferences.Changes{Sleep: new(int64(v))})
		}
		ui.Text(func() string {
			return fmt.Sprintf("每个视频下载完成后随机休眠 [0-%d] 秒", int(value.Get()))
		}).
			Style(mygostyle.TextColor(mygostyle.Palette.TextMuted))
		ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Gap(12)).Children(func() {
			components.Slider(sliderValue, components.SliderOptions{Label: "下载后休眠滑块", Min: 0, Max: 600, Step: 5}).
				Key("sleep").Style(tokens.FlexFillX).OnChange(func() { save(sliderValue.Get()) })
			components.NumberInput(value, components.NumberInputOptions{Label: "下载后休眠秒数", Min: 0, Max: 3600, Step: 1}).
				Key("seconds").Style(mygostyle.Width(132), mygostyle.NoShrink(true)).OnChange(func() { save(value.Get()) })
			ui.Text("秒").Style(mygostyle.NoShrink(true))
		})
		presets(value, []int{0, 10, 30, 60, 120, 300}, "Sleep", save)
	})
	toggleCard("增量下载（跳过已下载）", "download", "一键下载全部时自动跳过已下载内容", "B 站、抖音和 YouTube 会检查历史记录和当前保存路径，跳过本地已有的内容。关闭后恢复全量下载。", &s.Config.SkipDownloaded, w, func(v bool) preferences.Changes { return preferences.Changes{SkipDownloaded: new(v)} })
}

func presets(value *ui.Signal[float64], values []int, key string, save func(float64)) {
	columns := len(values)
	if columns > 6 {
		columns = 5
	}
	ui.Box().Key(key+"-presets").Style(mygostyle.Columns(mygostyle.Repeat(columns, mygostyle.Fr(1))), mygostyle.Width(mygostyle.Fill),
		mygostyle.AlignSelf(mygostyle.Stretch), mygostyle.Radius(tokens.RadiusMenu), mygostyle.BorderWidth(tokens.BorderWidth),
		mygostyle.BorderColor(mygostyle.Palette.Border), mygostyle.Background(mygostyle.Palette.Surface), mygostyle.Padding(4), mygostyle.Gap(4)).
		Role(ui.RoleGroup).Label("休眠快捷选项").FocusGroup(ui.Horizontal).Children(func() {
		for _, n := range values {
			label := fmt.Sprintf("%d 秒", n)
			if n == 0 {
				label = "不休眠"
			}
			preset := float64(n)
			on := ui.NewSignal(value.Peek() == preset)
			ui.Watch(value.Get, func(v, _ float64) { on.Set(v == preset) })
			components.Toggle(on, label, components.ToggleOptions{Label: label}).Key(n).
				Style(tokens.FullWidth, mygostyle.Radius(tokens.RadiusChoice), mygostyle.BorderWidth(0)).
				OnClick(func() {
					if value.Get() != preset {
						save(preset)
					}
					on.Set(true)
				})
		}
	})
}
