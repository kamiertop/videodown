package douyin

import (
	"errors"
	"image"
	"image/color"
	"slices"
	"strconv"
	"testing"
	"time"

	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	dyapi "github.com/kamiertop/videodown/douyin/api"
	dyDownload "github.com/kamiertop/videodown/douyin/download"
	"github.com/kamiertop/videodown/douyin/model"
	"github.com/kamiertop/videodown/internal/gui/components"
	"github.com/kamiertop/videodown/internal/gui/guiruntime"
	"github.com/kamiertop/videodown/internal/gui/tokens"
)

func TestAuthenticatedLibraryDoesNotRenderAnUnrelatedRoute(t *testing.T) {
	state := NewState()
	state.profile.Loaded = true
	state.profile.Data.Uid = "signed-in"
	tester := ui.NewTester(func() {
		state.Form("/bilibili/up", func(string) {}, func() {})
	}, 900, 640)
	tester.Frame()
	if _, ok := tester.Find("抖音视频工具栏"); ok {
		t.Fatal("Douyin built its library for a Bilibili route")
	}
}

func TestScrollPaginationKeepsDouyinContentMounted(t *testing.T) {
	state := NewState()
	var pending []func()
	state.Configure(nil, nil, guiruntime.Runtime{
		After: func(_ time.Duration, fn func()) func() {
			pending = append(pending, fn)
			return func() {}
		},
	})
	list := &state.dynamicFeed
	list.videos.Loaded = true
	list.videos.Data = videoPage{Items: []model.AwemeItem{{AwemeId: "one"}}, More: true}
	scroll := state.scroll(list.scrollKey)
	builds := 0
	tester := ui.NewTester(func() {
		ui.Dynamic(func() {
			state.resourceRevision.Get()
			builds++
			components.ScrollArea(scroll, components.ScrollAreaOptions{}, func() {
				ui.Box().Style(mygostyle.Height(2400), mygostyle.NoShrink(true))
			}).Style(mygostyle.Height(300))
			state.maybeMoreList(list, func() bool { return true })
		})
	}, 500, 400)
	tester.Frame()
	for _, fn := range pending {
		fn()
	}
	pending = nil
	scroll.ScrollTo(0, scroll.MaxY())
	tester.Frame()
	if len(pending) != 1 || builds != 1 {
		t.Fatalf("scroll queued %d pagination timers and ran %d builds", len(pending), builds)
	}
	pending[0]()
	tester.Frame()
	if builds != 1 || scroll.Y() != scroll.MaxY() {
		t.Fatalf("pagination rebuilt the scroll area: builds=%d, offset=%.1f/%.1f", builds, scroll.Y(), scroll.MaxY())
	}
}

// TestUpdateCookieOpensEditor pins the regression where "更新 Cookie" set a
// plain flag nothing read again: the editor must follow it as a signal.
func TestUpdateCookieOpensEditor(t *testing.T) {
	state := NewState()
	state.profile.Loaded = true
	state.profile.Data.Uid = "signed-in"
	state.started = true
	tester := ui.NewTester(func() { tokens.UseTheme(); state.Form("/douyin/profile", func(string) {}, func() {}) }, 900, 640)
	tester.Frame()
	if tester.HasText("抖音 Cookie") {
		t.Fatal("a signed-in account shows the cookie editor unasked")
	}
	if err := tester.Click("更新 Cookie"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if !tester.HasText("抖音 Cookie") {
		t.Fatalf("update did not open the editor: %v", tester.Texts())
	}
	state.cookie.Set("draft")
	if err := tester.Click("取消"); err != nil {
		t.Fatal(err)
	}
	tester.Frame()
	if tester.HasText("抖音 Cookie") || state.cookie.Get() != "" {
		t.Fatalf("cancel did not close the editor and drop the draft: %v %q", tester.Texts(), state.cookie.Get())
	}
	if writes := tester.OwnedWrites(); len(writes) != 0 {
		t.Fatalf("signals written during view construction: %v", writes)
	}
}

// TestDownloadCardFollowsQueueState pins the 1.0 regression where a download
// card and its group header were built once: both change with the queue's
// state, and a download report moves only the item's own bar.
func TestDownloadCardFollowsQueueState(t *testing.T) {
	state := NewState()
	item := &queuedVideo{Data: model.AwemeItem{AwemeId: "1", ItemTitle: "批量作品"}, Status: "active"}
	group := &downloadGroup{ID: 1, Title: "测试分组", Status: "active", InFlight: 1, Items: []*queuedVideo{item}, Open: true}
	state.groups = []*downloadGroup{group}
	tester := ui.NewTester(func() { tokens.UseTheme(); state.downloadPage() }, 1200, 720)
	tester.Frame()
	frame := func() ui.Stats { tester.Frame(); return tester.Stats() }
	if tester.HasText("下载视频") {
		t.Fatal("progress shown before a report")
	}
	state.UpdateDownloadProgress(dyDownload.Progress{AwemeID: "1", Phase: "video", Percent: 40})
	if texts := func() []string { tester.Frame(); return tester.Texts() }(); !tester.HasText("下载视频 40%") {
		t.Fatalf("first report not shown: %v", texts)
	}
	before := frame()
	state.UpdateDownloadProgress(dyDownload.Progress{AwemeID: "1", Phase: "video", Percent: 85})
	after := frame()
	if !tester.HasText("下载视频 85%") || tester.HasText("40%") {
		t.Fatalf("later report not shown: %v", tester.Texts())
	}
	if after.Made != before.Made {
		t.Fatalf("a progress report made %d nodes; it must only update bindings", after.Made-before.Made)
	}
	state.UpdateDownloadProgress(dyDownload.Progress{AwemeID: "1", Phase: "sleep", SleepTotal: 10, SleepRemaining: 7})
	frame()
	if !tester.HasText("休眠中 · 7 秒") {
		t.Fatalf("sleep countdown not shown: %v", tester.Texts())
	}
	// The group's state is discrete: its header is rebuilt with it.
	group.Status, group.InFlight = "stopped", 0
	state.refreshDownloads()
	frame()
	if _, ok := tester.Find("停止"); ok || !tester.HasText("继续 / 重试") || !tester.HasText("关闭") {
		t.Fatalf("stale group header: %v", tester.Texts())
	}
}

func TestDouyinAvatarsStayDrawnAfterUpdates(t *testing.T) {
	const face = "https://example.com/avatar.png"
	red := color.RGBA{R: 220, G: 30, B: 30, A: 255}
	tests := []struct {
		name, path, label string
		load, update      func(*State)
	}{
		{
			name: "follow pagination", path: "/douyin/user", label: "查看抖音用户：已关注作者",
			load: func(s *State) {
				s.profile = resource[model.User]{Loaded: true, Data: model.User{Uid: "account"}}
				s.follows.Data.Followings = []model.FollowItem{
					{SecUid: "one", Nickname: "已关注作者", AvatarThumb: model.Avatar{UrlList: []string{face}}},
				}
			},
			update: func(s *State) {
				s.follows.Data.Followings = append(s.follows.Data.Followings, model.FollowItem{SecUid: "two", Nickname: "新加载作者"})
			},
		},
		{
			name: "author detail", path: "/douyin/user/one", label: "抖音作者资料",
			load: func(s *State) {
				s.profile = resource[model.User]{Loaded: true, Data: model.User{Uid: "account"}}
				s.author.Data.AvatarThumb.UrlList = []string{face}
			},
			update: func(s *State) { s.author.Data.Signature = "更新简介" },
		},
		{
			name: "account refresh", path: "/douyin/profile", label: "抖音账号信息",
			load: func(s *State) {
				s.profile = resource[model.User]{Loaded: true, Data: model.User{Uid: "account", AvatarThumb: model.Avatar{UrlList: []string{face}}}}
			},
			update: func(s *State) { s.profile.Loading = true },
		},
		{
			name: "rail after account arrives", path: "/douyin/download", label: "抖音账号头像",
			load: func(s *State) {
				s.profile = resource[model.User]{Loaded: true, Data: model.User{Uid: "account", AvatarThumb: model.Avatar{UrlList: []string{face}}}}
			},
			update: func(s *State) { s.profile.Loading = true },
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s := NewState()
			img := image.NewRGBA(image.Rect(0, 0, 1, 1))
			img.SetRGBA(0, 0, red)
			s.images.Add(face).Bitmap.Set(ui.NewBitmap(img))
			test := ui.NewTester(func() {
				tokens.UseTheme()
				navigate := func(string) {}
				s.Layout(func() string { return tc.path }, navigate, func() { s.Form(tc.path, navigate, func() {}) })
			}, 1200, 880)
			t.Cleanup(test.Close)
			checkAvatar := func() {
				t.Helper()
				bounds, ok := test.Find(tc.label)
				if !ok {
					t.Fatalf("missing %q", tc.label)
				}
				rendered := test.Image()
				for y := int(bounds.Y); y < int(bounds.Y+bounds.H); y++ {
					for x := int(bounds.X); x < int(bounds.X+bounds.W); x++ {
						if rendered.RGBAAt(x, y) == red {
							return
						}
					}
				}
				t.Fatalf("cached avatar is missing in %q", tc.label)
			}
			tc.load(s)
			s.refreshResources()
			test.Frame()
			checkAvatar()

			// A mounted avatar should keep its bitmap after its cache entry is evicted.
			s.images.Delete(face)
			tc.update(s)
			s.refreshResources()
			test.Frame()
			checkAvatar()
		})
	}
}

func TestFavoriteTabRefreshButtonsFollowTheirRequests(t *testing.T) {
	for _, tab := range []string{"favorite", "folder", "collection"} {
		t.Run(tab, func(t *testing.T) {
			s := NewState()
			s.profile = resource[model.User]{Loaded: true, Data: model.User{Uid: "signed-in"}}
			var work func() error
			var done func(error)
			requests := 0
			s.Configure(&dyapi.Douyin{}, nil, guiruntime.Runtime{
				Run: func(job func() error, complete func(error)) {
					requests++
					work, done = job, complete
				},
			})
			folders := s.catalog("folder", "")
			collections := s.catalog("collection", "")
			for _, cat := range []*folderCatalog{folders, collections} {
				cat.folders = resource[[]folder]{Loaded: true, Data: []folder{{Key: "one", Title: "目录条目"}}}
			}
			s.favoriteFeed.src = s.baseSource("favorite")
			s.favoriteFeed.src.Load = func(cursor int) (videoPage, error) {
				if cursor != 0 {
					t.Fatalf("video refresh loaded cursor %d", cursor)
				}

				return videoPage{Items: testItems("new-1", "new-2")}, nil
			}
			s.favoriteFeed.videos = resource[videoPage]{Loaded: true, Data: videoPage{Items: testItems("old")}}

			path, label := "/douyin/favorite", "刷新视频"
			if tab != "favorite" {
				path += "/" + tab
				label = "刷新列表"
			}
			s.Enter(path)
			test := ui.NewTester(func() {
				tokens.UseTheme()
				s.Form(path, func(string) {}, func() {})
			}, 1200, 780)
			t.Cleanup(test.Close)
			test.Frame()
			if slices.Contains(test.Texts(), "目录") {
				t.Fatal("unexpected directory toggle")
			}
			if requests != 0 {
				t.Fatalf("cached tab queued %d requests", requests)
			}
			if err := test.Click(label); err != nil {
				t.Fatal(err)
			}
			test.Frame()
			if requests != 1 || s.favoriteFeed.videos.Loading != (tab == "favorite") ||
				folders.folders.Loading != (tab == "folder") || collections.folders.Loading != (tab == "collection") {
				t.Fatal("refresh did not request exactly the active tab's data")
			}
			if control, ok := test.AccessByRole(ui.RoleButton, label); !ok || !control.Disabled {
				t.Fatalf("%q remained enabled during loading", label)
			}
			if tab == "favorite" {
				done(work())
				test.Frame()
				if !test.HasText("已加载 2") {
					t.Fatalf("favorite count did not update: %v", test.Texts())
				}
			} else {
				if !test.HasText("列表 · 0") {
					t.Fatalf("catalog count did not follow the reset: %v", test.Texts())
				}
				done(errors.New("目录刷新失败"))
				test.Frame()
				if !test.HasText("目录刷新失败") {
					t.Fatalf("catalog error was hidden: %v", test.Texts())
				}
			}
			if control, ok := test.AccessByRole(ui.RoleButton, label); !ok || control.Disabled {
				t.Fatalf("%q did not re-enable after completion", label)
			}
		})
	}
}

func TestResizeKeepsDouyinDownloadCardMounted(t *testing.T) {
	s := NewState()
	item := &queuedVideo{Data: model.AwemeItem{AwemeId: "test", ItemTitle: "测试视频"}, Status: "active"}
	test := ui.NewTester(func() { s.downloadCard(item, false) }, 1200, 880)
	t.Cleanup(test.Close)
	test.Frame()
	made := test.Stats().Made
	test.Resize(1201, 880)
	if after := test.Stats().Made; after != made {
		t.Fatalf("resize within the same layout created %d elements", after-made)
	}
}

func TestFolderSwitchKeepsCatalogRows(t *testing.T) {
	s := NewState()
	s.api = &dyapi.Douyin{}
	s.runtime.Run = func(func() error, func(error)) {}
	s.profile = resource[model.User]{Loaded: true, Data: model.User{Uid: "signed-in"}}
	cat := s.catalog("folder", "")
	cat.folders.Loaded = true
	for i := range 200 {
		id := strconv.Itoa(i)
		cat.folders.Data = append(cat.folders.Data, folder{Key: id, Title: "目录" + id})
	}
	const root = "/douyin/favorite/folder"
	s.Enter(root)
	tt := ui.NewTester(func() { tokens.UseTheme(); s.Form(root, s.Enter, func() {}) }, 1200, 880)
	t.Cleanup(tt.Close)
	tt.Frame()
	for _, id := range []string{"0", "1", "2", "3"} {
		before := tt.Stats().Made
		s.Enter(root + "/" + id)
		tt.Frame()
		if !tt.HasText("正在加载作品") || s.folderFeed.src.Key != "folder:"+id {
			t.Fatalf("missing loading state for %s", id)
		}
		if made := tt.Stats().Made - before; made >= 100 {
			t.Fatalf("switch to %s made %d nodes", id, made)
		}
	}
	s.Enter(root)
	tt.Frame()
	if tt.HasText("正在加载作品") || !tt.HasText("暂无作品") {
		t.Fatal("returning to catalog did not clear the active list")
	}
}

func TestVirtualVideoRows(t *testing.T) {
	s := NewState()
	list := &s.dynamicFeed
	for i := range 1000 {
		list.videos.Data.Items = append(list.videos.Data.Items, model.AwemeItem{AwemeId: strconv.Itoa(i)})
	}
	tt := ui.NewTester(func() { tokens.UseTheme(); s.libraryVideos(list, nil) }, 980, 720)
	t.Cleanup(tt.Close)
	tt.Advance(80 * time.Millisecond)
	first, ok := tt.Find("选择抖音作品：0")
	second, ok2 := tt.Find("选择抖音作品：1")
	if !ok || !ok2 || first.W < 100 || first.H < first.W || second.X <= first.X || second.Y != first.Y {
		t.Fatalf("unexpected card bounds %v %v", first, second)
	}
	if made := tt.Stats().Made; made >= 1000 {
		t.Fatalf("mounted %d nodes for the first viewport", made)
	}
	if err := tt.Click("选择抖音作品：0"); err != nil || !s.selected["0"] {
		t.Fatalf("selection failed: %v", err)
	}
	scroll := s.scroll(list.scrollKey)
	if scroll.MaxY() < 10000 {
		t.Fatalf("short list %v", scroll.MaxY())
	}
	scroll.ScrollTo(0, scroll.MaxY())
	tt.Advance(100 * time.Millisecond)
	if _, ok := tt.Find("选择抖音作品：999"); !ok {
		t.Fatalf("last item missing at %v/%v", scroll.Y(), scroll.MaxY())
	}
	scroll.ScrollTo(0, 0)
	tt.Resize(640, 720)
	tt.Advance(100 * time.Millisecond)
	if _, ok := tt.Find("选择抖音作品：0"); !ok || !s.selected["0"] {
		t.Fatal("lost first card or selection")
	}
}

func TestVideoPagingWaitsForTouchpad(t *testing.T) {
	s := NewState()
	var pending []func()
	s.runtime.After = func(_ time.Duration, fn func()) func() { pending = append(pending, fn); return func() {} }
	list := &s.dynamicFeed
	list.videos.Loaded = true
	for i := range 60 {
		list.videos.Data.Items = append(list.videos.Data.Items, model.AwemeItem{AwemeId: strconv.Itoa(i)})
	}
	tt := ui.NewTester(func() { tokens.UseTheme(); s.libraryVideos(list, nil) }, 900, 680)
	t.Cleanup(tt.Close)
	tt.Advance(80 * time.Millisecond)
	scroll := s.scroll(list.scrollKey)
	at := ui.Point{X: 60, Y: 140}
	tt.SendScroll(at, ui.ScrollEvent{Phase: ui.ScrollBegan, Precise: true})
	tt.SendScroll(at, ui.ScrollEvent{Phase: ui.ScrollMoved, Precise: true, DY: 50})
	if scroll.Y() <= 0 {
		t.Fatal("gesture did not reach list")
	}
	list.videos.Data.More = true
	s.refreshResources()
	scroll.ScrollTo(0, scroll.MaxY())
	tt.Advance(48 * time.Millisecond)
	if len(pending) != 0 {
		t.Fatal("started paging during gesture")
	}
	tt.SendScroll(at, ui.ScrollEvent{Phase: ui.ScrollEnded, Precise: true})
	tt.Advance(48 * time.Millisecond)
	if len(pending) != 1 {
		t.Fatalf("end scheduled %d loads", len(pending))
	}
}

func TestHiddenLibraryDoesNotAutoPage(t *testing.T) {
	state := NewState()
	router := ui.NewRouter("/library")
	router.Transition = ui.PageNone
	queued := 0
	state.runtime.After = func(time.Duration, func()) func() { queued++; return func() {} }
	list := &state.dynamicFeed
	list.videos.Loaded = true
	tt := ui.NewTester(func() {
		router.View(func(page *ui.Route) {
			if page.Match("/library") {
				state.libraryVideos(list, nil)
			} else {
				ui.Text("详情")
			}
		})
	}, 900, 680)
	t.Cleanup(tt.Close)
	tt.Advance(64 * time.Millisecond)
	router.Push("/details")
	tt.Advance(64 * time.Millisecond)
	list.videos.Data.More = true
	state.refreshResources()
	tt.Advance(64 * time.Millisecond)
	if queued != 0 {
		t.Fatalf("hidden list queued %d pages", queued)
	}
	router.Back()
	tt.Advance(64 * time.Millisecond)
	if queued != 1 {
		t.Fatalf("restored list queued %d pages", queued)
	}
}
