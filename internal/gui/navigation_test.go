package gui

import (
	"fmt"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/kamiertop/videodown/internal/gui/navigation"
)

func TestShellNavigationAndInput(t *testing.T) {
	s := NewShell()
	test := ui.NewTester(s.view, 1200, 880)
	test.Frame()
	test.Advance(300 * time.Millisecond)
	click := func(label string) {
		t.Helper()
		if err := test.Click(label); err != nil {
			t.Fatal(err)
		}
		test.Frame()
		test.Advance(300 * time.Millisecond)
	}
	click("进入BiliBili")
	if s.router.Path() != "/bilibili/profile" || !test.HasText("扫码登录") {
		t.Fatal("platform entry must open account page")
	}
	click("视频下载")
	click("BiliBili视频链接")
	test.Type("https://www.bilibili.com/video/example")
	test.Frame()
	test.Advance(300 * time.Millisecond)
	click("收藏夹")
	if s.router.Path() != "/bilibili/favorite" {
		t.Fatalf("section route: %s", s.router.Path())
	}
	click("抖音")
	if s.router.Path() != "/douyin" {
		t.Fatalf("top navigation route: %s", s.router.Path())
	}
	click("抖音视频链接")
	test.Type("https://www.douyin.com/video/example")
	test.Frame()
	if got := s.pages.Douyin.Link().Get(); got != "https://www.douyin.com/video/example" {
		t.Fatalf("douyin input not retained: %q", got)
	}
	click("前往B 站")
	if got := s.pages.Bilibili.Link().Get(); got != "https://www.bilibili.com/video/example" {
		t.Fatalf("link lost after switching platform: %q", got)
	}
	click("后退")
	if s.router.Path() != "/douyin" {
		t.Fatalf("back: %s", s.router.Path())
	}
	click("前进")
	if s.router.Path() != "/bilibili" {
		t.Fatalf("forward: %s", s.router.Path())
	}
	click("打开设置")
	if !test.HasText("窗口关闭行为") {
		t.Fatal("settings page missing")
	}
	click("关于")
	if s.router.Path() != "/settings/about" {
		t.Fatalf("settings route: %s", s.router.Path())
	}
}

func TestShellAllRoutesAndSizes(t *testing.T) {
	s := NewShell()
	test := ui.NewTester(s.view, 1200, 880)
	for _, size := range [][2]int{{1200, 880}, {760, 600}} {
		test.Resize(float32(size[0]), float32(size[1]))
		for _, p := range navigation.All() {
			paths := []string{p.Path()}
			for _, section := range p.Sections() {
				if section.ID != "" {
					paths = append(paths, p.Path()+"/"+section.ID)
				}
			}
			for _, path := range paths {
				s.router.Push(path)
				test.Frame()
				test.Advance(300 * time.Millisecond)
				test.Frame()
				if path == p.Path() && p.ID == "douyin" {
					for _, label := range []string{"抖音下载", "抖音用户", "抖音动态", "抖音收藏 / 合集", "抖音播放历史", "抖音下载历史", "抖音账号"} {
						bounds, ok := test.Find(label)
						if !ok || bounds.W < 60 || bounds.W > 88 {
							t.Fatalf("douyin menu %s at %v: %+v", label, size, bounds)
						}
					}
					if size[0] == 1200 {
						file, err := os.Create(filepath.Join(os.TempDir(), p.ID+"-navigation.png"))
						if err != nil {
							t.Fatal(err)
						}
						err = png.Encode(file, test.Image())
						file.Close()
						if err != nil {
							t.Fatal(err)
						}
					}
				}
				if p.ID == "bilibili" && path == "/bilibili/favorite" {
					f, err := os.Create(filepath.Join(os.TempDir(), fmt.Sprintf("bilibili-native-%d.png", size[0])))
					if err != nil {
						t.Fatal(err)
					}
					err = png.Encode(f, test.Image())
					f.Close()
					if err != nil {
						t.Fatal(err)
					}
				}
				if test.HasText("页面不存在：" + path) {
					t.Fatalf("missing route: %s", path)
				}
				if _, ok := navigation.ByPath(path); !ok {
					t.Fatalf("unresolved route: %s", path)
				}
			}
		}
	}
	s.router.Push("/")
	test.Resize(float32(1200), float32(880))
	test.Frame()
	test.Advance(300 * time.Millisecond)
	f, err := os.Create(filepath.Join(os.TempDir(), "shell-home.png"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, test.Image()); err != nil {
		t.Fatal(err)
	}
	s.router.Push("/settings")
	test.Resize(float32(760), float32(600))
	test.Frame()
	test.Advance(300 * time.Millisecond)
	narrow, err := os.Create(filepath.Join(os.TempDir(), "shell-settings.png"))
	if err != nil {
		t.Fatal(err)
	}
	defer narrow.Close()
	if err := png.Encode(narrow, test.Image()); err != nil {
		t.Fatal(err)
	}
}

func TestSettingsFormState(t *testing.T) {
	s := NewShell()
	s.router.Push("/settings/filename")
	test := ui.NewTester(s.view, 1200, 880)
	test.Frame()
	if err := test.Click("{author}"); err != nil {
		t.Fatal(err)
	}
	test.Frame()
	if !test.HasText("示例视频 - 作者.mp4") {
		t.Fatal("filename preview did not update")
	}
	s.router.Push("/settings/download")
	test.Frame()
	test.Advance(300 * time.Millisecond)
	if err := test.Click("一键下载全部时自动跳过已下载内容开关"); err != nil {
		t.Fatal(err)
	}
	test.Frame()

	s.router.Push("/settings/filename")
	test.Frame()
	test.Advance(300 * time.Millisecond)
	if !test.HasText("示例视频 - 作者.mp4") {
		t.Fatal("settings draft lost after switching page")
	}
	s.router.Push("/settings")
	test.Frame()
	test.Advance(300 * time.Millisecond)
	if err := test.Click("light - 浅色模式"); err != nil {
		t.Fatal(err)
	}
	test.Frame()
	if err := test.Click("dark - 深色模式"); err != nil {
		t.Fatal(err)
	}
	test.Frame()
	test.Advance(300 * time.Millisecond)
	if s.pages.Settings.Mode != 2 {
		t.Fatalf("theme did not change: %d", s.pages.Settings.Mode)
	}
}

func TestBilibiliSectionSwitchKeepsContentInPlace(t *testing.T) {
	shell := NewShell()
	test := ui.NewTester(shell.view, 1200, 880)
	t.Cleanup(test.Close)
	shell.router.Push("/bilibili/download")
	test.Advance(300 * time.Millisecond)

	for _, size := range []ui.Size{{Width: 760, Height: 600}, {Width: 1200, Height: 880}} {
		test.Resize(size.Width, size.Height)
		rail, railFound := test.Find("哔哩哔哩导航")
		pane, paneFound := test.Find("哔哩哔哩内容")
		if !railFound || !paneFound || pane.X != rail.X+rail.W {
			t.Fatalf("navigation and content must be adjacent at %v: %v, %v", size, rail, pane)
		}
		for _, section := range []struct{ button, path, panel string }{
			{"播放历史", "/bilibili/play-history", "播放历史工具栏"},
			{"收藏夹", "/bilibili/favorite", "我的视频库"},
			{"合集", "/bilibili/collection", "我的视频库"},
			{"关注动态", "/bilibili/dynamic", "动态工具栏"},
			{"UP 主", "/bilibili/up", "UP 主工具栏"},
		} {
			if err := test.Click(section.button); err != nil {
				t.Fatal(err)
			}
			test.Frame()
			if path := shell.router.Path(); path != section.path {
				t.Fatalf("%v: clicked %q, got %s", size, section.button, path)
			}
			if test.Animating() {
				t.Fatalf("%s animated after an internal section switch", section.path)
			}
			panel, ok := test.Find(section.panel)
			if !ok || panel.X < pane.X || panel.X+panel.W > pane.X+pane.W {
				t.Fatalf("%s panel %v is outside content pane %v", section.path, panel, pane)
			}
			test.Advance(200 * time.Millisecond)
			if after, ok := test.Find(section.panel); !ok || after != panel {
				t.Fatalf("%s panel moved from %v to %v", section.path, panel, after)
			}
			if after, ok := test.Find("哔哩哔哩导航"); !ok || after != rail {
				t.Fatalf("%s sidebar moved from %v to %v", section.path, rail, after)
			}
			if after, ok := test.Find("哔哩哔哩内容"); !ok || after != pane {
				t.Fatalf("%s content pane moved from %v to %v", section.path, pane, after)
			}
		}
	}
}

func TestDouyinAndYouTubeSectionNavigationKeepsSidebar(t *testing.T) {
	for _, platform := range []struct {
		root, rail, initial string
		pages               []struct{ path, button, pane string }
	}{
		{"/douyin", "抖音导航", "抖音下载", []struct{ path, button, pane string }{
			{"user", "抖音用户", "抖音内容"},
			{"dynamic", "抖音动态", "抖音内容"},
			{"download", "抖音下载", "抖音内容"},
		}},
		{"/youtube", "YouTube 导航", "YouTube下载", []struct{ path, button, pane string }{
			{"history", "YouTube下载历史", "YouTube 下载历史页面"},
			{"playlist", "YouTube播放列表", "YouTube 功能区域"},
			{"download", "YouTube下载", "YouTube 功能区域"},
		}},
	} {
		t.Run(platform.root, func(t *testing.T) {
			shell := NewShell()
			test := ui.NewTester(shell.view, 760, 600)
			t.Cleanup(test.Close)
			shell.router.Push(platform.root)
			test.Advance(300 * time.Millisecond)
			rail, ok := test.Find(platform.rail)
			if !ok {
				t.Fatal("missing sidebar")
			}
			background := func(label string) color.RGBA {
				t.Helper()
				rect, ok := test.Find(label)
				if !ok {
					t.Fatalf("missing button %q", label)
				}

				return test.Image().RGBAAt(int(rect.X+10), int(rect.Y+10))
			}
			selected := background(platform.initial)
			idle := background(platform.pages[0].button)
			if selected == idle {
				t.Fatal("selected and idle buttons have the same background")
			}
			previous := platform.initial
			for _, page := range platform.pages {
				if err := test.Click(page.button); err != nil {
					t.Fatal(err)
				}
				test.MoveTo(ui.Point{X: 350, Y: 40})
				test.Frame()
				if path := shell.router.Path(); path != platform.root+"/"+page.path {
					t.Fatalf("clicked %q, got %q", page.button, path)
				}
				if test.Animating() {
					t.Fatalf("%s starts a page transition", page.path)
				}
				pane, ok := test.Find(page.pane)
				if !ok || pane.X != rail.X+rail.W {
					t.Fatalf("%s starts at %v, sidebar ends at %v", page.path, pane.X, rail.X+rail.W)
				}
				if after, ok := test.Find(platform.rail); !ok || after != rail {
					t.Fatalf("sidebar shifted from %v to %v", rail, after)
				}
				if got := background(page.button); got != selected {
					t.Fatalf("%q background = %v, want selected color %v", page.button, got, selected)
				}
				if got := background(previous); got != idle {
					t.Fatalf("%q background = %v, want idle color %v", previous, got, idle)
				}
				previous = page.button
			}
		})
	}
}

func TestSettingsNavigationAndResponsiveForm(t *testing.T) {
	shell := NewShell()
	test := ui.NewTester(shell.view, 1200, 1000)
	t.Cleanup(test.Close)
	shell.router.Push("/settings")
	test.Advance(300 * time.Millisecond)
	background := func(label string) color.RGBA {
		t.Helper()
		r, ok := test.Find(label)
		if !ok {
			t.Fatalf("missing settings section %q", label)
		}

		return test.Image().RGBAAt(int(r.X+25), int(r.Y+8))
	}
	active, inactive := background("通用"), background("下载")
	if active == inactive {
		t.Fatal("settings highlights are indistinguishable")
	}
	if err := test.Click("下载"); err != nil {
		t.Fatal(err)
	}
	test.MoveTo(ui.Point{X: 650, Y: 42})
	test.Advance(300 * time.Millisecond)
	if shell.router.Path() != "/settings/download" || background("通用") != inactive || background("下载") != active {
		t.Fatal("settings highlight did not follow the download route")
	}

	shell.router.Push("/settings/filename")
	test.Advance(300 * time.Millisecond)
	if err := test.Click("文件名模板"); err != nil {
		t.Fatal(err)
	}
	test.Frame()
	editorID := func() uint64 {
		t.Helper()
		for _, node := range test.Access().Nodes {
			if node.Label == "文件名模板" {
				return node.ID
			}
		}
		t.Fatal("missing filename editor")

		return 0
	}
	editor := editorID()
	test.Resize(760, 1000)
	if editorID() != editor || !test.Focused("文件名模板") {
		t.Fatal("settings form was replaced or lost focus at the compact breakpoint")
	}
}
