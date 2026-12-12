package bilibili

import (
	"testing"

	"github.com/egoist/mygo/ui"

	biliapi "github.com/kamiertop/videodown/bilibili/api"
	"github.com/kamiertop/videodown/bilibili/model"
	"github.com/kamiertop/videodown/internal/gui/guiruntime"
	"github.com/kamiertop/videodown/internal/gui/tokens"
)

// TestFollowCardOpensAuthorDetail pins the regression where the fixed-toolbar
// branch intercepted /bilibili/up/{mid} and re-rendered the follows list:
// clicking a card must leave the list and show the author page.
func TestFollowCardOpensAuthorDetail(t *testing.T) {
	s := NewState()
	s.auth.loggedIn = true
	s.follows.list.Loaded = true
	s.follows.list.Data = model.FollowData{Total: 1, List: []model.FollowDataList{
		{Mid: 42, Uname: "测试UP主", Sign: "签名"},
	}}
	s.started = true
	requests := 0
	s.Configure(&biliapi.BiliBili{}, guiruntime.Runtime{
		Run: func(func() error, func(error)) { requests++ },
	})
	path := ui.NewSignal("/bilibili/up")
	render := func() {
		tokens.UseTheme()
		ui.Watch(path.Get, func(route, _ string) { s.Enter(route) })
		s.Layout(path.Get, path.Set, func() {
			ui.DynamicOn(path.Get, func(route string) { s.Form(route, path.Set, func() {}) })
		})
	}
	test := ui.NewTester(render, 1200, 880)
	test.Frame()
	if !test.HasText("我的关注") {
		t.Fatal("follows list missing")
	}
	if err := test.Click("进入测试UP主的主页"); err != nil {
		t.Fatal(err)
	}
	test.Frame()
	if path.Get() != "/bilibili/up/42" {
		t.Fatalf("card did not navigate, path=%q", path.Get())
	}
	if requests != 1 || !s.author.info.Loading {
		t.Fatalf("author entry scheduled %d requests, loading = %v", requests, s.author.info.Loading)
	}
	if writes := test.OwnedWrites(); len(writes) != 0 {
		t.Fatalf("signals written during view construction: %v", writes)
	}
	// 资料未加载时应显示 UP 主页的加载态，而不是回到关注列表。
	if !test.HasText("正在加载 UP 主视频") {
		t.Fatal("author detail route not rendered")
	}
	if test.HasText("我的关注 · 1") {
		t.Fatal("follows list re-rendered on the detail route")
	}
	// 资料加载完成后渲染详情页。
	s.author.info.Loaded = true
	s.author.info.Data = model.UserInfoData{Mid: 42, Name: "测试UP主"}
	s.refreshResources()
	test.Frame()
	if !test.HasText("返回") || !test.HasText("投稿") {
		t.Fatal("author detail page missing after profile load")
	}
}

func TestArchivePaginationIgnoresSupersededResults(t *testing.T) {
	s := NewState()
	var pending []func()
	s.Configure(&biliapi.BiliBili{}, guiruntime.Runtime{Run: func(work func() error, done func(error)) {
		pending = append(pending, func() { done(work()) })
	}})
	r := &s.author.seasonVideos
	request := func(page int, id string) {
		loadArchivePage(s, r, &s.author.seasonPage, page, page > 1, func() (model.SeasonsArchivesData, error) {
			return model.SeasonsArchivesData{Archives: []model.SeasonsArchivesItem{{Bvid: id}}}, nil
		}, func(data *model.SeasonsArchivesData) *[]model.SeasonsArchivesItem { return &data.Archives })
	}
	request(1, "old")
	pending[0]()
	request(2, "stale")
	request(1, "new")
	if r.Loaded || len(r.Data.Archives) != 0 || s.author.seasonPage != 0 {
		t.Fatal("switching archives kept old rows")
	}
	pending[2]()
	pending[1]()
	request(2, "next")
	pending[3]()
	rows := r.Data.Archives
	if len(rows) != 2 || rows[0].Bvid != "new" || rows[1].Bvid != "next" || s.author.seasonPage != 2 {
		t.Fatalf("unexpected archive page %d: %+v", s.author.seasonPage, rows)
	}
}
