package settings

import (
	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kamiertop/videodown/internal/gui/components"
	"github.com/kamiertop/videodown/internal/gui/preferences"
	"github.com/kamiertop/videodown/internal/gui/tokens"
)

func (s *State) generalSettings(w Services) {
	settingCard("下载路径", "folder", func() {
		ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Gap(8)).Children(func() {
			components.PathInput("directory", ui.NewSignal(s.Config.Directory), "下载目录", "选择下载路径").
				Style(tokens.FlexFillX)

			components.Button("选择目录",
				components.ButtonOptions{Disabled: !w.SettingsAvailable || w.BrowsingSettings},
			).Key("browse").OnClick(func() {
				if w.BrowseDirectory != nil {
					w.BrowseDirectory()
				}
			})
		})
	})
	settingCard("界面主题", "palette", func() {
		ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Gap(16)).Children(func() {
			ui.Text("主题模式").Style(mygostyle.Grow(1))
			theme := ui.NewSignal(s.Config.Theme)
			components.Select(
				theme,
				[]components.SelectOption[string]{
					{Value: "dark", Label: "dark - 深色模式"},
					{Value: "light", Label: "light - 浅色模式"},
					{Value: "cupcake", Label: "cupcake - 纸杯蛋糕"},
					{Value: "caramellatte", Label: "caramellatte 焦糖"},
					{Value: "system", Label: "跟随系统"},
				},
				components.SelectOptions{Label: "界面主题"},
			).Key("theme").Style(mygostyle.Radius(tokens.RadiusMenu)).OnChange(func() {
				s.Config.Theme = theme.Get()
				s.ApplyTheme()
				saveSetting(w, preferences.Changes{Theme: new(s.Config.Theme)})
			})
			ui.Text(func() string { return "当前主题：" + theme.Get() }).Style(mygostyle.TextColor(mygostyle.Palette.TextMuted))
		})
	})
	toggleCard("自动更新", "refresh-cw", "启动时检查新版本", "在后台检查 GitHub 是否有可用更新", &s.Config.AutoUpdate, w, func(v bool) preferences.Changes { return preferences.Changes{AutoUpdate: new(v)} })
	settingCard("窗口关闭行为", "settings", func() {
		value := w.CloseToTray
		insetToggle("关闭时缩小到任务栏托盘", "关闭时隐藏窗口到系统托盘，下载不受影响", &value, w.SavingClose || !w.TrayAvailable || w.SaveClosePreference == nil, func() { w.SaveClosePreference(value) })
		if !w.CloseConfigured {
			components.Muted("当前未设置，首次关闭窗口时仍会询问。")
		}
		if w.CloseError != "" {
			components.Muted(w.CloseError)
		}
		if w.TrayError != "" {
			components.Muted(w.TrayError)
		}
	})
}
