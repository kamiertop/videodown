package bilibili

import (
	"image"
	"image/color"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	biliapi "github.com/kamiertop/videodown/bilibili/api"
	bilidownload "github.com/kamiertop/videodown/bilibili/download"
	"github.com/kamiertop/videodown/bilibili/model"
	"github.com/kamiertop/videodown/internal/gui/guiruntime"
	"github.com/kamiertop/videodown/internal/gui/tokens"
)

// These tests pin the 1.0 regressions where a handler changed plain state and
// nothing re-ran: views run once, so what a click changes must be a signal the
// view reads, or the state must be followed by a refresh.

func routeTester(s *State, route string) *ui.Tester {
	path := ui.NewSignal(route)
	render := func() {
		tokens.UseTheme()
		ui.Watch(path.Get, func(r, _ string) { s.Enter(r) })
		s.Layout(path.Get, path.Set, func() {
			ui.DynamicOn(path.Get, func(route string) { s.Form(route, path.Set, func() {}) })
		})
	}
	test := ui.NewTester(render, 1200, 880)
	s.auth.loggedIn = true
	s.started = true
	test.Frame()

	return test
}

func requireTexts(t *testing.T, test *ui.Tester, want ...string) {
	t.Helper()
	test.Frame()
	texts := test.Texts()
	for _, w := range want {
		if !test.HasText(w) {
			t.Fatalf("missing %q in %v", w, texts)
		}
	}
}

func forbidTexts(t *testing.T, test *ui.Tester, unwanted ...string) {
	t.Helper()
	test.Frame()
	texts := test.Texts()
	for _, w := range unwanted {
		if test.HasText(w) {
			t.Fatalf("unexpected %q in %v", w, texts)
		}
	}
}

func checkClean(t *testing.T, test *ui.Tester) {
	t.Helper()
	if writes := test.OwnedWrites(); len(writes) != 0 {
		t.Errorf("signals written outside handlers: %v", writes)
	}
	if reads := test.Untracked(); len(reads) != 0 {
		t.Errorf("signals read once in a view body: %v", reads)
	}
	if static := test.StaticEffects(); len(static) != 0 {
		t.Errorf("watches or effects that read no signal on their first run: %v", static)
	}
}

func loadAuthorUploads(s *State) {
	s.author.info.Loaded = true
	s.author.info.Data = model.UserInfoData{Mid: 42, Name: "测试UP主"}
	s.author.uploads.Loaded = true
	s.author.uploads.Data.Page.Count = 2
	s.author.uploads.Data.List.Vlist = []model.VListItem{{Bvid: "BV1A", Title: "视频甲"}, {Bvid: "BV1B", Title: "视频乙"}}
}

func TestAuthorCardSelectionUpdatesControls(t *testing.T) {
	s := NewState()
	loadAuthorUploads(s)
	test := routeTester(s, "/bilibili/up/42")
	requireTexts(t, test, "下载已选 (0)", "全选")
	if err := test.Click("选择视频：视频甲"); err != nil {
		t.Fatal(err)
	}
	requireTexts(t, test, "下载已选 (1)")
	if !s.isSelected("BV1A") {
		t.Fatal("card click did not pick the video")
	}
	if err := test.Click("全选"); err != nil {
		t.Fatal(err)
	}
	requireTexts(t, test, "取消全选", "下载已选 (2)")
	if err := test.Click("取消全选"); err != nil {
		t.Fatal(err)
	}
	requireTexts(t, test, "全选", "下载已选 (0)")
	checkClean(t, test)
}

// TestUnselectableCardsMakeNoStaticWatches covers cards whose video cannot be
// picked: what follows their selection must still read the signal first, or it
// would never run again (mygo reports such watches in development builds).
func TestUnselectableCardsMakeNoStaticWatches(t *testing.T) {
	s := NewState()
	s.author.info.Loaded = true
	s.author.info.Data = model.UserInfoData{Mid: 42, Name: "测试UP主"}
	s.author.uploads.Loaded = true
	s.author.uploads.Data.List.Vlist = []model.VListItem{{Bvid: "av170001", Title: "无 BV 号的视频"}, {Bvid: "BV1A", Title: "视频甲"}}
	s.dynamic.items.Loaded = true
	s.dynamic.items.Data.Items = []model.DynamicArchiveItem{{Bvid: "", Title: "已失效动态", Mid: 7, AuthorName: "作者"}}
	test := routeTester(s, "/bilibili/up/42")
	requireTexts(t, test, "视频甲", "无 BV 号的视频")
	checkClean(t, test)
	// The selectable card next to them still follows its signal.
	if err := test.Click("选择视频：视频甲"); err != nil {
		t.Fatal(err)
	}
	requireTexts(t, test, "下载已选 (1)")
	checkClean(t, test)
}

func TestAuthorTabsSwitchContent(t *testing.T) {
	s := NewState()
	loadAuthorUploads(s)
	s.author.lists.Loaded = true
	test := routeTester(s, "/bilibili/up/42")
	requireTexts(t, test, "视频甲")
	if err := test.Click("合集 / 系列"); err != nil {
		t.Fatal(err)
	}
	forbidTexts(t, test, "视频甲")
	requireTexts(t, test, "暂无合集或系列", "查看投稿")
	if err := test.Click("查看投稿"); err != nil {
		t.Fatal(err)
	}
	requireTexts(t, test, "视频甲")
	forbidTexts(t, test, "暂无合集或系列")
	// The tab buttons switch the same way.
	if err := test.Click("合集 / 系列"); err != nil {
		t.Fatal(err)
	}
	requireTexts(t, test, "暂无合集或系列")
	if err := test.Click("投稿"); err != nil {
		t.Fatal(err)
	}
	requireTexts(t, test, "视频甲")
	checkClean(t, test)
}

func TestDynamicRowSelectionUpdatesToolbar(t *testing.T) {
	s := NewState()
	s.dynamic.items.Loaded = true
	s.dynamic.items.Data.Items = []model.DynamicArchiveItem{{Bvid: "BV1A", Title: "动态甲", Mid: 7, AuthorName: "作者"}}
	test := routeTester(s, "/bilibili/dynamic")
	requireTexts(t, test, "已加载 1 个 · 已选 0 个")
	forbidTexts(t, test, "清空选择")
	if err := test.Click("选择动态视频：动态甲"); err != nil {
		t.Fatal(err)
	}
	requireTexts(t, test, "已加载 1 个 · 已选 1 个", "取消选择动态视频：动态甲", "清空选择")
	if err := test.Click("清空选择"); err != nil {
		t.Fatal(err)
	}
	requireTexts(t, test, "已加载 1 个 · 已选 0 个", "选择动态视频：动态甲")
	forbidTexts(t, test, "清空选择")
	checkClean(t, test)
}

func TestPlayHistorySelectionUpdatesToolbar(t *testing.T) {
	s := NewState()
	s.play.items.Loaded = true
	s.play.items.Data = model.PlayHistoryData{List: []model.PlayHistoryItem{
		{Title: "历史甲", History: model.PlayHistory{Bvid: "BV1H"}},
		{Title: "历史乙", History: model.PlayHistory{Bvid: "BV1I"}},
	}}
	test := routeTester(s, "/bilibili/play-history")
	requireTexts(t, test, "下载已选 (0)", "全选")
	if err := test.Click("选择视频：历史甲"); err != nil {
		t.Fatal(err)
	}
	requireTexts(t, test, "下载已选 (1)")
	if err := test.Click("全选"); err != nil {
		t.Fatal(err)
	}
	requireTexts(t, test, "取消全选", "下载已选 (2)")
	checkClean(t, test)
}

func TestParsedGroupPartsFollowClicks(t *testing.T) {
	s := NewState()
	s.setParsedGroup(newParsedGroup("合集", "解析", manualVideo{Key: "BVp", Title: "分P一"},
		[]manualVideo{{Key: "BVp", Title: "分P一"}, {Key: "BVq", Title: "分P二"}}))
	test := ui.NewTester(func() { tokens.UseTheme(); s.download() }, 1200, 880)
	requireTexts(t, test, "已选 2", "添加已选 (2)")
	if err := test.Click("选择待添加：分P一"); err != nil {
		t.Fatal(err)
	}
	requireTexts(t, test, "已选 1", "添加已选 (1)")
	if err := test.Click("选择待添加：分P二"); err != nil {
		t.Fatal(err)
	}
	requireTexts(t, test, "已选 0", "添加已选 (0)")
	checkClean(t, test)
}

// The download-link draft lives in State, so it survives leaving the page.
func TestLinkDraftSurvivesRebuild(t *testing.T) {
	s := NewState()
	s.link.Set("BV1A")
	test := ui.NewTester(func() {
		tokens.UseTheme()
		ui.Dynamic(func() { s.downloadRevision.Get(); s.download() })
	}, 1200, 880)
	test.Frame()
	// The clear button follows the draft, so it shows what the editor is bound to.
	if a, ok := test.AccessByRole(ui.RoleButton, "清空"); !ok || a.Disabled {
		t.Fatalf("clear button not enabled for a draft: %+v", a)
	}
	if err := test.Click("清空"); err != nil {
		t.Fatal(err)
	}
	test.Frame()
	if link := s.link.Get(); link != "" {
		t.Fatalf("clear left the link %q", link)
	}
	if a, ok := test.AccessByRole(ui.RoleButton, "清空"); !ok || !a.Disabled {
		t.Fatalf("clear button still enabled after clear: %+v", a)
	}
	s.link.Set("BV1B")
	test.Frame()
	// An outside write reaches the view: it is bound to the State's signal.
	if a, ok := test.AccessByRole(ui.RoleButton, "清空"); !ok || a.Disabled {
		t.Fatalf("clear button did not follow the State-held draft: %+v", a)
	}
	checkClean(t, test)
}

// TestStagedCardFollowsQueueState pins the 1.0 regression where download cards
// were built once: a card must change with the queue's state, and a progress
// report must move only its own bar.
func TestStagedCardFollowsQueueState(t *testing.T) {
	s := NewState()
	s.stageUpload(model.VListItem{Bvid: "BV1A", Title: "视频甲", Pic: "", Author: "作者", Length: "1:00"})
	test := ui.NewTester(func() { tokens.UseTheme(); s.download() }, 1200, 880)
	test.Frame()
	requireTexts(t, test, "视频甲", "正在解析画质与音频")
	forbidTexts(t, test, "视频下载进度")
	// A request is discrete state: the card is rebuilt and says so.
	s.queue.requested["BV1A"] = true
	s.refreshDownloads()
	requireTexts(t, test, "已排队")
	// The first report adds the progress area.
	s.UpdateDownloadProgress(bilidownload.Progress{Bvid: "BV1A", Phase: "video", Percent: 40})
	requireTexts(t, test, "视频下载进度", "下载视频 40%")
	// A later report moves the bar and its text, and makes nothing.
	before := test.Stats()
	s.UpdateDownloadProgress(bilidownload.Progress{Bvid: "BV1A", Phase: "video", Percent: 80})
	test.Frame()
	after := test.Stats()
	requireTexts(t, test, "下载视频 80%")
	forbidTexts(t, test, "40%")
	if after.Made != before.Made {
		t.Fatalf("a progress report made %d nodes; it must only update bindings", after.Made-before.Made)
	}
	checkClean(t, test)
}

// TestBatchCardFollowsProgress pins the same for batch cards: the status and
// the item's row follow the item's report, phase changes included.
func TestBatchCardFollowsProgress(t *testing.T) {
	s := NewState()
	s.batches.sessions = []*batchSession{{
		ID: 1, Source: batchSource{Title: "批量任务"}, Status: "downloading", Active: true, InFlight: 1,
		Items: []*batchItem{{Task: bilidownload.Task{Bvid: "BV1B", Title: "批量视频"}, Status: "downloading"}},
	}}
	test := ui.NewTester(func() { tokens.UseTheme(); s.download() }, 1200, 880)
	test.Frame()
	requireTexts(t, test, "正在解析地址", "解析地址")
	s.UpdateDownloadProgress(bilidownload.Progress{Bvid: "BV1B", Phase: "video", Percent: 40})
	requireTexts(t, test, "下载视频 40%", "运行中 1 · 休眠 0")
	before := test.Stats()
	s.UpdateDownloadProgress(bilidownload.Progress{Bvid: "BV1B", Phase: "video", Percent: 85})
	test.Frame()
	after := test.Stats()
	requireTexts(t, test, "下载视频 85%")
	if after.Made != before.Made {
		t.Fatalf("a progress report made %d nodes; it must only update bindings", after.Made-before.Made)
	}
	s.UpdateDownloadProgress(bilidownload.Progress{Bvid: "BV1B", Phase: "sleep", SleepTotal: 10, SleepRemaining: 7})
	requireTexts(t, test, "休眠进度", "休眠中 · 7 秒")
	before = test.Stats()
	s.UpdateDownloadProgress(bilidownload.Progress{Bvid: "BV1B", Phase: "sleep", SleepTotal: 10, SleepRemaining: 6})
	test.Frame()
	after = test.Stats()
	requireTexts(t, test, "休眠中 · 6 秒")
	forbidTexts(t, test, "休眠中 · 7 秒")
	if after.Made != before.Made {
		t.Fatalf("the countdown made %d nodes; it must only update bindings", after.Made-before.Made)
	}
	checkClean(t, test)
}

// TestFollowsToolbarFollowsLoad pins the toolbar of the UP 主 page, which keeps
// its text input and is built once per route: entered while the follow list
// loads, its refresh button must stop spinning and its count must update when
// the load ends, without rebuilding the input the user may be typing in.
func TestFollowsToolbarFollowsLoad(t *testing.T) {
	s := NewState()
	s.api = &biliapi.BiliBili{}   // the toolbar's buttons need a service to be enabled
	s.auth.loggedIn = true        // and the page is the one a signed-in account sees
	s.follows.list.Loading = true // the load enter() started is in flight as the page is built
	test := routeTester(s, "/bilibili/up")
	requireTexts(t, test, "我的关注 · 0", "刷新")
	refresh, ok := test.AccessByRole(ui.RoleButton, "刷新")
	if !ok || !refresh.Disabled {
		t.Fatalf("refresh button while the list loads: found=%v disabled=%v", ok, refresh.Disabled)
	}
	if err := test.Click("UP 主 UID 或空间链接"); err != nil {
		t.Fatal(err)
	}
	test.Type("42")
	// The load lands: the list, the count and the button follow the revision.
	s.follows.list.Loading, s.follows.list.Loaded = false, true
	s.follows.list.Data = model.FollowData{Total: 1, List: []model.FollowDataList{{Mid: 42, Uname: "测试UP主"}}}
	s.refreshResources()
	requireTexts(t, test, "我的关注 · 1", "测试UP主")
	if refresh, ok := test.AccessByRole(ui.RoleButton, "刷新"); !ok || refresh.Disabled {
		t.Fatalf("refresh button after the load: found=%v disabled=%v", ok, refresh.Disabled)
	}
	if !test.Focused("UP 主 UID 或空间链接") || s.authorInput.Get() != "42" {
		t.Fatalf("the toolbar's input lost the user's text or focus: focused=%v draft=%q", test.Focused("UP 主 UID 或空间链接"), s.authorInput.Get())
	}
	checkClean(t, test)
}

func TestAuthorAvatarSurvivesUploadsUpdate(t *testing.T) {
	s := NewState()
	s.auth.loggedIn = true
	const face = "https://example.com/avatar.png"
	s.author.info = resource[model.UserInfoData]{
		Loaded: true,
		Data:   model.UserInfoData{Mid: 42, Name: "测试UP主", Face: face},
	}
	img := image.NewRGBA(image.Rect(0, 0, 1, 1))
	red := color.RGBA{R: 220, G: 30, B: 30, A: 255}
	img.SetRGBA(0, 0, red)
	s.images.Add(face).Bitmap.Set(ui.NewBitmap(img))
	test := routeTester(s, "/bilibili/up/42")
	t.Cleanup(test.Close)
	header, ok := test.Find("UP 主信息")
	if !ok {
		t.Fatal("author header is missing")
	}
	x := int(header.X + tokens.BorderWidth + tokens.AuthorDetailPaddingX + tokens.AuthorDetailAvatarSize/2)
	y := int(header.Y + header.H/2)
	if got := test.Image().RGBAAt(x, y); got != red {
		t.Fatalf("cached avatar pixel = %v, want %v", got, red)
	}

	// A mounted image can keep using its bitmap after cache eviction.
	s.images.Delete(face)
	s.author.uploads.Data.List.Vlist = []model.VListItem{{Bvid: "BV1test", Title: "新投稿"}}
	s.refreshResources()
	requireTexts(t, test, "新投稿")
	if got := test.Image().RGBAAt(x, y); got != red {
		t.Fatalf("avatar pixel after uploads update = %v, want %v", got, red)
	}
}

func TestFavoriteResizeKeepsVideoCards(t *testing.T) {
	s := NewState()
	s.auth.loggedIn = true
	s.library.folderID = 1
	s.library.folderDetail.Data.Medias = []model.FavoriteMedias{
		{Type: 2, Bvid: "BV1test", Title: "收藏视频"},
	}
	test := routeTester(s, "/bilibili/favorite")
	t.Cleanup(test.Close)
	requireTexts(t, test, "收藏视频")

	made := test.Stats().Made
	test.Resize(1210, 900)
	if after := test.Stats().Made; after != made {
		t.Fatalf("resizing the library created %d elements", after-made)
	}
	requireTexts(t, test, "收藏视频")
}

func TestBilibiliToolbarTitleStaysPutDuringRefresh(t *testing.T) {
	for _, tc := range []struct {
		route, title string
	}{
		{"/bilibili/up", "我的关注 · 0"},
		{"/bilibili/dynamic", "关注动态"},
		{"/bilibili/play-history", "播放历史"},
	} {
		t.Run(tc.route, func(t *testing.T) {
			s := NewState()
			s.auth.loggedIn = true
			s.follows.list.Loaded = true
			s.dynamic.items.Loaded = true
			s.play.items.Loaded = true
			requests := 0
			s.Configure(&biliapi.BiliBili{}, guiruntime.Runtime{
				Run: func(func() error, func(error)) { requests++ },
			})
			test := routeTester(s, tc.route)
			t.Cleanup(test.Close)
			test.Resize(760, 640)

			findTitle := func() (ui.Rect, bool) {
				pane, _ := test.Find("哔哩哔哩内容")
				for _, node := range test.AccessAll() {
					if node.Name == tc.title && node.Bounds.X >= pane.X && !node.Offscreen {
						return node.Bounds, true
					}
				}

				return ui.Rect{}, false
			}
			title, ok := findTitle()
			if !ok {
				t.Fatalf("missing toolbar title %q", tc.title)
			}
			refresh, ok := test.AccessByRole(ui.RoleButton, "刷新")
			if !ok {
				t.Fatal("missing refresh button")
			}
			refreshID := func() uint64 {
				for _, node := range test.Access().Nodes {
					if node.Role == ui.RoleButton && node.Label == "刷新" {
						return node.ID
					}
				}
				t.Fatal("missing refresh button in accessibility tree")

				return 0
			}
			idleID := refreshID()
			idle := test.Image()
			check := func() {
				t.Helper()
				if got, ok := findTitle(); !ok || got != title {
					t.Fatalf("title bounds changed from %v to %v", title, got)
				}
				img := test.Image()
				for y := int(title.Y); y < int(title.Y+title.H); y++ {
					for x := int(title.X); x < int(title.X+title.W); x++ {
						if img.RGBAAt(x, y) != idle.RGBAAt(x, y) {
							t.Fatalf("title rendering changed at (%d, %d)", x, y)
						}
					}
				}
				if got, ok := test.AccessByRole(ui.RoleButton, "刷新"); !ok || got.Bounds != refresh.Bounds || refreshID() != idleID {
					t.Fatalf("refresh button was rebuilt or moved from %v to %v", refresh.Bounds, got.Bounds)
				}
			}
			if err := test.Click("刷新"); err != nil {
				t.Fatal(err)
			}
			test.Frame()
			if requests != 1 {
				t.Fatalf("refresh scheduled %d requests", requests)
			}
			check()

			s.follows.list.Loading = false
			s.dynamic.items.Loading = false
			s.play.items.Loading = false
			s.refreshResources()
			test.Frame()
			check()
			checkClean(t, test)
		})
	}
}

func TestResizeKeepsBilibiliDownloadAndAuthorViewsMounted(t *testing.T) {
	for _, view := range []string{"download-card", "author-lists"} {
		t.Run(view, func(t *testing.T) {
			s := NewState()
			s.author.lists.Data.ItemsLists.SeasonsList = []model.SeasonsItem{
				{Meta: model.SeasonsItemMeta{SeasonId: 42, Title: "测试合集"}},
			}
			test := ui.NewTester(func() {
				if view == "download-card" {
					s.stagedMediaCard("BV123", "测试视频", "", "作者", "")
				} else {
					s.authorListsView()
				}
			}, 1200, 880)
			t.Cleanup(test.Close)
			test.Frame()
			made := test.Stats().Made
			test.Resize(1201, 880)
			if after := test.Stats().Made; after != made {
				t.Fatalf("resize within the same layout created %d elements", after-made)
			}
			checkClean(t, test)
		})
	}
}

func TestLibraryReusesCardsAcrossRefreshes(t *testing.T) {
	for _, tab := range []string{"favorite", "collection"} {
		t.Run(tab, func(t *testing.T) {
			s := NewState()
			s.auth.loggedIn = true
			s.library.tab = tab
			s.library.folderID = 1
			s.library.collectionID = 1
			s.library.folders.Loaded = true
			s.library.collections.Loaded = true
			add := func(i int) {
				title := "视频" + strconv.Itoa(i)
				bvid := "BV" + strconv.Itoa(i)
				if tab == "favorite" {
					s.library.folderDetail.Data.Medias = append(s.library.folderDetail.Data.Medias, model.FavoriteMedias{ID: i, Type: 2, Bvid: bvid, Title: title})
				} else {
					s.library.collectionDetail.Data.Medias = append(s.library.collectionDetail.Data.Medias, model.CollectionItemMedias{ID: int64(i), Bvid: bvid, Title: title})
				}
			}
			for i := range 50 {
				add(i)
			}
			test := routeTester(s, "/bilibili/"+tab)
			t.Cleanup(test.Close)
			requireTexts(t, test, "视频0")
			before := test.Stats().Made
			for range 3 {
				s.refreshResources()
				test.Frame()
			}
			if made := test.Stats().Made - before; made != 0 {
				t.Fatalf("unrelated refreshes made %d nodes", made)
			}
			add(50)
			s.refreshResources()
			requireTexts(t, test, "视频50", "51 个视频（已加载 51）")
			if made := test.Stats().Made - before; made >= 100 {
				t.Fatalf("one new video made %d nodes", made)
			}
			if err := test.Click("选择视频：视频0"); err != nil {
				t.Fatal(err)
			}
			requireTexts(t, test, "下载已选 (1)")
			checkClean(t, test)
		})
	}
}

func TestProfileTracksOnlyDisplayedAccountState(t *testing.T) {
	s := NewState()
	s.auth.loggedIn = true
	s.auth.account.Name = "测试用户"
	test := routeTester(s, "/bilibili/profile")
	t.Cleanup(test.Close)
	requireTexts(t, test, "测试用户")
	before := test.Stats().Made
	s.refreshResources()
	test.Frame()
	if made := test.Stats().Made - before; made != 0 {
		t.Fatalf("unrelated refresh made %d nodes", made)
	}
	s.auth.loggedIn = false
	s.auth.qrStatus = "等待扫码"
	s.refreshResources()
	requireTexts(t, test, "扫码登录", "等待扫码")
	forbidTexts(t, test, "测试用户")
	checkClean(t, test)
}

func TestLibraryAutoPageAfterFirstLoad(t *testing.T) {
	s := NewState()
	s.auth.loggedIn = true
	s.library.folders.Loaded = true
	s.library.folderID = 12
	s.library.folderDetail.Loading = true
	var pending []func()
	requests := 0
	s.Configure(&biliapi.BiliBili{}, guiruntime.Runtime{
		Run:   func(func() error, func(error)) { requests++ },
		After: func(_ time.Duration, fn func()) func() { pending = append(pending, fn); return func() {} },
	})
	test := routeTester(s, "/bilibili/favorite")
	t.Cleanup(test.Close)
	requireTexts(t, test, "正在加载收藏视频")
	s.library.folderDetail.Loading = false
	s.library.folderDetail.Loaded = true
	s.library.folderDetail.Data = model.FavoriteData{HasMore: true, Medias: []model.FavoriteMedias{{ID: 1, Bvid: "BV1", Type: 2, Title: "首条视频"}}}
	s.library.folderPage = 1
	s.refreshResources()
	requireTexts(t, test, "首条视频")
	for _, fn := range pending {
		fn()
	}
	if requests != 1 || !s.library.folderDetail.Loading {
		t.Fatalf("expected one auto-page request, got %d", requests)
	}
	requireTexts(t, test, "首条视频", "正在加载收藏视频")
}

func TestFeedPaginationKeepsExistingRows(t *testing.T) {
	for _, section := range []string{"dynamic", "play-history"} {
		t.Run(section, func(t *testing.T) {
			s := NewState()
			s.auth.loggedIn = true
			s.dynamic.items.Loaded = true
			s.play.items.Loaded = true
			add := func(i int) {
				id := strconv.Itoa(i)
				s.dynamic.items.Data.Items = append(s.dynamic.items.Data.Items, model.DynamicArchiveItem{Title: "视频" + id, Bvid: "BV" + id})
				s.play.items.Data.List = append(s.play.items.Data.List, model.PlayHistoryItem{Title: "视频" + id, History: model.PlayHistory{Bvid: "BV" + id}})
			}
			for i := range 50 {
				add(i)
			}
			test := routeTester(s, "/bilibili/"+section)
			t.Cleanup(test.Close)
			requireTexts(t, test, "视频0")
			before := test.Stats().Made
			for range 3 {
				s.refreshResources()
				test.Frame()
			}
			if made := test.Stats().Made - before; made != 0 {
				t.Fatalf("unrelated updates made %d nodes", made)
			}
			for i := range 3 {
				s.dynamic.more.Loading, s.play.more.Loading = true, true
				s.refreshResources()
				requireTexts(t, test, "正在加载更多")
				s.dynamic.more.Loading, s.play.more.Loading = false, false
				add(50 + i)
				s.refreshResources()
				requireTexts(t, test, "视频"+strconv.Itoa(50+i))
				if made := test.Stats().Made - before; made >= 100 {
					t.Fatalf("appending one video made %d nodes", made)
				}
				before = test.Stats().Made
			}
			checkClean(t, test)
		})
	}
}

func TestRetainedLibraryDoesNotFollowOtherTab(t *testing.T) {
	s := NewState()
	s.auth.loggedIn = true
	s.library.folderID, s.library.collectionID = 1, 2
	s.library.folders.Loaded, s.library.collections.Loaded = true, true
	for i := range 50 {
		s.library.folderDetail.Data.Medias = append(s.library.folderDetail.Data.Medias, model.FavoriteMedias{ID: i, Type: 2, Bvid: "BV" + strconv.Itoa(i), Title: "收藏" + strconv.Itoa(i)})
		s.library.collectionDetail.Data.Medias = append(s.library.collectionDetail.Data.Medias, model.CollectionItemMedias{ID: int64(i), Bvid: "BVother" + strconv.Itoa(i), Title: "合集" + strconv.Itoa(i)})
	}
	test := routeTester(s, "/bilibili/favorite")
	t.Cleanup(test.Close)
	requireTexts(t, test, "收藏0")
	before := test.Stats().Made
	for _, tab := range []string{"collection", "favorite", "collection", "favorite"} {
		s.Enter("/bilibili/" + tab)
		s.refreshResources()
		test.Frame()
	}
	if made := test.Stats().Made - before; made != 0 {
		t.Fatalf("retained library made %d nodes", made)
	}
	requireTexts(t, test, "收藏0")
	forbidTexts(t, test, "合集0")
}

func TestFeedAutoPageTracksCursorAfterAppend(t *testing.T) {
	for _, section := range []string{"dynamic", "play-history"} {
		t.Run(section, func(t *testing.T) {
			s := NewState()
			s.auth.loggedIn = true
			s.dynamic.items.Loaded, s.dynamic.hasMore, s.dynamic.offset = true, true, "first"
			s.play.items.Loaded, s.play.hasMore, s.play.cursor.Max = true, true, 1
			s.dynamic.items.Data.Items = []model.DynamicArchiveItem{{Bvid: "BV1"}}
			s.play.items.Data.List = []model.PlayHistoryItem{{History: model.PlayHistory{Bvid: "BV1"}}}
			var pending []func()
			requests := 0
			s.Configure(&biliapi.BiliBili{}, guiruntime.Runtime{
				Run:   func(func() error, func(error)) { requests++ },
				After: func(_ time.Duration, fn func()) func() { pending = append(pending, fn); return func() {} },
			})
			test := routeTester(s, "/bilibili/"+section)
			t.Cleanup(test.Close)
			drain := func() {
				timers := pending
				pending = nil
				for _, fn := range timers {
					fn()
				}
				test.Frame()
			}
			drain()
			if requests != 1 {
				t.Fatalf("first cursor requested %d times", requests)
			}
			s.dynamic.more.Loading, s.play.more.Loading = false, false
			s.dynamic.offset, s.play.cursor.Max = "second", 2
			s.dynamic.items.Data.Items = append(s.dynamic.items.Data.Items, model.DynamicArchiveItem{Bvid: "BV2"})
			s.play.items.Data.List = append(s.play.items.Data.List, model.PlayHistoryItem{History: model.PlayHistory{Bvid: "BV2"}})
			s.refreshResources()
			test.Frame()
			drain()
			if requests != 2 {
				t.Fatalf("expected one request per cursor, got %d", requests)
			}
		})
	}
}

func TestLibraryFoldersVisibleWithoutToggle(t *testing.T) {
	for _, tab := range []string{"favorite", "collection"} {
		t.Run(tab, func(t *testing.T) {
			tt := routeTester(NewState(), "/bilibili/"+tab)
			t.Cleanup(tt.Close)
			tt.Resize(760, 680)
			tt.Frame()
			if slices.Contains(tt.Texts(), "目录") {
				t.Fatal("unexpected directory toggle")
			}
			if r, ok := tt.Find("视频库分组"); !ok || r.W <= 0 {
				t.Fatal("missing library folders")
			}
		})
	}
}
