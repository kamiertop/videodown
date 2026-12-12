package douyin

import (
	"errors"
	"strconv"
	"testing"

	"github.com/egoist/mygo/ui"

	dyapi "github.com/kamiertop/videodown/douyin/api"
	"github.com/kamiertop/videodown/douyin/download"
	"github.com/kamiertop/videodown/internal/gui/tokens"
)

func TestParseFailureDoesNotPersistAcrossPages(t *testing.T) {
	s := NewState()
	s.api = &dyapi.Douyin{}
	s.link.Set("无效链接")
	s.runtime.Run = func(work func() error, done func(error)) { done(work()) }
	var notifications []string
	s.runtime.Notify = func(message string, failed bool) {
		if failed {
			notifications = append(notifications, message)
		}
	}
	path := "/douyin/download"
	test := ui.NewTester(func() {
		tokens.UseTheme()
		s.Form(path, func(string) {}, func() {})
	}, 1200, 720)
	test.Frame()
	if err := test.Click("解析"); err != nil {
		t.Fatal(err)
	}
	const message = "请输入有效的抖音链接或作品 ID"
	if len(notifications) != 1 || notifications[0] != message {
		t.Fatalf("parse failure notifications = %v", notifications)
	}
	for _, path = range []string{"/douyin/download", "/douyin/user", "/douyin/history", "/douyin/download"} {
		test.Frame()
		if test.HasText(message) {
			t.Fatalf("parse error rendered inline on %s", path)
		}
	}
}

// TestHistoryOpenFailureShowsToast verifies that opening a moved or deleted
// file reports the reason as a toast instead of failing silently, matching
// the YouTube history page.
func TestHistoryOpenFailureShowsToast(t *testing.T) {
	s := NewState()
	s.history.Data.Items = []download.HistoryItem{{AwemeID: "gone1", Title: "被移动的视频", Path: "/download/moved/video.mp4"}}
	s.runtime.OpenFile = func(string) error { return errors.New("文件不存在") }
	s.runtime.OpenLocation = func(string) error { return errors.New("文件所在目录不存在") }
	s.runtime.Run = func(work func() error, done func(error)) { done(work()) }
	var toasts []string
	s.runtime.Notify = func(message string, failed bool) {
		if failed {
			toasts = append(toasts, message)
		}
	}
	test := ui.NewTester(func() {
		tokens.UseTheme()
		s.Form("/douyin/history", func(string) {}, func() {})
	}, 1200, 720)
	test.Frame()
	if err := test.Click("本地打开"); err != nil {
		t.Fatal(err)
	}
	test.Frame()
	if len(toasts) != 1 || toasts[0] != "打开失败：文件不存在" {
		t.Fatalf("open failure toast = %v", toasts)
	}
	if err := test.Click("打开目录"); err != nil {
		t.Fatal(err)
	}
	test.Frame()
	if len(toasts) != 2 || toasts[1] != "打开失败：文件所在目录不存在" {
		t.Fatalf("open-location failure toast = %v", toasts)
	}
	// 成功打开不再弹出错误。
	s.runtime.OpenFile = func(string) error { return nil }
	if err := test.Click("本地打开"); err != nil {
		t.Fatal(err)
	}
	test.Frame()
	if len(toasts) != 2 {
		t.Fatal("successful open raised an error toast")
	}
}

// TestHistoryOpenFailureInlineFallback verifies the page-level red note when
// no toast channel exists (tests and offscreen rendering).
func TestHistoryOpenFailureInlineFallback(t *testing.T) {
	s := NewState()
	s.history.Data.Items = []download.HistoryItem{{AwemeID: "gone2", Title: "被移动的视频", Path: "/download/moved/video.mp4"}}
	s.runtime.OpenFile = func(string) error { return errors.New("文件不存在") }
	s.runtime.Run = func(work func() error, done func(error)) { done(work()) }
	test := ui.NewTester(func() {
		tokens.UseTheme()
		s.Form("/douyin/history", func(string) {}, func() {})
	}, 1200, 720)
	test.Frame()
	if err := test.Click("本地打开"); err != nil {
		t.Fatal(err)
	}
	test.Frame()
	if !test.HasText("打开失败：文件不存在") {
		t.Fatal("inline fallback message missing")
	}
}

func TestHistoryAutoPage(t *testing.T) {
	s := NewState()
	s.backend = &download.Service{}
	s.history.Loaded = true
	s.history.Data.HasMore = true
	for i := range 20 {
		id := strconv.Itoa(i)
		s.history.Data.Items = append(s.history.Data.Items, download.HistoryItem{AwemeID: id, Title: id})
	}
	var requests int
	var finish func(error)
	s.runtime.Run = func(_ func() error, done func(error)) {
		requests++
		finish = done
	}
	test := ui.NewTester(func() {
		tokens.UseTheme()
		s.Form("/douyin/history", func(string) {}, func() {})
	}, 1200, 720)
	t.Cleanup(test.Close)
	test.Frame()
	scroll := s.scroll("history")
	if requests != 0 || scroll.MaxY() <= 0 {
		t.Fatal("expected scrollable history without requests")
	}
	scroll.ScrollTo(0, scroll.MaxY())
	test.Frame()
	test.Frame()
	if requests != 1 || !s.historyMore.Loading {
		t.Fatalf("expected one request, got %d", requests)
	}
	finish(errors.New("分页失败"))
	s.refreshResources()
	test.Frame()
	test.Frame()
	if requests != 1 || !test.HasText("分页失败") {
		t.Fatal("failed page should wait for retry")
	}
}
