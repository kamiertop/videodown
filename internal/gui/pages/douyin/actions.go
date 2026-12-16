package douyin

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	dyDownload "github.com/kamiertop/videodown/douyin/download"
	"github.com/kamiertop/videodown/douyin/model"
	"github.com/kamiertop/videodown/internal/gui/components"
)

// progressView shows a download's reports as they come: report reads the item's
// progress signal, so only the bar, its text and the sleep countdown change.
func progressView(report func() dyDownload.Progress) {
	ui.Show(
		func() bool { return report().Phase == "sleep" },
		func() {
			components.Spinner(components.SpinnerOptions{Size: 14, LabelFunc: func() string {
				return fmt.Sprintf("休眠中 · %d 秒", max(0, report().SleepRemaining))
			}, ShowLabel: true})
		},
		func() {
			components.ProgressOf(func() float64 {
				p := report()
				if p.Phase == "merge" || p.Percent < 0 {
					return -1
				}

				return max(0, min(100, p.Percent)) / 100
			}, components.ProgressOptions{LabelFunc: func() string {
				if label := map[string]string{"video": "下载视频", "audio": "下载音频", "image": "保存图片", "merge": "合并文件", "done": "已完成", "error": "下载失败"}[report().Phase]; label != "" {
					return label
				}

				return "下载中"
			}, ShowValue: true})
		})
}

func (s *State) saveCover(item *queuedVideo) {
	if s.backend == nil || s.runtime.Background == nil || item.CoverBusy {
		return
	}
	task, err := taskFor(item.Data, item.Track, "")
	if err != nil && task.Cover == "" {
		s.reportActionError(err.Error())
		return
	}
	covers := []model.Cover{item.Data.Video.Cover, item.Data.Video.OriginCover}
	if task.Cover != "" {
		covers = append(covers, model.Cover{UrlList: []string{task.Cover}})
	}
	backend, epoch := s.backend, s.epoch
	s.actionError.Set("")
	s.notice = ""
	item.CoverBusy = true
	s.runtime.Background(func() error { _, err := backend.DownloadCover(covers, task); return err }, func(err error) {
		if !s.stopped && s.epoch == epoch {
			item.CoverBusy = false
			if err != nil {
				s.reportActionError(err.Error())
			} else {
				s.notice = "封面已保存"
			}
		}
	})
}

func (s *State) scheduleHistorySearch() {
	if s.backend == nil || s.historyBusy {
		return
	}
	s.historySearchPending = true
	s.history.seq++
	s.history.Loading = false
	s.historyMore.seq++
	s.historyMore.Loading = false

	epoch, seq := s.epoch, s.history.seq
	run := func() {
		if !s.stopped && s.epoch == epoch && s.history.seq == seq {
			s.loadHistory(false)
		}
	}
	if s.runtime.After == nil {
		run()
		return
	}
	s.runtime.After(300*time.Millisecond, run)
}

func (s *State) loadHistory(more bool) {
	if s.backend == nil || s.historyBusy {
		return
	}
	backend := s.backend
	query := strings.TrimSpace(s.historySearch.Peek())
	if more {
		if s.historySearchPending || s.history.Loading || s.historyMore.Loading || s.history.Error != "" ||
			query != s.historyQuery || !s.history.Data.HasMore {
			return
		}
		offset := len(s.history.Data.Items)
		load(s, &s.historyMore,
			func() (dyDownload.HistoryPage, error) { return backend.DownloadHistoryPage(offset, 50, query) }, func(page dyDownload.HistoryPage) {
				seen := map[string]bool{}
				for _, v := range s.history.Data.Items {
					seen[v.AwemeID] = true
				}
				for _, v := range page.Items {
					if !seen[v.AwemeID] {
						s.history.Data.Items = append(s.history.Data.Items, v)
						seen[v.AwemeID] = true
					}
				}
				s.history.Data.Total, s.history.Data.HasMore = page.Total, page.HasMore && len(s.history.Data.Items) > offset
			})

		return
	}
	if query != s.historyQuery {
		s.history.Data = dyDownload.HistoryPage{}
		s.history.Loaded = false
	}
	s.historyQuery = query
	s.historySearchPending = false
	s.historyMore.seq++
	s.historyMore.Loading, s.historyMore.Error = false, ""
	s.scroll("history").ScrollTo(0, 0)
	load(s, &s.history, func() (dyDownload.HistoryPage, error) { return backend.DownloadHistoryPage(0, 50, query) }, nil)
}

func (s *State) changeHistory(work func() error) {
	if s.runtime.Run == nil || s.historyBusy {
		return
	}
	s.historyBusy = true
	s.actionError.Set("")
	s.history.seq++
	s.historyMore.seq++
	s.history.Loading = false
	s.historyMore.Loading = false
	epoch := s.epoch
	s.runtime.Run(
		work,
		func(err error) {
			if s.stopped || s.epoch != epoch {
				return
			}
			s.historyBusy = false
			if err != nil {
				s.reportActionError(err.Error())
				if s.historySearchPending || strings.TrimSpace(s.historySearch.Peek()) != s.historyQuery {
					s.loadHistory(false)
				}

				return
			}
			if s.clearOpen != nil {
				s.clearOpen.Set(false)
			}
			s.loadHistory(false)
		},
	)
}

// reportActionError 把打开文件等操作失败以 toast 弹出（右下角）；
// 没有 toast 通道的环境（测试、离屏渲染）退回页面内红字提示。
func (s *State) reportActionError(message string) {
	if s.runtime.Notify != nil {
		s.runtime.Notify(message, true)
		return
	}
	s.actionError.Set(message)
}

// openFile 打开下载文件或其所在目录；文件被移动或删除时弹出提示，
// 不再静默失败。
func (s *State) openFile(path string, directory bool) {
	action := s.runtime.OpenFile
	if directory {
		action = s.runtime.OpenLocation
	}
	if action == nil || s.runtime.Run == nil {
		return
	}
	if path == "" {
		s.reportActionError("打开失败：文件路径为空")
		return
	}
	epoch := s.epoch
	s.actionError.Set("")
	s.runtime.Run(func() error { return action(path) }, func(err error) {
		if !s.stopped && s.epoch == epoch && err != nil {
			s.reportActionError("打开失败：" + err.Error())
		}
	})
}
