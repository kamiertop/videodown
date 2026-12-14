package bilibili

import (
	"fmt"
	"strings"
	"time"

	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	biliapi "github.com/kamiertop/videodown/bilibili/api"
	"github.com/kamiertop/videodown/bilibili/model"
	"github.com/kamiertop/videodown/internal/gui/components"
	"github.com/kamiertop/videodown/internal/gui/icons"
	"github.com/kamiertop/videodown/internal/gui/tokens"
)

const historyPageSize = 50

func historyItemKey(item model.DownloadHistoryItem) string {
	return fmt.Sprintf("%d:%s", item.Cid, item.DownloadKind)
}

// historyState 是下载历史板块：首页与增量页两个资源、搜索词、变更互斥与
// 清空确认框。actionError 是无 toast 通道时的页面内回退提示。
type historyState struct {
	page, more    resource[biliapi.HistoryPage]
	query         string
	searchPending bool
	mutating      bool
	clearOpen     *ui.Signal[bool]
	actionError   *ui.Signal[string]
}

func (s *State) loadDownloadHistory(more bool) {
	if s.api == nil || s.history.mutating {
		return
	}
	api := s.api
	query := strings.TrimSpace(s.search("history").Peek())
	if more {
		if !s.canLoadMoreHistory() {
			return
		}
		offset := len(s.history.page.Data.Items)
		load(s, &s.history.more, func() (biliapi.HistoryPage, error) {
			return api.DownloadHistoryPage(offset, historyPageSize, query)
		}, func(page biliapi.HistoryPage) {
			s.history.page.Data.Items = appendUnique(s.history.page.Data.Items, page.Items, historyItemKey)
			s.history.page.Data.Total, s.history.page.Data.HasMore = page.Total, page.HasMore && len(page.Items) > 0
		})

		return
	}
	if query != s.history.query {
		s.history.page.Data = biliapi.HistoryPage{}
	}
	s.history.query = query
	s.history.searchPending = false
	s.history.more.seq++
	s.history.more.Loading, s.history.more.Error = false, ""
	s.resetAutoPage("download-history", "download-history-items")
	load(s, &s.history.page, func() (biliapi.HistoryPage, error) {
		return api.DownloadHistoryPage(0, historyPageSize, query)
	}, nil)
}

func (s *State) canLoadMoreHistory() bool {
	return !s.history.mutating && !s.history.searchPending && !s.history.page.Loading &&
		!s.history.more.Loading && s.history.page.Error == "" && s.history.page.Data.HasMore &&
		strings.TrimSpace(s.search("history").Peek()) == s.history.query
}

// Reject old pages immediately; wait for a pause in typing before querying SQLite.
func (s *State) scheduleHistorySearch() {
	query := strings.TrimSpace(s.search("history").Peek())
	if s.history.query == query && !s.history.searchPending || s.history.mutating || s.api == nil {
		return
	}
	s.history.searchPending = true
	s.history.page.seq++
	s.history.page.Loading = false
	s.history.more.seq++
	s.history.more.Loading = false
	if s.runtime.After == nil {
		s.loadDownloadHistory(false)
		return
	}
	epoch, seq := s.epoch, s.history.page.seq
	s.runtime.After(300*time.Millisecond, func() {
		if s.stopped || s.epoch != epoch || s.history.page.seq != seq {
			return
		}
		s.loadDownloadHistory(false)
	})
}

func (s *State) changeHistory(work func() error) {
	if s.history.mutating || s.runtime.Run == nil {
		return
	}
	s.history.mutating = true
	s.history.actionError.Set("")
	s.history.page.seq++
	s.history.page.Loading = false
	s.history.more.seq++
	s.history.more.Loading = false
	epoch := s.epoch
	s.runtime.Run(work, func(err error) {
		if s.stopped || s.epoch != epoch {
			return
		}
		s.history.mutating = false
		if err != nil {
			s.history.actionError.Set(err.Error())
			if s.history.searchPending || strings.TrimSpace(s.search("history").Peek()) != s.history.query {
				s.loadDownloadHistory(false)
			}

			return
		}
		s.history.clearOpen.Set(false)
		s.loadDownloadHistory(false)
	})
}

// reportActionError 把打开文件等操作失败以 toast 弹出（右下角）；
// 没有 toast 通道的环境（测试、离屏渲染）退回页面内红字提示。
func (s *State) reportActionError(message string) {
	if s.runtime.Notify != nil {
		s.runtime.Notify(message, true)
		return
	}
	s.history.actionError.Set(message)
}

// openHistoryFile 打开下载文件或其所在目录；文件被移动或删除时弹出提示，
// 不再静默失败。
func (s *State) openHistoryFile(path string, directory bool) {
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
	s.history.actionError.Set("")
	s.runtime.Run(func() error { return action(path) }, func(err error) {
		if s.stopped || s.epoch != epoch {
			return
		}
		if err != nil {
			s.reportActionError("打开失败：" + err.Error())
		}
	})
}

func (s *State) watchHistorySearch() {
	search := s.search("history")
	ui.Watch(func() string { return strings.TrimSpace(search.Get()) }, func(_, _ string) { s.scheduleHistorySearch() })
}

func (s *State) downloadHistory() {
	if s.history.clearOpen == nil {
		s.history.clearOpen = ui.NewSignal(false)
	}

	panel("历史工具栏", func() {
		ui.Row().Style(tokens.LibraryHeader).Children(func() {
			ui.Textf("下载历史 · %d", s.history.page.Data.Total).Style(mygostyle.FontWeight(mygostyle.Weight(tokens.WeightSemibold)), mygostyle.NoShrink(true))
			textInput(s.search("history"), "搜索下载历史", "搜索标题、UP 主或 BV 号", func() { s.loadDownloadHistory(false) }, true).Style(tokens.FlexFillX)
			button("刷新", components.ButtonOptions{Variant: components.ButtonOutline, Icon: icons.Must("refresh-cw"), Loading: s.history.page.Loading, Disabled: s.history.mutating || s.api == nil}).OnClick(func() { s.loadDownloadHistory(false) })
			button("清空", components.ButtonOptions{Variant: components.ButtonGhost, Icon: icons.Must("trash-2"), Disabled: s.history.mutating || s.history.page.Data.Total == 0 || s.api == nil}).OnClick(func() { s.history.clearOpen.Set(true) })
		})
	})
	ui.DynamicOn(s.history.actionError.Get, func(message string) { s.errorRow(message, nil) })
	if s.history.page.Loading || s.history.searchPending {
		ui.Text("正在加载下载历史").Style(tokens.Metadata())
	}
	if s.history.page.Error != "" {
		s.errorRow(s.history.page.Error, func() { s.loadDownloadHistory(false) })
	}
	components.ScrollArea(s.scroll("download-history-items"), components.ScrollAreaOptions{}, func() {
		ui.Column().Style(tokens.FillWidth, mygostyle.Padding(0, tokens.ScrollbarGutter, tokens.SpaceMedium, 0), mygostyle.Gap(tokens.SpaceSmall)).Children(func() {
			if len(s.history.page.Data.Items) == 0 && !s.history.page.Loading && !s.history.searchPending && s.history.page.Error == "" {
				message := "暂无下载历史"
				if s.history.query != "" {
					message = "没有匹配的下载历史"
				}
				empty(message, "history")
			}
			for _, item := range s.history.page.Data.Items {
				s.downloadHistoryCard(item)
			}
			if s.history.more.Loading {
				caption("正在加载更多")
			}
			s.errorRow(s.history.more.Error, func() { s.loadDownloadHistory(true) })
			if s.canLoadMoreHistory() && s.history.more.Error == "" && s.autoPageFallback("download-history", "download-history-items") {
				button("加载更多", components.ButtonOptions{Variant: components.ButtonOutline}).OnClick(func() { s.continueAutoPage("download-history", func() { s.loadDownloadHistory(true) }) })
			}
		})
	}).Key("history-scroll").HighlightText(components.SearchHighlight(s.search("history").Get)).Label("下载历史列表").Style(tokens.FlexFill)
	s.maybeAutoPage("download-history", "download-history-items", func() bool {
		return s.section == "history" && s.canLoadMoreHistory() && s.history.more.Error == ""
	}, func() { s.loadDownloadHistory(true) })
	components.Dialog(s.history.clearOpen, components.DialogOptions{Title: "清空下载历史", Description: "清空所有下载记录？本地文件会保留。", KeepOnEscape: s.history.mutating, KeepOnBackdrop: true, HideClose: s.history.mutating}, func() {
		ui.DynamicOn(s.history.actionError.Get, func(message string) { s.errorRow(message, nil) })
		ui.Row().Style(tokens.FillWidth, mygostyle.Gap(tokens.SpaceSmall), mygostyle.Justify(mygostyle.End)).Children(func() {
			button("取消", components.ButtonOptions{Variant: components.ButtonOutline, Disabled: s.history.mutating}).OnClick(func() { s.history.clearOpen.Set(false) })
			button("确认清空", components.ButtonOptions{Variant: components.ButtonDanger, Loading: s.history.mutating}).OnClick(func() {
				if s.api != nil {
					s.changeHistory(s.api.ClearDownloadHistory)
				}
			})
		})
	})
}

func (s *State) downloadHistoryCard(item model.DownloadHistoryItem) {
	panel("下载记录："+item.Title, func() {
		ui.Row().Style(tokens.DownloadCard).Children(func() {
			ui.Box().Key("cover").Style(mygostyle.Width(tokens.DownloadCoverWidth), mygostyle.Height(tokens.DownloadCoverHeight), mygostyle.Overflow(mygostyle.Clip), mygostyle.Radius(tokens.RadiusMedia)).Children(func() {
				s.imageWithRadius(item.Cover, tokens.DownloadCoverWidth, tokens.DownloadCoverHeight, false, tokens.RadiusMedia)
				badge := duration(item.Duration)
				if item.DownloadKind == "audio" {
					badge = "音频"
				} else if item.DownloadKind == "cover" || item.Cid < 0 {
					badge = "封面"
				}
				ui.Text(badge).Style(mygostyle.Position(mygostyle.Absolute), mygostyle.InsetEnd(4), mygostyle.Bottom(4), mygostyle.Padding(1, 4), mygostyle.Radius(tokens.RadiusChrome), mygostyle.FontSize(tokens.Font(tokens.FontMeta)), mygostyle.Background(mygostyle.RGB(0, 0, 0).Alpha(tokens.MediaDurationOpacity)), mygostyle.TextColor(mygostyle.RGB(255, 255, 255)))
			})
			ui.Column().Key("details").Style(tokens.FlexFillX, mygostyle.Gap(tokens.DownloadCardGap)).Children(func() {
				ui.Row().Key("heading").Style(tokens.FillWidth, mygostyle.Gap(tokens.SpaceSmall), mygostyle.Align(mygostyle.Start)).Children(func() {
					ui.Text(item.Title).TooltipTruncated().TooltipFollowsPointer().Style(tokens.FlexFillX, mygostyle.MaxLines(2), mygostyle.FontWeight(mygostyle.Weight(tokens.WeightSemibold)))

					ui.Row().Key("actions").Style(mygostyle.Gap(tokens.SpaceSmall)).Children(func() {
						components.CompactDownloadButton("本地打开", components.ButtonOptions{Variant: components.ButtonPrimary, Icon: icons.Must("play"), Disabled: item.Path == "" || s.runtime.OpenFile == nil}).OnClick(func() { s.openHistoryFile(item.Path, false) })
						components.CompactDownloadButton("打开目录", components.ButtonOptions{Variant: components.ButtonOutline, Icon: icons.Must("folder"), Disabled: item.Path == "" || s.runtime.OpenLocation == nil}).OnClick(func() { s.openHistoryFile(item.Path, true) })
						components.CompactDownloadButton("删除记录", components.ButtonOptions{Variant: components.ButtonGhost, Disabled: s.history.mutating || s.api == nil}).OnClick(func() {
							api := s.api
							s.changeHistory(func() error { return api.DeleteDownloadHistory(item.Cid, item.DownloadKind) })
						})
					})
				})
				var meta []string
				if item.UpperName != "" {
					meta = append(meta, item.UpperName)
				}
				meta = append(meta, "下载于 "+historyDownloadedAt(item.Downloaded))
				ui.Text(strings.Join(meta, " · ")).Style(tokens.FillWidth, tokens.MutedMeta())
				ui.Text(item.Path).Style(tokens.FillWidth, tokens.MutedMeta()).TooltipTruncated().TooltipFollowsPointer()
			})
		})
	})
}

func historyDownloadedAt(raw string) string {
	parsed, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		if raw == "" {
			return "未知时间"
		}

		return raw
	}

	return parsed.Local().Format(time.DateTime)
}
