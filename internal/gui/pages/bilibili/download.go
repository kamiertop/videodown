package bilibili

import (
	"fmt"
	"slices"
	"strings"

	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kamiertop/videodown/bilibili/download"
	"github.com/kamiertop/videodown/bilibili/model"
	"github.com/kamiertop/videodown/internal/gui/components"
	"github.com/kamiertop/videodown/internal/gui/icons"
	"github.com/kamiertop/videodown/internal/gui/tokens"
)

func (s *State) download() {
	draft := s.link
	panel("视频下载输入栏", func() {
		ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Padding(tokens.SpaceMedium), mygostyle.Gap(tokens.SpaceSmall)).Children(func() {
			textInput(draft, "BiliBili视频链接", "输入视频链接，支持 BV 号、AV 号、视频 URL", s.parseDownloadInput, false).Style(mygostyle.Grow(1))
			button("解析", components.ButtonOptions{Variant: components.ButtonPrimary, LoadingFn: s.linkParsing, Disabled: s.api == nil}).Disabled(func() bool {
				s.resourceRevision.Get()
				return strings.TrimSpace(draft.Get()) == "" || s.manual.parse.Loading || s.api == nil
			}).OnClick(s.parseDownloadInput)
			button("清空", components.ButtonOptions{Variant: components.ButtonOutline}).Disabled(func() bool { return strings.TrimSpace(draft.Get()) == "" }).OnClick(func() {
				draft.Set("")
				s.manual.input = ""
				s.manual.parse.seq++
				s.manual.parse.Loading = false
				s.manual.parse.Loaded = false
				s.manual.parse.Error = ""
				s.setParsedGroup(nil)
			})
		})
	})
	ui.DynamicOn(func() [2]uint64 {
		return [2]uint64{s.downloadRevision.Get(), s.resourceRevision.Get()}
	}, func(_ [2]uint64) {
		s.errorRow(s.manual.parse.Error, nil)
		if s.stage.notice != "" {
			ui.Text(s.stage.notice).Style(tokens.MutedMeta())
		}
		_, ready := s.downloadRows()
		if len(s.stage.keys) > 0 {
			panel("下载操作栏", func() {
				ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Padding(tokens.SpaceSmall, tokens.SpaceMedium), mygostyle.Gap(tokens.SpaceSmall)).Children(func() {
					ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Gap(tokens.SpaceSmall)).Children(func() {
						ui.Textf("待下载 · %d", len(s.stage.keys)).Style(mygostyle.FontWeight(mygostyle.Weight(tokens.WeightSemibold)))
						ui.Textf("已就绪 %d · 已排队 %d", ready, len(s.queue.requested)).Style(mygostyle.Grow(1), tokens.Metadata())
						if s.queue.downloading {
							button("停止后续任务", components.ButtonOptions{Variant: components.ButtonOutline, Disabled: s.queue.stop}).OnClick(s.stopQueuedDownloads)
						} else {
							button("开始下载", components.ButtonOptions{Variant: components.ButtonPrimary, Icon: icons.Must("download"), Disabled: len(s.stage.keys) == 0 || ready != len(s.stage.keys) || s.downloadBackend == nil || s.runtime.Background == nil || len(s.queue.requested) == len(s.stage.keys)}).OnClick(s.startQueuedDownloads)
						}
						button("清空列表", components.ButtonOptions{Variant: components.ButtonGhost, Disabled: len(s.stage.keys) == 0 || s.queue.downloading || len(s.queue.extraBusy) != 0}).OnClick(func() { s.clearStaged() })
					})
					if s.queue.total > 0 {
						caption(fmt.Sprintf("已完成 %d/%d · 失败 %d", s.queue.done, s.queue.total, s.queue.failed))
					}
					s.errorRow(s.queue.error, nil)
				})
			})
		}
	})
	rows := func() []downloadRow {
		s.downloadRevision.Get()
		rows, _ := s.downloadRows()
		s.downloadKeys = s.downloadKeys[:0]
		for _, row := range rows {
			s.downloadKeys = append(s.downloadKeys, row.key)
		}

		return rows
	}
	ui.Show(func() bool { return len(rows()) == 0 }, func() { empty("下载列表为空", "download") })
	list := ui.List(rows, func(item downloadRow) any { return item.key }, func(item downloadRow, _ ui.ListRow) {
		switch key := item.key.(type) {
		case *parsedVideoGroup:
			s.parsedGroupPanel(key)
		case uint64:
			s.batchDownloadCard(item.batch)
		case string:
			s.stagedMediaCard(key, item.title, item.cover, item.author, item.length)
		}
	}).Label("下载任务区域").
		Style(tokens.FlexFill, mygostyle.Gap(tokens.SpaceMedium), mygostyle.Padding(0, tokens.ScrollbarGutter, tokens.SpaceMedium, 0))
	s.downloadList = list.RowLabel(func(item downloadRow) string { return item.title })
	ui.Watch(func() *parsedVideoGroup { s.downloadRevision.Get(); return s.manual.group }, func(group, _ *parsedVideoGroup) {
		if group != nil {
			s.downloadList.ScrollTo(0, mygostyle.Start)
		}
	})
}

type downloadRow struct {
	// Parsed groups, batches and staged videos have distinct key types.
	key                          any
	title, cover, author, length string
	batch                        *batchSession
}

func (s *State) downloadRows() ([]downloadRow, int) {
	rows := make([]downloadRow, 0, 1+len(s.batches.sessions)+len(s.stage.keys))
	if group := s.manual.group; group != nil {
		rows = append(rows, downloadRow{key: group, title: group.Title})
	}
	for _, batch := range s.batches.sessions {
		rows = append(rows, downloadRow{key: batch.ID, title: batch.Source.Title, batch: batch})
	}
	ready := 0
	add := func(key, title, cover, author, length string) {
		rows = append(rows, downloadRow{key: key, title: title, cover: cover, author: author, length: length})
		if entry := s.queue.resolves[key]; entry.resolved() && queueVideoURL(entry.data.Data.PlayURL, entry.videoID) != "" {
			ready++
		}
	}
	for _, v := range s.stage.uploads {
		add(v.Bvid, v.Title, v.Pic, v.Author, v.Length)
	}
	for _, v := range s.stage.favorites {
		add(favoriteBvid(v.Bvid, v.BvID), v.Title, v.Cover, v.Upper.Name, duration(v.Duration))
	}
	for _, v := range s.stage.collections {
		add(v.Bvid, v.Title, v.Cover, v.Upper.Name, duration(v.Duration))
	}
	for _, v := range s.stage.seasons {
		add(v.Bvid, v.Title, v.Pic, "", duration(v.Duration))
	}
	for _, v := range s.stage.series {
		add(v.Bvid, v.Title, v.Pic, "", duration(v.Duration))
	}
	for _, v := range s.stage.dynamics {
		add(v.Bvid, v.Title, v.Cover, v.AuthorName, v.DurationText)
	}
	for _, v := range s.stage.playHistory {
		add(v.History.Bvid, playHistoryTitle(v), v.Cover, v.AuthorName, playHistoryDuration(v))
	}
	for _, v := range s.stage.manual {
		add(v.Key, v.Title, v.Cover, v.Author, duration(v.Duration))
	}

	return rows, ready
}

func (s *State) stagedMediaCard(bvid, title, cover, author, length string) {
	// Rebuilt as the queue's state changes (resolved streams, requests, removal);
	// download reports only move the card's progress signal.
	viewport := ui.Current().Size()
	compact := ui.NewMemo(func() bool { return viewport.Get().Width < tokens.DownloadCompactBreakpoint })
	stacked := ui.NewMemo(func() bool { return viewport.Get().Width < tokens.DownloadInlineBreakpoint })
	ui.DynamicOn(s.downloadRevision.Get, func(_ uint64) {
		panel(bvid, func() {
			row := ui.Row().Style(tokens.DownloadCard, mygostyle.When(compact, mygostyle.Direction(mygostyle.Vertical)))
			row.Children(func() {
				ui.Column().Key("thumbnail").Style(mygostyle.Width(tokens.DownloadCoverWidth), mygostyle.NoShrink(true)).Children(func() {
					s.imageWithRadius(cover, tokens.DownloadCoverWidth, tokens.DownloadCoverHeight, false, tokens.RadiusMedia)
				})
				details := ui.Column().Key("details").Style(mygostyle.MinWidth(0), mygostyle.Gap(tokens.DownloadCardGap))
				details.Style(
					mygostyle.Grow(1),
					mygostyle.When(compact, mygostyle.Grow(0), mygostyle.Width(mygostyle.Fill)),
				)
				details.Children(func() {
					progress := s.progressForKey(bvid)
					header := ui.Row().Key("header").Style(mygostyle.Width(mygostyle.Fill), mygostyle.Gap(tokens.SpaceMedium), mygostyle.Align(mygostyle.Start))
					header.Style(mygostyle.When(stacked, mygostyle.Direction(mygostyle.Vertical)))
					header.Children(func() {
						info := ui.Column().Key("info").Style(mygostyle.MinWidth(0), mygostyle.Gap(tokens.DownloadCardGap))
						info.Style(mygostyle.Grow(1),
							mygostyle.When(stacked, mygostyle.Grow(0), mygostyle.Width(mygostyle.Fill)))
						info.Children(func() {
							ui.Text(title).Style(tokens.MediaTitle).Tooltip(title)
							var metadata []string
							if author != "" {
								metadata = append(metadata, author)
							}
							if length != "" && length != "0:00" {
								metadata = append(metadata, length)
							}
							if len(metadata) > 0 {
								ui.Text(strings.Join(metadata, " · ")).Style(tokens.MutedMeta())
							}
						})
						// Reserve a compact status area above the actions on wide cards.
						// Narrow cards put progress on its own line to keep titles readable.
						// The area appears with the first report and follows the rest.
						ui.Show(func() bool { return progress.Get().Active }, func() {
							status := ui.Column().Key("progress").Label("视频下载进度").Style(mygostyle.MinWidth(0))
							status.Style(mygostyle.Width(200), mygostyle.NoShrink(true),
								mygostyle.When(stacked, mygostyle.Width(mygostyle.Fill), mygostyle.NoShrink(false)))
							status.Children(func() {
								progressView(func() download.Progress { return progress.Get().Progress })
							})
						})
					})
					task, ready := s.queuedTask(bvid)
					busy := s.queue.extraBusy[bvid] != ""
					extrasBusy := busy || s.queue.requested[bvid]
					ui.Row().Key("actions").Label("视频下载选项").Style(tokens.DownloadActions).Children(func() {
						s.queueStreamControls(bvid)
						ui.Spacer()
						actions := ui.Row().Key("buttons").Style(mygostyle.Gap(4))
						actions.Style(mygostyle.When(stacked, mygostyle.Width(mygostyle.Fill), mygostyle.Justify(mygostyle.End)))
						actions.Children(func() {
							if s.downloadBackend != nil {
								components.CompactDownloadButton("封面", components.ButtonOptions{Label: "保存封面", Variant: components.ButtonGhost, Disabled: !ready || task.Cover == "" || s.queue.downloading || s.batchesRunning() || extrasBusy}).OnClick(func() { s.startQueueExtra(bvid, "cover") })
								components.CompactDownloadButton("音频", components.ButtonOptions{Label: "下载音频", Variant: components.ButtonGhost, Disabled: !ready || task.AudioURL == "" || s.queue.downloading || s.batchesRunning() || extrasBusy}).OnClick(func() { s.startQueueExtra(bvid, "audio") })
							}
							components.CompactDownloadButton("移除", components.ButtonOptions{Variant: components.ButtonGhost, Disabled: s.queue.downloading || busy}).OnClick(func() { s.removeStaged(bvid) })
							components.CompactDownloadButton(downloadRequestLabel(s.queue.requested[bvid]), components.ButtonOptions{Label: "下载视频", Variant: components.ButtonPrimary, Icon: icons.Must("download"), Disabled: !ready || s.queue.requested[bvid] || s.runtime.Background == nil || s.downloadBackend == nil}).OnClick(func() { s.startSingleQueuedDownload(bvid) })
						})
					})
				})
			})
		})
	})
}

// parsedGroupPanel lists a parsed multi-part video. Each part's picked state
// and the group's disclosure are signals, so the rows, the header count and
// the add button follow a click without rebuilding the panel.
func (s *State) parsedGroupPanel(group *parsedVideoGroup) {
	count := func() int {
		n := 0
		for _, item := range group.Items {
			if group.selected(item.Key).Get() {
				n++
			}
		}

		return n
	}
	title := func() string {
		return fmt.Sprintf("%s · %s · %d 个视频 · 已选 %d", group.Kind, group.Title, len(group.Items), count())
	}
	components.Disclosure(title, group.Open, func() {
		ui.Column().Key("items").Style(mygostyle.Width(mygostyle.Fill), mygostyle.Gap(4)).Children(func() {
			for _, item := range group.Items {
				picked := group.selected(item.Key)
				row := ui.ButtonBase().Key(item.Key).Label("选择待添加："+item.Title).Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0), mygostyle.MinHeight(tokens.InputHeight), mygostyle.Padding(6, tokens.SpaceSmall), mygostyle.Gap(tokens.SpaceSmall), mygostyle.Radius(tokens.RadiusControl),
					mygostyle.TextColor(mygostyle.Palette.Text),
					mygostyle.When(picked, mygostyle.Background(mygostyle.Palette.Selection), mygostyle.TextColor(mygostyle.Palette.Accent)),
					mygostyle.Hover(mygostyle.Background(mygostyle.Palette.SurfaceHover))).FocusRing(true)
				row.Children(func() {
					ui.Icon(func() *ui.SVG {
						if picked.Get() {
							return icons.Must("check")
						}

						return icons.Must("plus")
					}).Style(mygostyle.Width(16), mygostyle.Height(16), mygostyle.NoShrink(true))
					ui.Text(item.Title).Style(tokens.FlexFillX, mygostyle.MaxLines(1))
					if item.Duration > 0 {
						ui.Text(duration(item.Duration)).Style(tokens.Metadata(), mygostyle.NoShrink(true))
					}
				}).OnClick(func() { picked.Update(func(v bool) bool { return !v }) })
			}
		})
		ui.Row().Key("group-actions").Style(mygostyle.Width(mygostyle.Fill), mygostyle.Wrap(true), mygostyle.Gap(tokens.SpaceSmall)).Children(func() {
			button("添加当前视频", components.ButtonOptions{Variant: components.ButtonOutline}).OnClick(func() {
				s.stageManual(group.Current)
				s.setParsedGroup(nil)
			})
			// The add button follows the parts' signals.
			ui.Dynamic(func() {
				n := count()
				button(fmt.Sprintf("添加已选 (%d)", n), components.ButtonOptions{Variant: components.ButtonPrimary, Disabled: n == 0}).OnClick(func() {
					for _, item := range group.Items {
						if group.selected(item.Key).Get() {
							s.stageManual(item)
						}
					}
					s.setParsedGroup(nil)
				})
			})
			button("取消", components.ButtonOptions{Variant: components.ButtonGhost}).OnClick(func() { s.setParsedGroup(nil) })
		})
	}).Label("解析到的"+group.Kind).Style(tokens.FullWidth, mygostyle.Radius(tokens.RadiusPanel), mygostyle.Overflow(mygostyle.Clip))
}

func (s *State) queueStreamControls(bvid string) {
	entry := s.queue.resolves[bvid]
	if entry == nil || entry.data.Loading {
		caption("正在解析画质与音频")
		return
	}
	if entry.data.Error != "" {
		s.errorRow(entry.data.Error, nil)
		button("重新解析", components.ButtonOptions{Variant: components.ButtonOutline}).OnClick(func() { s.retryQueueItem(bvid) })

		return
	}
	if !entry.data.Loaded || entry.data.Data.PlayURL == nil {
		caption("等待解析")
		return
	}
	play := entry.data.Data.PlayURL

	ui.Row().Key("video-field").Style(mygostyle.Gap(4)).Children(func() {
		ui.Text("画质").Style(tokens.Metadata(), mygostyle.NoShrink(true))
		choice := ui.NewSignal(entry.videoID)
		components.Select(choice, queueVideoOptions(play), components.SelectOptions{Label: "视频画质", Disabled: s.queue.requested[bvid]}).
			Key("quality").Style(
			mygostyle.Width(tokens.DownloadStreamWidth),
			mygostyle.MinWidth(0),
			tokens.CompactDownloadControl,
			mygostyle.FontSize(tokens.Font(tokens.FontButton)),
			mygostyle.Radius(tokens.RadiusControl),
		).OnChange(func() { entry.videoID = choice.Get() })
	})
	audioOptions := queueAudioOptions(play)
	if len(audioOptions) > 0 {
		ui.Row().Key("audio-field").Style(mygostyle.Gap(4)).Children(func() {
			ui.Text("音质").Style(tokens.Metadata(), mygostyle.NoShrink(true))
			choice := ui.NewSignal(entry.audioID)
			components.Select(choice, audioOptions, components.SelectOptions{Label: "音频音质", Disabled: s.queue.requested[bvid]}).
				Key("audio").Style(
				mygostyle.Width(tokens.DownloadAudioWidth),
				mygostyle.MinWidth(0),
				tokens.CompactDownloadControl,
				mygostyle.FontSize(tokens.Font(tokens.FontButton)),
				mygostyle.Radius(tokens.RadiusControl),
			).OnChange(func() { entry.audioID = choice.Get() })
		})
	} else {
		caption("无独立音轨")
	}
}

func (s *State) removeStaged(key string) {
	defer s.refreshDownloads()
	s.cancelPendingManualKey(key)
	if task, ok := s.queuedTask(key); ok {
		delete(s.queue.progress, queueProgressKey(task.Bvid, task.Cid))
	}
	delete(s.stage.keys, key)
	delete(s.stage.sourceNames, key)
	delete(s.queue.resolves, key)
	s.stage.uploads = slices.DeleteFunc(s.stage.uploads, func(v model.VListItem) bool { return v.Bvid == key })
	s.stage.favorites = slices.DeleteFunc(s.stage.favorites, func(v model.FavoriteMedias) bool { return favoriteBvid(v.Bvid, v.BvID) == key })
	s.stage.collections = slices.DeleteFunc(s.stage.collections, func(v model.CollectionItemMedias) bool { return v.Bvid == key })
	s.stage.seasons = slices.DeleteFunc(s.stage.seasons, func(v model.SeasonsArchivesItem) bool { return v.Bvid == key })
	s.stage.series = slices.DeleteFunc(s.stage.series, func(v model.SeriesArchivesItem) bool { return v.Bvid == key })
	s.stage.dynamics = slices.DeleteFunc(s.stage.dynamics, func(v model.DynamicArchiveItem) bool { return v.Bvid == key })
	s.stage.playHistory = slices.DeleteFunc(s.stage.playHistory, func(v model.PlayHistoryItem) bool { return v.History.Bvid == key })
	s.stage.manual = slices.DeleteFunc(s.stage.manual, func(v manualVideo) bool { return v.Key == key })
	delete(s.queue.progress, key)
	delete(s.queue.extraBusy, key)
	s.stage.notice = ""
}

func (s *State) clearStaged() {
	defer s.refreshDownloads()
	s.queue.pending = nil
	s.queue.requested = make(map[string]bool)
	s.stage.keys = make(map[string]bool)
	s.stage.sourceNames = make(map[string]string)
	s.queue.resolves = make(map[string]*queueResolve)
	s.stage.uploads = nil
	s.stage.favorites = nil
	s.stage.collections = nil
	s.stage.seasons = nil
	s.stage.series = nil
	s.stage.dynamics = nil
	s.stage.playHistory = nil
	s.stage.manual = nil
	s.queue.progress = make(map[string]*ui.Signal[stagedProgress])
	s.queue.extraBusy = make(map[string]string)
	s.stage.notice = ""
}

// linkParsing is whether the link in the download toolbar is being parsed, for
// its button to follow: the toolbar keeps its input and is not rebuilt.
func (s *State) linkParsing() bool {
	s.resourceRevision.Get()
	return s.manual.parse.Loading
}

func downloadRequestLabel(queued bool) string {
	if queued {
		return "已排队"
	}

	return "下载"
}

func (s *State) refreshDownloads() {
	s.downloadRevision.Update(func(v uint64) uint64 { return v + 1 })
}

func (s *State) setParsedGroup(group *parsedVideoGroup) {
	s.manual.group = group
	s.refreshDownloads()
}
