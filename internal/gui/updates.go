package gui

import (
	"context"
	"fmt"
	"os"

	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"golang.org/x/mod/semver"

	"github.com/kamiertop/videodown/internal/gui/components"
	"github.com/kamiertop/videodown/internal/gui/tokens"
	"github.com/kamiertop/videodown/internal/updater"
)

func (s *Shell) startUpdateCheck() {
	if s.updateStarted || s.updateChecker == nil || s.runUpdateJob == nil {
		return
	}
	s.updateStarted = true
	if !s.pages.Settings.Config.AutoUpdate {
		return
	}
	checker, ctx := s.updateChecker, s.jobs.ctx
	var result updater.Result
	s.runUpdateJob(func() (err error) { result, err = checker.Check(ctx); return err }, func(err error) {
		if ctx.Err() != nil || err != nil || !s.pages.Settings.Config.AutoUpdate || !result.Available || !semver.IsValid(result.LatestVersion) {
			return
		}
		s.updateResult = result
		s.updateSignal().Set(true)
	})
}

// installUpdate downloads the new release, then hands over to the standalone
// updater, which replaces the binary and relaunches the app once we exit.
func (s *Shell) installUpdate() {
	defer s.refreshUpdate()
	if s.updateChecker == nil || s.updateInstalling || s.updateResult.DownloadURL == "" {
		return
	}
	if s.updateResult.DownloadURL == updater.UnSupportedOS {
		s.updateError = updater.UnSupportedOS
		return
	}
	s.updateInstalling = true
	s.updateDownloaded = false
	s.updateError = ""
	s.updateDone, s.updateTotal = 0, 0
	ctx, cancel := context.WithCancel(s.jobs.ctx)
	s.cancelUpdate = cancel
	checker, downloadURL := s.updateChecker, s.updateResult.DownloadURL
	var path string
	s.runUpdateJob(func() error {
		var err error
		path, err = checker.DownloadUpdate(ctx, downloadURL)

		return err
	}, func(err error) {
		defer cancel()
		defer s.refreshUpdate()
		s.cancelUpdate = nil
		if ctx.Err() != nil {
			// Cancelled or shutting down. A finished download skips its own
			// cleanup, so remove the package here; path is empty on error.
			_ = os.Remove(path)
			return
		}
		if err != nil {
			s.updateInstalling = false
			s.updateError = "下载更新失败：" + err.Error()

			return
		}
		s.updateDownloaded = true
		if err = checker.InstallUpdate(path); err != nil {
			// The package will not be used; do not leave it on disk.
			_ = os.Remove(path)
			s.updateInstalling = false
			s.updateDownloaded = false
			s.updateError = err.Error()

			return
		}
	})
}

// stopUpdateDownload cancels a running update download and restores the dialog.
func (s *Shell) stopUpdateDownload() {
	defer s.refreshUpdate()
	if s.cancelUpdate != nil {
		s.cancelUpdate()
		s.cancelUpdate = nil
	}
	s.updateInstalling = false
	s.updateDownloaded = false
	s.updateDone, s.updateTotal = 0, 0
}

func (s *Shell) updateSignal() *ui.Signal[bool] {
	if s.updateOpen == nil {
		s.updateOpen = ui.NewSignal(false)
		s.updateRevision = ui.NewSignal(uint64(0))
		s.updateNotes = ui.NewScrollState()
	}

	return s.updateOpen
}

func (s *Shell) refreshUpdate() {
	s.updateSignal()
	s.updateRevision.Update(func(v uint64) uint64 { return v + 1 })
}

func (s *Shell) updateDialog() {
	s.updateSignal()
	ui.Show(func() bool { return !s.closeSignal().Get() && !s.quitting }, func() {
		title := "发现新版本"
		if !semver.IsValid(s.updateResult.CurrentVersion) {
			title = "发现正式版本"
		}
		components.Dialog(s.updateSignal(), components.DialogOptions{Title: title}, func() {
			ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Gap(tokens.SpaceMedium)).Children(func() {
				ui.DynamicOn(s.updateRevision.Get, func(_ uint64) {
					ui.Text("最新版本：" + s.updateResult.LatestVersion).Style(mygostyle.TextColor(mygostyle.Palette.TextMuted))
					current := s.updateResult.CurrentVersion
					if current == "" {
						current = "dev"
					}
					components.Muted("当前版本：" + current)
					if s.updateResult.ReleaseNotes != "" {
						components.ScrollArea(s.updateNotes, components.ScrollAreaOptions{}, func() { ui.Text(s.updateResult.ReleaseNotes).Style(mygostyle.Width(mygostyle.Fill)) }).Key("release-notes").Style(mygostyle.MaxHeight(180))
					}
					if s.updateError != "" {
						components.Muted(s.updateError)
					}
					if s.updateInstalling {
						if s.updateDownloaded {
							components.Spinner(components.SpinnerOptions{Size: 14, Label: "正在安装更新，应用即将重启…", ShowLabel: true}).Key("update-installing")
							return
						}
						if s.updateTotal > 0 {
							fraction := float64(s.updateDone) / float64(s.updateTotal)
							components.Progress(max(0, min(1, fraction)), components.ProgressOptions{}).Key("update-progress")
							components.Muted(fmt.Sprintf("正在下载更新 %.1f / %.1f MB", mb(s.updateDone), mb(s.updateTotal)))
						} else {
							// The server sent no Content-Length; only downloaded bytes are known.
							components.Muted(fmt.Sprintf("正在下载更新 %.1f MB", mb(s.updateDone)))
						}
						ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Justify(mygostyle.End), mygostyle.Gap(tokens.SpaceSmall)).Children(func() {
							components.Button("取消", components.ButtonOptions{Variant: components.ButtonOutline}).OnClick(s.stopUpdateDownload)
						})

						return
					}
					ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Justify(mygostyle.End), mygostyle.Gap(tokens.SpaceSmall)).Children(func() {
						components.Button("稍后再说", components.ButtonOptions{Variant: components.ButtonOutline}).OnClick(func() { s.updateSignal().Set(false) })
						components.Button("立即更新", components.ButtonOptions{Variant: components.ButtonPrimary}).OnClick(s.installUpdate)
					})
				})
			})
		})
	})
}

func mb(n int64) float64 { return float64(n) / (1 << 20) }
