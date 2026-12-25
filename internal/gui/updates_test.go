package gui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/kamiertop/videodown/internal/updater"
)

func TestUpdateDialogDismissRestoresPointerNavigation(t *testing.T) {
	shell := NewShell()
	tester := ui.NewTester(shell.view, 1200, 880)
	tester.Frame()

	shell.updateResult = updater.Result{Available: true, LatestVersion: "v1.0.0", ReleaseNotes: "## 更新内容\n\n- **下载改进**"}
	shell.updateSignal().Set(true)
	tester.Advance(300 * time.Millisecond)

	if _, ok := tester.Find("更新内容"); !ok {
		t.Fatal("release notes heading is missing")
	}

	later, ok := tester.Find("稍后再说")
	if !ok {
		t.Fatal("update dialog is missing")
	}
	tester.ClickAt(later.Center())
	tester.Frame()
	if shell.updateSignal().Get() {
		t.Fatal("update dialog ignored the pointer click")
	}

	entry, ok := tester.Find("进入YouTube")
	if !ok {
		t.Fatal("home navigation is missing")
	}
	tester.ClickAt(entry.Center())
	tester.Advance(300 * time.Millisecond)
	if path := shell.router.Path(); path != "/youtube/download" && path != "/youtube" {
		t.Fatalf("home navigation ignored the pointer click, path = %q", path)
	}
}
