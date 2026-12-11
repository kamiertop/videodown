package settings

import (
	"context"

	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kamiertop/videodown/internal/gui/components"
	"github.com/kamiertop/videodown/internal/gui/tokens"
)

// ffmpegStatusCard shows whether FFmpeg works. The status follows the configured
// path: probed off the main thread as the card is made and whenever the path
// changes, with the answer staying until the next one lands, and "重新检测"
// asking again. A probe that fails shows its error until it is asked again.
func (s *State) ffmpegStatusCard(w Services) {
	settingCard("FFmpeg 状态", "video", func() {
		if w.CheckFFmpeg == nil {
			statusRow("尚未检测", "请安装或手动指定 FFmpeg 路径")
			detect(w, nil)

			return
		}
		path := s.FFmpegPath()
		probe := ui.NewAsync(path.Get, func(_ context.Context, custom string) (FFmpegStatus, error) {
			return w.CheckFFmpeg(custom)
		})
		ui.Errored(func(err error, _ func()) {
			statusRow("未检测到", "请安装或手动指定 FFmpeg 路径")
			components.Muted(err.Error())
		}, func() {
			ui.Loading(func() {
				if last, known := s.FFmpegLast(); known {
					// A card rebuilt by a save probes again; it shows what the
					// last one found meanwhile.
					readyCard(last)
					return
				}
				statusRow("检测中…", "正在查找 FFmpeg")
			}, func() {
				// Follow the answer: a refresh or a new path lands a new one.
				// The read stays inside the boundaries, which take a failure.
				ui.Dynamic(func() {
					answer := probe.Get()
					s.ffmpegLast, s.ffmpegKnown = answer, true
					readyCard(answer)
				})
			})
		})
		// One control for every state: it asks the probe again.
		detect(w, func() { ui.Refresh(probe) })
	})
}

// statusRow is the card's headline and its explanation.
func statusRow(title, description string) {
	ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Gap(12)).Children(func() {
		ui.Text(title).Style(mygostyle.FontWeight(mygostyle.Weight(tokens.WeightSemibold)), mygostyle.NoShrink(true))
		ui.Column().Style(tokens.FlexFillX).Children(func() { components.Muted(description) })
	})
}

// readyCard is the card for a working FFmpeg.
func readyCard(answer FFmpegStatus) {
	statusRow("已就绪", "FFmpeg 可正常使用")
	if answer.Path != "" {
		previewBox("当前路径", answer.Path)
		components.Muted(answer.Version)
	}
}

// detect is the card's "重新检测"; without a probe it does nothing.
func detect(w Services, ask func()) {
	button := components.Button("重新检测", components.ButtonOptions{Variant: components.ButtonOutline, Disabled: !w.SettingsAvailable || ask == nil}).Key("detect")
	if ask != nil {
		button.OnClick(ask)
	}
}

func (s *State) ffmpegSettings(w Services) {
	s.ffmpegStatusCard(w)
	settingCard("自定义路径", "folder", func() {
		components.Muted("自动检测不到时，可手动指定 FFmpeg 完整路径；也可将 ffmpeg 放到应用同目录或 bin/ 子目录。")
		ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Gap(8)).Children(func() {
			components.PathInput("ffmpeg", s.FFmpegPath(), "FFmpeg 路径", "例如 /usr/bin/ffmpeg 或 C:\\ffmpeg\\bin\\ffmpeg.exe").Style(tokens.FlexFillX)
			components.Button("浏览", components.ButtonOptions{Disabled: w.BrowsingSettings || !w.SettingsAvailable}).Key("browse").OnClick(func() {
				if w.BrowseFFmpeg != nil {
					w.BrowseFFmpeg()
				}
			})
		})
	})
	settingCard("安装指南", "info", func() {
		ui.Text("Windows").Style(mygostyle.FontWeight(mygostyle.Weight(tokens.WeightSemibold)))

		ui.RichText(func() {
			ui.Text("从 ")
			ui.Link("ffmpeg.org ↗", "https://ffmpeg.org/download.html").Style(mygostyle.Underline(true), mygostyle.TextColor(mygostyle.Palette.Accent)).Tooltip("打开 FFmpeg 官网下载页")
			ui.Text(" 下载，将 ffmpeg.exe 放到应用同目录或 bin/ 子目录，或添加到系统 PATH。")
		}).Style(mygostyle.Width(mygostyle.Fill), mygostyle.TextColor(mygostyle.Palette.TextMuted))
		ui.Text("macOS").Style(mygostyle.FontWeight(mygostyle.Weight(tokens.WeightSemibold)))

		components.CodeBlock("brew install ffmpeg", codeBockOption).Key("macos-install").Style(mygostyle.Width(mygostyle.Fill)).Label("macOS 安装命令")
		ui.Text("Linux").Style(mygostyle.FontWeight(mygostyle.Weight(tokens.WeightSemibold)))
		components.Muted("Debian / Ubuntu")
		components.CodeBlock("sudo apt install ffmpeg", codeBockOption).Key("apt-install").Style(mygostyle.Width(mygostyle.Fill)).Label("Debian / Ubuntu 安装命令")
		components.Muted("Fedora / Rocky / Centos")
		components.CodeBlock("sudo dnf install ffmpeg", codeBockOption).Key("dnf-install").Style(mygostyle.Width(mygostyle.Fill)).Label("Fedora 安装命令")
	})
}

var codeBockOption = components.CodeBlockOptions{
	Language:    "shell",
	LineNumbers: false,
	Wrap:        false,
	Collapsed:   false,
}
