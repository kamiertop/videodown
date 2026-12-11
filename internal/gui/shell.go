// Package gui implements VideoDown's native MyGo interface.
package gui

import (
	"context"
	"time"

	"github.com/egoist/mygo"
	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	biliapi "github.com/kamiertop/videodown/bilibili/api"
	bilidownload "github.com/kamiertop/videodown/bilibili/download"
	dyapi "github.com/kamiertop/videodown/douyin/api"
	dydownload "github.com/kamiertop/videodown/douyin/download"
	"github.com/kamiertop/videodown/internal/gui/assets"
	"github.com/kamiertop/videodown/internal/gui/closing"
	"github.com/kamiertop/videodown/internal/gui/pages"
	"github.com/kamiertop/videodown/internal/gui/preferences"
	"github.com/kamiertop/videodown/internal/gui/tokens"
	"github.com/kamiertop/videodown/internal/updater"
	"github.com/kamiertop/videodown/youtube"
)

// appName names the app across its window and title bar.
const appName = assets.AppName

// windowRadius is the frame's corner radius in DIPs, as GNOME's own
// windows; the frame squares off when the window maximizes.
const windowRadius = tokens.RadiusWindow

// Shell is the state the window shows.
type Shell struct {
	updateRevision          *ui.Signal[uint64]
	jobs                    backgroundJobs
	router                  *ui.Router
	win                     *mygo.Window
	scrolls                 map[string]*ui.ScrollState
	tray                    *mygo.Tray
	trayError               string
	quitting                bool
	pages                   *pages.State
	closing                 *closing.Controller
	activeDownloads         func() int
	runJob                  func(func() error, func(error))
	settingsStore           preferences.Store
	pendingSettings         preferences.Changes
	savedSettings           preferences.Data
	settingsRevision        *ui.Signal[uint64]
	settingsBusy            bool
	toastRevision           *ui.Signal[uint64]
	pendingToasts           []pendingToast
	browsingSettings        bool
	pendingBrowse           *bool
	updateChecker           *updater.Updater
	updateStarted           bool
	updateOpen              *ui.Signal[bool]
	closeOpen               *ui.Signal[bool]
	updateResult            updater.Result
	updateNotes             *ui.ScrollState
	runUpdateJob            func(func() error, func(error))
	updateInstalling        bool
	updateDownloaded        bool
	updateDone, updateTotal int64
	updateProgressAt        time.Time
	updateError             string
	cancelUpdate            context.CancelFunc
}

// Options supplies shared persistent preferences and the download queue probe.
// A nil probe reports zero active tasks.
type Options struct {
	YouTube          *youtube.Service
	Bilibili         *biliapi.BiliBili
	BilibiliDownload *bilidownload.Service
	Douyin           *dyapi.Douyin
	DouyinDownload   *dydownload.Service
	Preferences      closing.Preferences
	Settings         preferences.Store
	ActiveDownloads  func() int
	UpdateChecker    *updater.Updater
}

func NewShell() *Shell {
	return NewShellWithOptions(Options{})
}

func NewShellWithOptions(opts Options) *Shell {
	ctx, cancel := context.WithCancel(context.Background())
	s := &Shell{
		router:          ui.NewRouter("/"),
		scrolls:         make(map[string]*ui.ScrollState),
		pages:           pages.NewState(),
		closing:         closing.New(opts.Preferences),
		activeDownloads: opts.ActiveDownloads,
		jobs:            backgroundJobs{ctx: ctx, cancel: cancel, images: make(chan struct{}, 20)},
	}
	data := preferences.Load(opts.Settings)
	s.pages.Settings.Config = data
	s.savedSettings = data
	s.settingsStore = opts.Settings
	s.pages.Settings.ApplyTheme()
	s.runJob = func(work func() error, done func(error)) {
		win := s.win
		go func() {
			err := work()
			win.Update(func() {
				if !win.IsDestroyed() {
					done(err)
				}
			})
		}()
	}
	s.pages.YouTube.Configure(opts.YouTube, s.pageRuntime())
	s.updateChecker = opts.UpdateChecker
	if opts.UpdateChecker != nil {
		opts.UpdateChecker.OnProgress = func(done, total int64) {
			win := s.win
			if win == nil || win.IsDestroyed() || s.jobs.ctx.Err() != nil {
				return
			}
			// Downloads report every 32 KiB; marshal to the UI thread at most
			// every 100 ms, always letting the final chunk through.
			now := time.Now()
			if done < total && now.Sub(s.updateProgressAt) < 100*time.Millisecond {
				return
			}
			s.updateProgressAt = now
			win.Update(func() { s.updateDone, s.updateTotal = done, total; s.refreshUpdate() })
		}
		// The updater helper has taken over; leave without the closing prompts.
		opts.UpdateChecker.Quit = func() { mygo.App.Quit() }
	}
	s.runUpdateJob = s.pageRuntime().Background
	s.pages.Bilibili.Configure(opts.Bilibili, s.pageRuntime())
	s.pages.Bilibili.ConfigureDownloads(opts.BilibiliDownload)
	if opts.BilibiliDownload != nil {
		opts.BilibiliDownload.SetProgressListener(func(progress bilidownload.Progress) {
			win := s.win
			if win == nil || win.IsDestroyed() || s.jobs.ctx.Err() != nil {
				return
			}
			win.Update(func() { s.pages.Bilibili.UpdateDownloadProgress(progress) })
		})
	}
	s.pages.Douyin.Configure(opts.Douyin, opts.DouyinDownload, s.pageRuntime())
	if opts.DouyinDownload != nil {
		opts.DouyinDownload.SetProgressListener(func(p dydownload.Progress) {
			win := s.win
			if win == nil || win.IsDestroyed() || s.jobs.ctx.Err() != nil {
				return
			}
			win.Update(func() { s.pages.Douyin.UpdateDownloadProgress(p) })
		})
	}

	return s
}

// OpenWindow creates the application's window.
func (s *Shell) OpenWindow() {
	if s.win != nil && !s.win.IsDestroyed() {
		s.showWindow()
		return
	}
	s.win = mygo.NewWindow(mygo.WindowOptions{
		Title:             appName,
		Width:             1200,
		Height:            880,
		MinWidth:          760,
		MinHeight:         600,
		TitleBarStyle:     mygo.TitleBarHidden,
		HideWindowButtons: true,
		Transparent:       true,
		Content:           ui.View(s.view),
	})
	s.activatePlatform()
	s.startUpdateCheck()
	s.win.OnClosed(s.stopJobs)
	// The taskbar and the window list show the app's icon.
	_ = s.win.SetIcon(assets.AppIconPNG)
	s.setupTray()
	s.win.OnClose(s.beforeClose)
	mygo.App.OnBeforeQuit(func(*mygo.QuitEvent) { s.quitting = true })
	mygo.App.OnWillQuit(func(*mygo.QuitEvent) {
		s.stopJobs()
		if s.tray != nil {
			s.tray.Destroy()
			s.tray = nil
		}
	})
	mygo.App.OnActivate(func(bool) { s.showWindow() })
}

// view builds the interface from the state, on the main thread, whenever the
// window needs a frame.
func (s *Shell) view() {
	c := ui.Current()
	ui.Watch(s.toastSignal().Get, func(_, _ uint64) {
		s.pushToasts()
	})
	s.applyTheme()
	tokens.Apply()
	s.registerShortcut()
	// The transparent window shows the desktop around the rounded frame,
	// which squares off when the window maximizes.
	radius := windowRadius
	if s.win != nil && s.win.IsMaximized() {
		radius = 0
	}

	c.Root().Style(mygostyle.Background(mygostyle.Palette.Background), mygostyle.Radius(radius), mygostyle.Overflow(mygostyle.Clip), mygostyle.BorderWidth(tokens.BorderWidth), mygostyle.BorderColor(mygostyle.Palette.Border.Alpha(0.5)))
	ui.Column().
		Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(mygostyle.Fill)).
		Children(func() {
			s.titleBar()
			s.content()
		})
	s.updateDialog()
	s.closeDialogs()
	// The engine draws the window's toasts itself, above everything else.
}

// scroll returns the content scroll state of one page, keeping its offset.
func (s *Shell) scroll(id string) *ui.ScrollState {
	if _, ok := s.scrolls[id]; !ok {
		s.scrolls[id] = ui.NewScrollState()
	}

	return s.scrolls[id]
}

// registerShortcut registers global keyboard shortcuts for the window.
func (s *Shell) registerShortcut() {
	ui.Shortcut(ui.Cmd, ui.KeyP, func() { s.router.Push("/settings") })
}
