package settings

import (
	"errors"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/kamiertop/videodown/internal/gui/tokens"
)

// waitFor runs frames until cond holds; the probe answers on its own goroutine
// and posts its result, which the next frame applies.
func waitFor(t *testing.T, test *ui.Tester, cond func() bool, what string) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		test.Frame()
		if cond() {
			return
		}
		// Virtual frames can run back-to-back without scheduling the probe.
		runtime.Gosched()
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
	t.Cleanup(test.Close)
	test.Frame()
	// The probe starts on its own goroutine, so wait for it to be asked rather
	// than expect it within the first frame.
	waitFor(t, test, func() bool { return calls.Load() == 1 }, "the card did not probe as it was made")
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
// meanwhile, rather than flash a placeholder, then its own answer.
func TestFFmpegStatusRebuiltCardKeepsLastAnswer(t *testing.T) {
	state := NewState()
	release := make(chan struct{})
	var releaseOnce sync.Once
	releaseProbe := func() { releaseOnce.Do(func() { close(release) }) }
	t.Cleanup(releaseProbe)
	var calls atomic.Int32
	const first, second = "ffmpeg version 7.1", "ffmpeg version 8.0"
	services := Services{SettingsAvailable: true, CheckFFmpeg: func(_ string) (FFmpegStatus, error) {
		version := first
		if calls.Add(1) > 1 {
			<-release
			version = second
		}

		return FFmpegStatus{Path: "/usr/bin/ffmpeg", Version: version}, nil
	}}
	revision := ui.NewSignal(0)
	test := ui.NewTester(func() {
		tokens.UseTheme()
		ui.Dynamic(func() { revision.Get(); state.ffmpegStatusCard(services) })
	}, 700, 300)
	t.Cleanup(test.Close)
	waitFor(t, test, func() bool { return test.HasText(first) && calls.Load() == 1 }, "first probe not shown")

	// A save rebuilds the form. The probe the new card starts waits for its
	// answer (it blocks on release); the probe begins on its own goroutine, so
	// wait until it has been asked, then the card must still show the last
	// answer and no placeholder.
	revision.Set(1)
	waitFor(t, test, func() bool { return calls.Load() == 2 }, "the rebuilt card did not probe again")
	if !test.HasText("已就绪") || !test.HasText(first) || test.HasText(second) || test.HasText("检测中") {
		t.Fatalf("rebuilt card shows %v; want the last answer while probing", test.Texts())
	}

	// Once it lands, the rebuilt card shows its own answer.
	releaseProbe()
	waitFor(t, test, func() bool { return test.HasText(second) && !test.HasText(first) }, "answer after the rebuild not shown")
}
