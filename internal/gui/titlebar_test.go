package gui

import (
	"math"
	"runtime"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestTitleBarNavigation(t *testing.T) {
	for _, width := range []int{760, 1200} {
		s := NewShell()
		test := ui.NewTester(s.view, float32(width), float32(600))
		test.Frame()
		for _, label := range []string{"前往首页", "前往B 站", "前往抖音", "前往YouTube", "打开 GitHub 仓库", "打开设置", "最小化", "最大化", "关闭"} {
			r, ok := test.Find(label)
			if !ok || r.W <= 0 || r.X < 0 || r.X+r.W > float32(width) {
				t.Errorf("width=%d %s: bounds=%+v exists=%v", width, label, r, ok)
			}
		}
		brand, ok := test.Find("应用标识")
		if !ok || math.Abs(float64(brand.X+brand.W/2)-float64(width)/2) > 1 {
			t.Errorf("brand is not centered at width %d: %+v", width, brand)
		}
		nav, _ := test.Find("前往YouTube")
		github, _ := test.Find("打开 GitHub 仓库")
		if nav.X+nav.W > brand.X || github.X < brand.X+brand.W {
			t.Errorf("navigation overlaps brand at width %d", width)
		}
		if err := test.Click("前往B 站"); err != nil {
			t.Fatal(err)
		}
		test.Frame()
		if s.router.Path() != "/bilibili" {
			t.Fatalf("Bilibili navigation: %s", s.router.Path())
		}
		if err := test.Click("前往抖音"); err != nil {
			t.Fatal(err)
		}
		test.Frame()
		if s.router.Path() != "/douyin" {
			t.Fatalf("Douyin navigation: %s", s.router.Path())
		}
		if err := test.Click("前往首页"); err != nil {
			t.Fatal(err)
		}
		test.Frame()
		if s.router.Path() != "/" {
			t.Fatalf("Home navigation: %s", s.router.Path())
		}
	}
}

func TestTitleBarNavigationAtLargeTextScales(t *testing.T) {
	shell := NewShell()
	test := ui.NewTester(shell.view, 1000, 720)
	t.Cleanup(test.Close)
	for _, scale := range []float32{1, 1.5, 2} {
		test.SetPreferences(ui.Preferences{TextScale: scale})
		for _, width := range []float32{760, 1000, 1200, 1500} {
			test.Resize(width, 720)
			nav, navOK := test.Find("前往YouTube")
			brand, brandOK := test.Find("应用标识")
			controls, controlsOK := test.Find("打开 GitHub 仓库")
			if !navOK || !brandOK || !controlsOK || nav.X+nav.W > brand.X || controls.X < brand.X+brand.W {
				t.Fatalf("width %.0f, text scale %.1f: navigation %v, brand %v, controls %v overlap or are missing", width, scale, nav, brand, controls)
			}
		}
	}
}

func TestTitleBarHistoryShortcuts(t *testing.T) {
	s := NewShell()
	tt := ui.NewTester(s.view, 1200, 720)
	t.Cleanup(tt.Close)
	tt.Frame()
	s.router.Push("/douyin")
	s.router.Push("/youtube")
	tt.Frame()
	check := func(mods ui.Modifiers, key ui.Key, want string) {
		t.Helper()
		tt.Key(mods, key)
		tt.Frame()
		if got := s.router.Path(); got != want {
			t.Fatalf("key %v: got %s, want %s", key, got, want)
		}
	}
	check(0, ui.KeyBack, "/douyin")
	check(0, ui.KeyForward, "/youtube")
	check(0, ui.KeyForward, "/youtube")
	if runtime.GOOS == "darwin" {
		check(ui.Super, ui.KeyBracketLeft, "/douyin")
		check(ui.Super, ui.KeyBracketRight, "/youtube")
	} else {
		check(ui.Alt, ui.KeyLeft, "/douyin")
		check(ui.Alt, ui.KeyRight, "/youtube")
	}
}
