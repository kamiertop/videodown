package settings

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/kamiertop/videodown/internal/gui/tokens"
)

// waitFor runs frames until cond holds; the probe answers on its own goroutine
// and posts its result, which the next frame applies.
func waitFor(t *testing.T, test *ui.Tester, cond func() bool, what string) {
	t.Helper()
	for range 500 {
		test.Frame()
		if cond() {
			return
		}
	}
	t.Fatalf("%s: %v", what, test.Texts())
}

// TestFFmpegStatusFollowsProbe covers the status card as an async value: it
// probes off the main thread as it is made, "重新检测" asks again, a failure
// shows its error with a retry, and a new path is probed and shown.
func TestFFmpegStatusFollowsProbe(t *testing.T) {
	state := NewState()
	var calls atomic.Int32
	var fail atomic.Bool
	services := Services{SettingsAvailable: true, CheckFFmpeg: func(custom string) (FFmpegStatus, error) {
		calls.Add(1)
		if fail.Load() {
			return FFmpegStatus{}, errors.New("exec: ffmpeg: not found")
		}
		if custom == "" {
			custom = "/usr/bin/ffmpeg"
		}

		return FFmpegStatus{Path: custom, Version: "ffmpeg version 7.1"}, nil
	}}
	test := ui.NewTester(func() { tokens.UseTheme(); state.ffmpegStatusCard(services) }, 700, 300)
	test.Frame()
	if calls.Load() == 0 {
		t.Fatalf("the card did not probe as it was made: %v", test.Texts())
	}
	// The answer lands from the probe's goroutine on a later frame.
	waitFor(t, test, func() bool { return test.HasText("已就绪") && test.HasText("/usr/bin/ffmpeg") }, "probe result not shown")
	if !test.HasText("ffmpeg version 7.1") {
		t.Fatalf("version missing: %v", test.Texts())
	}

	// A refresh that fails replaces the card with the error and a retry.
	fail.Store(true)
	if err := test.Click("重新检测"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, test, func() bool { return test.HasText("未检测到") && test.HasText("exec: ffmpeg: not found") }, "failure not shown")
	if test.HasText("已就绪") {
		t.Fatalf("stale success still shown: %v", test.Texts())
	}

	// The retry probes again; meanwhile the card shows what it last found,
	// then the recovered status.
	fail.Store(false)
	if err := test.Click("重新检测"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, test, func() bool { return calls.Load() == 3 }, "the retry did not probe")
	waitFor(t, test, func() bool { return test.HasText("已就绪") && !test.HasText("未检测到") }, "retry did not recover")

	// A new path is probed; the answer before stays until the next one lands.
	state.FFmpegPath().Set("/opt/ffmpeg/bin/ffmpeg")
	waitFor(t, test, func() bool { return calls.Load() == 4 }, "a new path was not probed")
	waitFor(t, test, func() bool { return test.HasText("/opt/ffmpeg/bin/ffmpeg") }, "the new path's answer was not shown")
	if writes := test.OwnedWrites(); len(writes) != 0 {
		t.Fatalf("signals written during view construction: %v", writes)
	}
}

// TestFFmpegStatusRebuiltCardKeepsLastAnswer covers the settings form being
// rebuilt by a save: the new card probes again and shows the last answer
// meanwhile, rather than flash a placeholder.
func TestFFmpegStatusRebuiltCardKeepsLastAnswer(t *testing.T) {
	state := NewState()
	release := make(chan struct{})
	var releaseOnce sync.Once
	releaseProbe := func() { releaseOnce.Do(func() { close(release) }) }
	t.Cleanup(releaseProbe)
	var calls atomic.Int32
	services := Services{SettingsAvailable: true, CheckFFmpeg: func(_ string) (FFmpegStatus, error) {
		if calls.Add(1) > 1 {
			<-release
		}

		return FFmpegStatus{Path: "/usr/bin/ffmpeg", Version: "ffmpeg version 7.1"}, nil
	}}
	revision := ui.NewSignal(0)
	test := ui.NewTester(func() {
		tokens.UseTheme()
		ui.Dynamic(func() { revision.Get(); state.ffmpegStatusCard(services) })
	}, 700, 300)
	waitFor(t, test, func() bool { return test.HasText("已就绪") && calls.Load() == 1 }, "first probe not shown")

	// A save rebuilds the form; the probe it starts waits for its answer.
	revision.Set(1)
	test.Frame()
	if calls.Load() != 2 || !test.HasText("已就绪") || test.HasText("检测中") {
		t.Fatalf("rebuilt card probed %d times and shows %v; want the last answer while probing", calls.Load(), test.Texts())
	}
	releaseProbe()
	waitFor(t, test, func() bool { return test.HasText("ffmpeg version 7.1") }, "answer after the rebuild not shown")
}
