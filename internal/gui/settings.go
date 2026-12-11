package gui

import (
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/kamiertop/videodown/internal/ffmpeg"
	"github.com/kamiertop/videodown/internal/gui/pages/settings"
	"github.com/kamiertop/videodown/internal/gui/preferences"
)

func (s *Shell) settingsServices() settings.Services {
	return settings.Services{
		TrayAvailable: s.tray != nil, TrayError: s.trayError, CloseToTray: s.closing.CloseToTray, CloseConfigured: s.closing.Configured, SavingClose: s.closing.Saving, CloseError: s.closing.Error,
		SaveClosePreference: func(value bool) { s.saveClosePreference(value, nil) },
		SettingsAvailable:   s.settingsStore != nil, SettingsBusy: s.settingsBusy, BrowsingSettings: s.browsingSettings,
		SaveSetting: s.saveSettings, BrowseDirectory: s.browseDirectory, BrowseFFmpeg: s.browseFFmpeg, CheckFFmpeg: s.checkFFmpeg,
	}
}

func (s *Shell) saveSettings(values preferences.Changes) {
	if s.settingsBusy {
		s.pendingSettings = s.pendingSettings.Merge(values)
		return
	}
	if s.settingsStore == nil {
		s.notify("配置存储尚未初始化", true)
		return
	}
	values = (preferences.Changes{}).Merge(values)
	before := s.savedSettings
	s.setSettingsBusy(true)
	s.runSaveJob(func() error { return preferences.Save(s.settingsStore, values) }, func(err error) {
		s.setSettingsBusy(false)
		if err != nil {
			_ = s.pages.Settings.Config.Apply(values.Restore(before, s.pendingSettings))
			s.pages.Settings.SyncFFmpegPath()
			s.pages.Settings.ApplyTheme()
			s.notify("保存失败："+err.Error(), true)
		} else {
			_ = s.savedSettings.Apply(values)
			s.notify("保存成功", false)
		}
		s.flushPendingSettings()
	})
}

func (s *Shell) browseDirectory() { s.browseSetting(true) }

func (s *Shell) browseFFmpeg() { s.browseSetting(false) }

func (s *Shell) browseSetting(directory bool) {
	if s.win == nil || s.settingsStore == nil {
		return
	}
	if s.settingsBusy {
		s.pendingBrowse = &directory
		return
	}
	s.setSettingsBusy(true)
	s.browsingSettings = true
	win := s.win
	title := "选择下载目录"
	changes := func(value string) preferences.Changes {
		return preferences.Changes{Directory: new(value)}
	}
	if !directory {
		title = "选择 FFmpeg 可执行文件"
		changes = func(value string) preferences.Changes { return preferences.Changes{FFmpeg: new(value)} }
	}
	var chosen string
	s.runJob(func() error {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Parent: win, Title: title, Directory: directory, CreateDirectories: directory})
		if err != nil || len(paths) == 0 {
			return err
		}
		chosen = paths[0]
		if !directory {
			// Refuse to save a path that does not run; the status card shows why.
			if _, _, err = ffmpeg.Check(chosen); err != nil {
				return err
			}
		}

		return preferences.Save(s.settingsStore, changes(chosen))
	}, func(err error) {
		s.setSettingsBusy(false)
		s.browsingSettings = false
		defer s.flushPendingSettings()
		if err != nil {
			s.notify("保存失败："+err.Error(), true)
			return
		}
		if chosen == "" {
			return
		}
		values := changes(chosen)
		_ = s.pages.Settings.Config.Apply(values)
		_ = s.savedSettings.Apply(values)
		s.pages.Settings.SyncFFmpegPath()
		s.notify("保存成功", false)
	})
}

// checkFFmpeg is the settings' probe; the status card runs it off the main thread.
func (s *Shell) checkFFmpeg(custom string) (settings.FFmpegStatus, error) {
	path, version, err := ffmpeg.Check(custom)
	return settings.FFmpegStatus{Path: path, Version: version}, err
}

// pendingToast is a notification waiting for the next frame, which shows it.
type pendingToast struct {
	message string
	failed  bool
}

// Notifications live outside the form so saves never move its controls.
func (s *Shell) notify(message string, failed bool) {
	if message == "" {
		return
	}
	s.pendingToasts = append(s.pendingToasts, pendingToast{message: message, failed: failed})
	s.toastSignal().Update(func(n uint64) uint64 { return n + 1 })
}

func (s *Shell) toastSignal() *ui.Signal[uint64] {
	if s.toastRevision == nil {
		s.toastRevision = ui.NewSignal(uint64(0))
	}

	return s.toastRevision
}

// Toast lifetimes: adjust here; the expiry test derives its timing from
// these constants.
const (
	toastErrorTimeout   = 2 * time.Second
	toastSuccessTimeout = 2 * time.Second
)

// pushToasts queues notifications raised outside the frame; the window's
// engine draws its toasts itself, above every layer of the view.
func (s *Shell) pushToasts() {
	c := ui.Current()
	for _, m := range s.pendingToasts {
		toast := ui.Toast{Title: m.message}
		if m.failed {
			toast.Type = "error"
			toast.Timeout = toastErrorTimeout
		} else {
			toast.Type = "success"
			toast.Timeout = toastSuccessTimeout
		}
		c.AddToast(toast)
	}
	s.pendingToasts = nil
}

func (s *Shell) flushPendingSettings() {
	if !s.pendingSettings.Empty() {
		pending := s.pendingSettings
		s.pendingSettings = preferences.Changes{}
		s.saveSettings(pending)

		return
	}
	if s.pendingBrowse != nil {
		directory := *s.pendingBrowse
		s.pendingBrowse = nil
		s.browseSetting(directory)
	}
}

func (s *Shell) settingsSignal() *ui.Signal[uint64] {
	if s.settingsRevision == nil {
		s.settingsRevision = ui.NewSignal(uint64(0))
	}

	return s.settingsRevision
}

func (s *Shell) setSettingsBusy(value bool) {
	s.settingsBusy = value
	s.settingsSignal().Update(func(v uint64) uint64 { return v + 1 })
}
