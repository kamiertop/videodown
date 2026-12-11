// Package settings owns settings form state and views. Window operations
// and persistent storage are provided through callbacks by the shell.
package settings

import (
	"github.com/egoist/mygo/ui"

	"github.com/kamiertop/videodown/internal/gui/preferences"
)

// 窗口外观模式；与桌面设置对应。
const (
	ModeSystem = iota
	ModeLight
	ModeDark
)

type State struct {
	Mode      int
	Config    preferences.Data
	separator string
	// ffmpegPath is the configured FFmpeg path as the views follow it: the
	// status card probes it again whenever it changes.
	ffmpegPath *ui.Signal[string]
	// ffmpegLast is the last answer a probe gave, which a rebuilt status card
	// shows while it probes again rather than flash a placeholder.
	ffmpegLast  FFmpegStatus
	ffmpegKnown bool
}

func NewState() *State { return &State{Config: preferences.Defaults(), separator: " - "} }

// FFmpegStatus is what a probe found: the executable and its version.
type FFmpegStatus struct {
	Path, Version string
}

// FFmpegPath is the configured path's signal, made on first use.
func (s *State) FFmpegPath() *ui.Signal[string] {
	if s.ffmpegPath == nil {
		s.ffmpegPath = ui.NewSignal(s.Config.FFmpeg)
	}

	return s.ffmpegPath
}

// SyncFFmpegPath moves the path's signal to what the config holds, after the
// config changed through a save, a browse or a rollback.
func (s *State) SyncFFmpegPath() {
	if current := s.FFmpegPath().Peek(); current != s.Config.FFmpeg {
		s.FFmpegPath().Set(s.Config.FFmpeg)
	}
}

// FFmpegLast is the last probe's answer, if any.
func (s *State) FFmpegLast() (FFmpegStatus, bool) { return s.ffmpegLast, s.ffmpegKnown }

// Services supplies live capabilities without coupling pages to native windows.
type Services struct {
	TrayAvailable       bool
	TrayError           string
	CloseToTray         bool
	CloseConfigured     bool
	SavingClose         bool
	CloseError          string
	SaveClosePreference func(bool)
	SettingsAvailable   bool
	SettingsBusy        bool
	BrowsingSettings    bool
	SaveSetting         func(preferences.Changes)
	BrowseDirectory     func()
	BrowseFFmpeg        func()
	// CheckFFmpeg probes an FFmpeg path off the main thread, as ffmpeg.Check
	// does; nil leaves the status card without a probe.
	CheckFFmpeg func(custom string) (FFmpegStatus, error)
}

func (s *State) ApplyTheme() {
	s.Mode = ModeLight
	if s.Config.Theme == "dark" {
		s.Mode = ModeDark
	} else if s.Config.Theme == "system" {
		s.Mode = ModeSystem
	}
}
