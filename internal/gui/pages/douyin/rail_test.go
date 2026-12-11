package douyin

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/kamiertop/videodown/internal/gui/tokens"
)

// TestRailShowsEveryEntry pins the platform layout's left rail: every
// navigation entry, and the account entry at its foot, shows in full at an
// ordinary window size. A rail that is a zero-height grid cell keeps only its
// padding and drops the scrolling menu, leaving the heading and the account.
func TestRailShowsEveryEntry(t *testing.T) {
	const w, h = 1000.0, 700.0
	s := NewState()
	tester := ui.NewTester(func() {
		tokens.UseTheme()
		s.Layout(func() string { return "/douyin/download" }, func(string) {}, func() {})
	}, w, h)
	tester.Frame()
	for _, label := range []string{"抖音下载", "抖音用户", "抖音动态", "抖音收藏 / 合集", "抖音播放历史", "抖音下载历史", "抖音账号"} {
		r, ok := tester.Find(label)
		if !ok || r.W < 1 || r.H < 1 {
			t.Errorf("%s does not show: %v, %v", label, r, ok)
			continue
		}
		if r.X < 0 || r.Y < 0 || r.X+r.W > w || r.Y+r.H > h {
			t.Errorf("%s shows at %v, outside the %vx%v window", label, r, w, h)
		}
	}
}
