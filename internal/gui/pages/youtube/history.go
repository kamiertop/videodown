package youtube

import (
	"fmt"
	"slices"
	"sort"
	"strings"
	"time"

	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kamiertop/videodown/internal/gui/components"
	"github.com/kamiertop/videodown/internal/gui/icons"
	"github.com/kamiertop/videodown/internal/gui/tokens"
	yt "github.com/kamiertop/videodown/youtube"
)

// Concurrent jobs can publish history snapshots out of completion order.
// Merge by saved path so an older callback cannot hide another finished file.
func (s *State) mergeHistory(items []yt.History) {
	defer s.refreshHistory()
	byPath := make(map[string]int, len(s.history))
	for i, item := range s.history {
		byPath[item.Path] = i
	}
	for _, item := range items {
		if i, ok := byPath[item.Path]; ok {
			s.history[i] = item
		} else {
			byPath[item.Path] = len(s.history)
			s.history = append(s.history, item)
		}
	}
	sort.SliceStable(s.history, func(i, j int) bool { return s.history[i].Downloaded > s.history[j].Downloaded })
}

func (s *State) refreshHistory() {
	s.historyRevision.Update(func(v uint64) uint64 { return v + 1 })
}

type historyRowKey struct {
	Path, ID   string
	Occurrence int
}

type historyRow struct {
	key  historyRowKey
	item yt.History
}

func (s *State) historyPage(scroll *ui.ScrollState) {
	ui.Column().Label("YouTube 下载历史页面").Style(tokens.FullFill, tokens.PageContent).Children(func() {
		search := s.historyQuery
		applied := ui.NewSignal(strings.TrimSpace(search.Peek()))
		var cancel func()
		var revision uint64
		ui.OnCleanup(func() {
			revision++
			if cancel != nil {
				cancel()
			}
		})
		ui.Watch(func() string { return strings.TrimSpace(search.Get()) }, func(query, _ string) {
			revision++
			if cancel != nil {
				cancel()
				cancel = nil
			}
			if query == applied.Peek() {
				return
			}
			if s.runtime.After == nil {
				applied.Set(query)
				return
			}
			current := revision
			cancel = s.runtime.After(300*time.Millisecond, func() {
				if revision == current {
					applied.Set(query)
					scroll.ScrollTo(0, 0)
				}
			})
		})
		rows := ui.NewMemoFunc(func() []historyRow {
			s.historyRevision.Get()
			items := s.filterHistory(applied.Get())
			rows := make([]historyRow, 0, len(items))
			occurrences := make(map[historyRowKey]int, len(items))
			for _, item := range items {
				key := historyRowKey{Path: item.Path, ID: item.ID}
				index := occurrences[key]
				occurrences[key]++
				key.Occurrence = index
				rows = append(rows, historyRow{key, item})
			}

			return rows
		}, slices.Equal)
		last := ui.NewMemo(func() historyRowKey {
			items := rows.Get()
			if len(items) == 0 {
				return historyRowKey{}
			}

			return items[len(items)-1].key
		})
		ui.Row().
			Label("YouTube 历史工具栏").
			Style(tokens.Toolbar, mygostyle.MinWidth(0), tokens.PanelSurface).
			Children(func() {
				ui.Text(func() string { return fmt.Sprintf("下载历史 · %d", len(rows.Get())) }).Style(mygostyle.FontWeight(mygostyle.Weight(tokens.WeightSemibold)), mygostyle.NoShrink(true))
				field := components.TextInput(search, components.TextInputOptions{Label: "搜索 YouTube 下载历史", Placeholder: "搜索标题、作者、视频 ID 或路径"}).Key("history-search")
				field.Style(tokens.FlexFillX)
				components.Button("清除搜索", components.ButtonOptions{Variant: components.ButtonGhost}).Key("clear-search").Style(mygostyle.Shrink(0)).Disabled(func() bool { return search.Get() == "" }).OnClick(func() { search.Set("") })
			})
		ui.Show(func() bool { return s.actionError.Get() != "" }, func() {
			ui.Text(s.actionError).Style(tokens.FillWidth, mygostyle.FontSize(tokens.Font(tokens.FontMeta)), mygostyle.TextColor(mygostyle.Palette.Danger))
		})
		components.ScrollArea(scroll, components.ScrollAreaOptions{}, func() {
			ui.Show(func() bool { return len(rows.Get()) != 0 }, func() {
				ui.Column().Style(tokens.FullWidth, tokens.PanelSurface, mygostyle.Overflow(mygostyle.Clip)).Children(func() {
					ui.For(rows.Get, func(row historyRow) historyRowKey { return row.key }, func(row historyRow) {
						s.historyCard(row.item, func() bool { return row.key != last.Get() })
					})
				})
			}, func() {
				ui.Text(func() string {
					if applied.Get() != "" {
						return "没有匹配的下载历史"
					}

					return "暂无下载记录"
				}).Style(tokens.FillWidth, mygostyle.FontSize(tokens.Body()), mygostyle.LineHeight(tokens.LineHeight), mygostyle.TextColor(mygostyle.Palette.TextMuted))
			})
		}).Key("history-scroll").HighlightText(components.SearchHighlight(applied.Get)).Style(tokens.FlexFill)
	})
}

func (s *State) historyCard(item yt.History, divider func() bool) {
	row := ui.Row().Key(item.Path).Label("下载记录："+item.Path).Style(
		tokens.FullWidth,
		mygostyle.MinHeight(76),
		mygostyle.Padding(tokens.SpaceMedium),
		mygostyle.Gap(tokens.SpaceMedium),
		mygostyle.Align(mygostyle.Center),
		mygostyle.When(divider, mygostyle.BorderWidth(0, 0, tokens.BorderWidth, 0), mygostyle.BorderColor(mygostyle.Palette.Border)),
	)
	row.Children(func() {
		ui.Column().Style(tokens.FlexFillX, mygostyle.Gap(tokens.SpaceSmall)).Children(func() {
			// 标题与操作同行，与哔哩哔哩、抖音的历史卡片一致。
			ui.Row().Style(tokens.FullWidth, mygostyle.Gap(tokens.SpaceSmall), mygostyle.Align(mygostyle.Center)).
				Children(func() {
					ui.Text(item.Title).
						Style(tokens.FlexFillX, mygostyle.MaxLines(1), mygostyle.FontWeight(mygostyle.Weight(tokens.WeightSemibold))).
						Tooltip(item.Title).TooltipFollowsPointer()
					var kindLabel string
					switch item.Kind {
					case "audio":
						kindLabel = "音频"
					case "cover":
						kindLabel = "封面"
					}
					if kindLabel != "" {
						ui.Text(kindLabel).Style(mygostyle.NoShrink(true), tokens.Metadata())
					}
					ui.Row().Key("actions").Style(mygostyle.NoShrink(true), mygostyle.Gap(tokens.SpaceSmall)).Children(func() {
						components.CompactDownloadButton("本地打开", components.ButtonOptions{
							Variant:  components.ButtonPrimary,
							Icon:     icons.Must("play"),
							Label:    "打开视频：" + item.Path,
							Disabled: s.runtime.OpenFile == nil || item.Path == "",
						}).Tooltip("使用默认播放器打开").OnClick(func() { s.openFile(item.Path, false) })
						components.CompactDownloadButton("打开目录", components.ButtonOptions{
							Variant:  components.ButtonOutline,
							Icon:     icons.Must("folder"),
							Label:    "打开目录：" + item.Path,
							Disabled: s.runtime.OpenLocation == nil || item.Path == "",
						}).OnClick(func() { s.openFile(item.Path, true) })
						components.CompactDownloadButton("删除记录", components.ButtonOptions{
							Variant: components.ButtonGhost,
							Label:   "删除记录：" + item.Path,
						}).Disabled(func() bool { return s.api == nil || s.historyBusy.Get() }).
							OnClick(func() { s.deleteHistory(item) })
					})
				})
			path := item.Path
			if path == "" {
				path = "未记录保存路径"
			}
			ui.Text(path).Style(tokens.FillWidth, tokens.MutedMeta()).Tooltip(path).TooltipFollowsPointer()
		})
	})
}

func (s *State) filterHistory(search string) []yt.History {
	query := strings.ToLower(strings.TrimSpace(search))
	if query == "" {
		return s.history
	}
	items := make([]yt.History, 0, len(s.history))
	for _, item := range s.history {
		if strings.Contains(strings.ToLower(item.Title), query) || strings.Contains(strings.ToLower(item.Author), query) || strings.Contains(strings.ToLower(item.ID), query) || strings.Contains(strings.ToLower(item.Path), query) {
			items = append(items, item)
		}
	}

	return items
}

// reportActionError 把打开、删除等操作失败以 toast 弹出（右下角）；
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
	if action == nil {
		return
	}
	if path == "" {
		s.reportActionError("打开失败：文件路径为空")
		return
	}
	s.actionError.Set("")
	if s.runtime.Run == nil {
		// 测试与离屏环境没有调度器，同步执行即可。
		if err := action(path); err != nil {
			s.reportActionError("打开失败：" + err.Error())
		}

		return
	}
	generation := s.generation
	s.runtime.Run(func() error { return action(path) }, func(err error) {
		if !s.stopped && generation == s.generation && err != nil {
			s.reportActionError("打开失败：" + err.Error())
		}
	})
}

// deleteHistory 删除一条下载记录；已保存到本地的文件不受影响。
func (s *State) deleteHistory(item yt.History) {
	if s.api == nil || s.runtime.Run == nil || s.historyBusy.Get() {
		return
	}
	s.historyBusy.Set(true)
	s.actionError.Set("")
	api := s.api
	s.runtime.Run(func() error { return api.DeleteHistoryRecord(item) }, func(err error) {
		if s.stopped {
			return
		}
		s.historyBusy.Set(false)
		if err != nil {
			s.reportActionError("删除记录失败：" + err.Error())
			return
		}
		s.history = slices.DeleteFunc(s.history, func(v yt.History) bool { return v.ID == item.ID && v.Path == item.Path })
		s.refreshHistory()
	})
}
