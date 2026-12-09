package gui

import (
	"fmt"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/kamiertop/videodown/internal/gui/closing"
	"github.com/kamiertop/videodown/internal/gui/components"
	"github.com/kamiertop/videodown/internal/gui/style"
)

func (s *Shell) activeCount() int {
	count := s.pages.Bilibili.PendingDownloadCount() + s.pages.Douyin.PendingDownloadCount() + s.pages.YouTube.PendingDownloadCount()
	if s.activeDownloads != nil {
		count = max(count, s.activeDownloads())
	}

	return count
}

func (s *Shell) beforeClose(event *mygo.CloseEvent) {
	if s.quitting {
		return
	}
	if s.settingsBusy {
		event.PreventDefault()
		return
	}
	active := s.activeCount()
	action := s.closing.OnClose(s.tray != nil, active)
	if action == closing.Exit {
		return
	}
	event.PreventDefault()
	if action == closing.Hide {
		s.win.Hide()
		return
	}
	if action != closing.Wait {
		s.promptClose(action, active)
	}
}

// requestQuit handles the tray menu. System and updater quits go straight to MyGo.
func (s *Shell) requestQuit() {
	if s.quitting || s.settingsBusy {
		return
	}
	active := s.activeCount()
	switch s.closing.OnQuitRequest(active) {
	case closing.Exit:
		mygo.App.Quit()
	case closing.ConfirmTasks:
		s.promptClose(closing.ConfirmTasks, active)
	default:
		return
	}
}

func (s *Shell) promptClose(action closing.Action, active int) {
	s.closing.Show(action, active)
	s.showWindow()
	if s.win != nil {
		s.win.Invalidate()
	}
}

func (s *Shell) saveClosePreference(value bool, after func()) {
	if s.closing.Saving {
		return
	}
	s.closing.Saving = true
	s.closing.Error = ""
	s.runSaveJob(func() error { return s.closing.WritePreference(value) }, func(err error) {
		s.closing.Saved(value, err)
		if err != nil {
			s.notify("保存失败："+s.closing.Error, true)
		} else if after == nil {
			s.notify("保存成功", false)
		}
		if err == nil && after != nil {
			after()
		}
	})
}

func (s *Shell) chooseClose(hide bool) {
	finish := func() {
		s.closing.Open = false
		if hide {
			if s.win != nil {
				s.win.Hide()
			}
		} else {
			mygo.App.Quit()
		}
	}
	if s.closing.Prompt == closing.Choose && s.closing.Remember {
		s.saveClosePreference(hide, finish)
	} else {
		finish()
	}
}

func (s *Shell) closeDialogs(c *ui.Context) {
	state := s.closing
	title, description := "关闭窗口", "你希望现在如何关闭窗口？"
	if state.Prompt == closing.ConfirmTasks {
		title = "还有任务未完成"
		description = fmt.Sprintf("仍有 %d 个任务正在下载，退出会中断这些任务。", state.Active)
	}
	components.Dialog(c, &state.Open,
		components.DialogOptions{Title: title, Description: description, KeepOnBackdrop: true, KeepOnEscape: state.Saving, HideClose: state.Saving},
		func() {
			if state.Prompt == closing.Choose {
				if state.Active > 0 {
					components.Muted(c, fmt.Sprintf("仍有 %d 个任务正在下载，退出会中断这些任务。", state.Active))
				}
				components.Checkbox(c.Key("remember-close"), &state.Remember, "记住选择，下次不再询问", components.CheckboxOptions{Disabled: state.Saving})
			}
			if s.trayError != "" {
				components.Muted(c, s.trayError)
			}
			if state.Error != "" {
				components.Muted(c, state.Error)
			}
			ui.Column(c).FillWidth().
				Radius(style.RadiusMenu).
				Gap(8).
				Children(func() {
					label := "最小化到托盘"
					if state.Prompt == closing.ConfirmTasks {
						label = "最小化到托盘，继续下载"
					}
					components.Button(c.Key("hide"), label, components.ButtonOptions{Variant: components.ButtonOutline, Disabled: s.tray == nil || state.Saving}).
						FillWidth().
						Radius(style.RadiusMenu).
						OnClick(func() { s.chooseClose(true) })
					label = "退出程序"
					if state.Prompt == closing.ConfirmTasks {
						label = "仍要退出"
					}
					components.Button(c.Key("exit"), label, components.ButtonOptions{Variant: components.ButtonGhost, Loading: state.Saving}).
						FillWidth().
						Radius(style.RadiusMenu).
						OnClick(func() { s.chooseClose(false) })
					components.Button(c.Key("cancel"), "取消", components.ButtonOptions{Variant: components.ButtonGhost, Disabled: state.Saving}).
						FillWidth().
						Radius(style.RadiusMenu).
						OnClick(func() { state.Open = false; state.Remember = false })
				})
		})
}
