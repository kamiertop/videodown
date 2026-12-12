package youtube

import (
	"context"
	"fmt"
	"strconv"
	"testing"
	"time"

	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kamiertop/videodown/internal/gui/tokens"
	"github.com/kamiertop/videodown/internal/storage"
	yt "github.com/kamiertop/videodown/youtube"
)

func TestPreviewActions(t *testing.T) {
	for _, action := range []string{"下载", "保存封面", "移除"} {
		t.Run(action, func(t *testing.T) {
			store, err := storage.OpenMemory()
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = store.Close() })
			s := NewState()
			runtime := syncRuntime()
			scheduled := 0
			var complete func(error)
			runtime.Background = func(_ func() error, done func(error)) { scheduled++; complete = done }
			s.Configure(yt.New(store), runtime)
			t.Cleanup(s.Stop)
			s.video = yt.Video{ID: "jNQXAC9IVRw", Title: "测试视频", Cover: "https://i.ytimg.com/vi/jNQXAC9IVRw/hqdefault.jpg", Formats: []yt.Format{{ID: 18, Label: "360p"}}}
			s.format = 18
			test := ui.NewTester(func() {
				tokens.UseTheme()
				s.Form("/youtube/download", nil)
			}, 800, 650)
			test.Frame()
			if err := test.Click(action); err != nil {
				t.Fatal(err)
			}
			test.Frame()
			switch action {
			case "下载":
				if scheduled != 1 || len(s.queue) != 1 || s.queue[0].Status != "active" || s.queue[0].Format != 18 || s.video.ID != "" {
					t.Fatalf("download did not start with selected format: scheduled=%d, queued=%d, preview=%q", scheduled, len(s.queue), s.video.ID)
				}
				if _, ok := test.Find("YouTube 队列任务：1"); !ok || test.HasText("手动添加") {
					t.Fatal("manual task should render without a group header")
				}
				complete(nil)
				test.Frame()
				test.Frame()
				if len(s.queue) != 0 || s.PendingDownloadCount() != 0 || test.HasText("测试视频") {
					t.Fatal("completed task still visible in the download list")
				}
				if got := s.playlistTaskLabel(&playlistRow{Video: yt.Video{ID: "jNQXAC9IVRw"}}); got != "已完成" {
					t.Fatalf("playlist task status = %q, want 已完成", got)
				}
			case "保存封面":
				if scheduled != 1 || len(s.queue) != 0 || !s.coverSaving || s.video.ID == "" {
					t.Fatalf("cover action did not start independently: scheduled=%d, queued=%d, saving=%t, preview=%q", scheduled, len(s.queue), s.coverSaving, s.video.ID)
				}
			case "移除":
				if scheduled != 0 || len(s.queue) != 0 || s.video.ID != "" || test.HasText("测试视频") {
					t.Fatalf("remove left preview or scheduled work: scheduled=%d, queued=%d, preview=%q", scheduled, len(s.queue), s.video.ID)
				}
			}
		})
	}
}

func TestDownloadListVirtualizesExpandedGroup(t *testing.T) {
	s := NewState()
	s.ctx = context.Background()
	var scheduled int
	s.runtime.Background = func(func() error, func(error)) { scheduled++ }
	group := &queueGroup{Key: "playlist", Title: "测试分组"}
	s.queueGroups = []*queueGroup{group}
	for i := range 60 {
		s.queue = append(s.queue, &queueItem{
			ID: uint64(i + 1), Group: group, Status: "queued",
			Video: yt.Video{ID: strconv.Itoa(i), Title: fmt.Sprintf("队列视频 %d", i)},
		})
	}
	target := s.queue[40]
	target.Status = "ready"
	test := ui.NewTester(func() {
		tokens.UseTheme()
		s.Form("/youtube/download", nil)
	}, 1200, 720)
	test.Frame()
	if test.HasText("YouTube 队列任务：") || scheduled != 0 {
		t.Fatal("collapsed group rendered or prepared its tasks")
	}
	if err := test.Click("展开或收起分组：playlist"); err != nil {
		t.Fatal(err)
	}
	test.Frame()
	test.Advance(2 * time.Millisecond)
	if !group.Expanded || !test.HasText("YouTube 队列任务：1") || scheduled != 0 {
		t.Fatalf("expand: open=%v, first task visible=%v, scheduled=%d", group.Expanded, test.HasText("YouTube 队列任务：1"), scheduled)
	}

	s.downloadList.ScrollTo(42, mygostyle.Start)
	test.Frame()
	test.Advance(2 * time.Millisecond)
	if _, ok := test.Find(fmt.Sprintf("YouTube 队列任务：%d", target.ID)); !ok || !target.DetailsLoading || scheduled != 1 {
		t.Fatalf("visible task should schedule one format lookup, scheduled %d", scheduled)
	}
	s.removeItem(s.queue[0])
	test.Frame()
	first, _ := s.downloadList.Visible()
	if first != 41 || s.downloadRows[first] != target {
		t.Fatalf("first visible row = %d, want the same task at 41", first)
	}

	s.video = yt.Video{ID: "preview", Title: "新解析视频"}
	s.revealPreview = true
	s.refreshQueue()
	test.Frame()
	first, _ = s.downloadList.Visible()
	if first != 0 || !test.HasText("新解析视频") || scheduled != 1 {
		t.Fatal("new preview should reveal the first row without scheduling another task lookup")
	}
	s.downloadList.ScrollTo(42, mygostyle.Start)
	test.Frame()
	test.Advance(2 * time.Millisecond)
	if scheduled != 1 {
		t.Fatalf("revisiting a task with a lookup in progress scheduled %d lookups", scheduled)
	}
}

func TestPlaylistListKeepsSelectionAndPagination(t *testing.T) {
	s := NewState()
	s.api = yt.New(nil)
	s.ctx = context.Background()
	var scheduled int
	s.runtime.Background = func(func() error, func(error)) { scheduled++ }
	s.playlist = yt.Playlist{Title: "测试播放列表", Continuation: "next"}
	for i := range 60 {
		s.playlistRows = append(s.playlistRows, &playlistRow{
			Video: yt.Video{ID: strconv.Itoa(i), Title: fmt.Sprintf("列表视频 %d", i)},
		})
	}
	firstRow := s.playlistRows[0]
	test := ui.NewTester(func() {
		tokens.UseTheme()
		s.Form("/youtube/playlist", nil)
	}, 1200, 720)
	test.Frame()
	if err := test.Click("选择视频：0"); err != nil {
		t.Fatal(err)
	}
	if !firstRow.Selected {
		t.Fatal("click did not select the video")
	}

	if scheduled != 0 {
		t.Fatal("loaded before scrolling")
	}
	s.playlistList.ScrollToEnd()
	test.Frame()
	if _, ok := test.Find("列表视频 59"); !ok {
		t.Fatal("last video missing at end of list")
	}
	test.Frame()
	if scheduled != 1 || !s.playlistLoading {
		t.Fatalf("pagination should schedule one request, scheduled %d", scheduled)
	}

	s.playlistList.ScrollTo(0, mygostyle.Start)
	test.Frame()
	if !firstRow.Selected || !test.HasText("1 / 60") {
		t.Fatal("selection was lost after scrolling out of view")
	}
	if err := test.Click("移除列表视频：0"); err != nil {
		t.Fatal(err)
	}
	test.Frame()
	if len(s.playlistRows) != 59 || s.playlistRows[0].Video.ID != "1" {
		t.Fatal("removing a playlist row did not update the list")
	}
}

// TestPreviewAudioToggleUpdatesCard pins the regression where toggling audio
// mode changed plain fields and nothing re-ran: the card's quality options are
// rebuilt from the queue revision.
func TestPreviewAudioToggleUpdatesCard(t *testing.T) {
	store, err := storage.OpenMemory()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	s := NewState()
	s.Configure(yt.New(store), syncRuntime())
	t.Cleanup(s.Stop)
	s.video = yt.Video{ID: "jNQXAC9IVRw", Title: "测试视频", Formats: []yt.Format{{ID: 18, Label: "360p"}}, AudioFormats: []yt.Format{{ID: 140, Label: "128k"}}}
	s.format = 18
	test := ui.NewTester(func() {
		tokens.UseTheme()
		s.Form("/youtube/download", nil)
	}, 800, 650)
	test.Frame()
	if !test.HasText("360p") {
		t.Fatalf("video format not selected: %v", test.Texts())
	}
	if err := test.Click("解析卡片音频模式"); err != nil {
		t.Fatal(err)
	}
	test.Frame()
	if !s.audioOnly || s.format != 0 || test.HasText("360p") {
		t.Fatalf("audio mode did not rebuild the quality options: audio=%v format=%d texts=%v", s.audioOnly, s.format, test.Texts())
	}
	if err := test.Click("解析卡片音频模式"); err != nil {
		t.Fatal(err)
	}
	test.Frame()
	if s.audioOnly || test.HasText("128k") {
		t.Fatalf("video mode did not restore the quality options: audio=%v texts=%v", s.audioOnly, test.Texts())
	}
}

// TestQueueRowFollowsProgressAndState pins the 1.0 regression where a queue row
// was built once: its status follows the item's download report, and the row
// is rebuilt as the item's state changes.
func TestQueueRowFollowsProgressAndState(t *testing.T) {
	s := NewState()
	s.ctx = context.Background()
	s.runtime.Background = func(func() error, func(error)) {}
	group := &queueGroup{Key: manualQueueGroupKey, Title: "手动添加", Expanded: true}
	item := &queueItem{ID: 1, Group: group, Status: "active", Video: yt.Video{ID: "v1", Title: "队列视频"}}
	s.queueGroups = []*queueGroup{group}
	s.queue = []*queueItem{item}
	item.setProgress(yt.Progress{Phase: "正在解析"})
	test := ui.NewTester(func() {
		tokens.UseTheme()
		s.Form("/youtube/download", nil)
	}, 1200, 720)
	test.Frame()
	if !test.HasText("正在解析") {
		t.Fatalf("resolving status missing: %v", test.Texts())
	}
	item.setProgress(yt.Progress{Phase: "下载视频", Percent: 40, Speed: 1024})
	test.Frame()
	if !test.HasText("40% · 下载视频") {
		t.Fatalf("first report not shown: %v", test.Texts())
	}
	before := test.Stats()
	item.setProgress(yt.Progress{Phase: "下载视频", Percent: 85, Speed: 2048})
	test.Frame()
	after := test.Stats()
	if !test.HasText("85% · 下载视频") || test.HasText("40%") {
		t.Fatalf("later report not shown: %v", test.Texts())
	}
	if after.Made != before.Made {
		t.Fatalf("a progress report made %d nodes; it must only update bindings", after.Made-before.Made)
	}
	// The item's state is discrete: the row is rebuilt with it, showing the
	// failure and the retry controls instead of the status.
	item.Status, item.Error = "error", "网络错误"
	s.refreshQueue()
	test.Frame()
	if !test.HasText("下载失败") || !test.HasText("重试") || test.HasText("85% · 下载视频") {
		t.Fatalf("stale row after a state change: %v", test.Texts())
	}
}

func TestPlaylistAutoPageEmptyAndRetry(t *testing.T) {
	s := NewState()
	s.api = yt.New(nil)
	s.ctx = t.Context()
	s.playlist = yt.Playlist{Title: "列表", Continuation: "next"}
	var requests int
	var finish func(error)
	s.runtime.Background = func(_ func() error, done func(error)) {
		requests++
		finish = done
	}
	test := ui.NewTester(func() {
		tokens.UseTheme()
		s.Form("/youtube/playlist", nil)
	}, 1200, 720)
	t.Cleanup(test.Close)
	test.Frame()
	test.Frame()
	if requests != 1 {
		t.Fatalf("empty page scheduled %d requests", requests)
	}
	finish(context.DeadlineExceeded)
	test.Frame()
	test.Frame()
	if requests != 1 {
		t.Fatal("failed page retried automatically")
	}
	if err := test.Click("重试加载"); err != nil {
		t.Fatal(err)
	}
	if requests != 2 {
		t.Fatalf("retry count = %d", requests)
	}
	finish(nil)
	test.Frame()
	test.Frame()
	if requests != 2 || s.playlist.Continuation != "" {
		t.Fatal("did not stop on final page")
	}
}
