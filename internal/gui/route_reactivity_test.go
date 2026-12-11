package gui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestDesktopRoutesBuildWithoutSignalWarnings(t *testing.T) {
	shell := NewShell()
	tester := ui.NewTester(shell.view, 1200, 880)
	for _, path := range []string{
		"/", "/douyin/download", "/douyin/profile", "/douyin/user", "/douyin/user/example",
		"/douyin/dynamic", "/douyin/favorite", "/douyin/favorite/folder/example", "/douyin/favorite/collection/example",
		"/douyin/play-history", "/douyin/history", "/bilibili/download", "/bilibili/profile",
		"/bilibili/up", "/bilibili/up/42", "/bilibili/dynamic", "/bilibili/favorite", "/bilibili/collection",
		"/bilibili/play-history", "/bilibili/history", "/youtube/download", "/youtube/profile",
		"/youtube/playlist", "/youtube/history", "/settings", "/settings/download", "/settings/filename",
		"/settings/bilibili", "/settings/ffmpeg", "/settings/about",
	} {
		shell.router.Push(path)
		tester.Advance(300 * time.Millisecond)
		if reads := tester.Untracked(); len(reads) != 0 {
			t.Fatalf("%s has untracked reads: %v", path, reads)
		}
		if writes := tester.OwnedWrites(); len(writes) != 0 {
			t.Fatalf("%s writes signals during view construction: %v", path, writes)
		}
		// A watch whose first run reads no signal never runs again.
		if static := tester.StaticEffects(); len(static) != 0 {
			t.Fatalf("%s makes watches that read no signal: %v", path, static)
		}
	}
}
