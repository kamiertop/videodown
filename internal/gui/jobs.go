package gui

import (
	"context"
	"sync"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"

	"github.com/kamiertop/videodown/internal/gui/guiruntime"
	"github.com/kamiertop/videodown/internal/mediafile"
)

type backgroundJob struct {
	win  *mygo.Window
	work func() error
	done func(error)
}

// Preserve submission order for API calls, especially QR polls and logout.
// Images use a separate bounded pool so covers do not delay auth polling.
type backgroundJobs struct {
	ctx     context.Context
	cancel  context.CancelFunc
	wait    sync.WaitGroup
	mu      sync.Mutex
	queue   []backgroundJob
	running bool
	images  chan struct{}
}

func (j *backgroundJobs) enqueue(job backgroundJob) {
	j.wait.Add(1)
	j.mu.Lock()
	j.queue = append(j.queue, job)
	start := !j.running
	j.running = true
	j.mu.Unlock()
	if start {
		go j.drain()
	}
}

func (j *backgroundJobs) drain() {
	for {
		j.mu.Lock()
		if len(j.queue) == 0 {
			j.running = false
			j.mu.Unlock()

			return
		}
		job := j.queue[0]
		j.queue[0] = backgroundJob{}
		j.queue = j.queue[1:]
		j.mu.Unlock()
		j.execute(job)
	}
}

func (j *backgroundJobs) execute(job backgroundJob) {
	defer j.wait.Done()
	if j.ctx.Err() != nil || job.win.IsDestroyed() {
		return
	}
	err := job.work()
	if job.done != nil {
		j.post(job.win, func() { job.done(err) })
	}
}

func (j *backgroundJobs) post(win *mygo.Window, fn func()) {
	if win == nil || win.IsDestroyed() || j.ctx.Err() != nil {
		return
	}
	win.Update(func() {
		if j.ctx.Err() == nil && !win.IsDestroyed() {
			fn()
		}
	})
}

func (s *Shell) pageRuntime() guiruntime.Runtime {
	return guiruntime.Runtime{
		OpenFile:     mediafile.OpenLocalFile,
		OpenLocation: mediafile.OpenDownloadLocation,
		Notify:       func(message string, failed bool) { s.notify(message, failed) },
		Run: func(work func() error, done func(error)) {
			win := s.win
			if win == nil || win.IsDestroyed() || s.jobs.ctx.Err() != nil {
				return
			}
			s.jobs.enqueue(backgroundJob{win, work, done})
		},
		Background: func(work func() error, done func(error)) {
			win := s.win
			if win == nil || win.IsDestroyed() || s.jobs.ctx.Err() != nil {
				return
			}
			s.jobs.wait.Add(1)
			go s.jobs.execute(backgroundJob{win, work, done})
		},
		Image: func(work func() error, done func(error)) {
			win := s.win
			if win == nil || win.IsDestroyed() || s.jobs.ctx.Err() != nil {
				return
			}
			s.jobs.wait.Add(1)
			go func() {
				select {
				case s.jobs.images <- struct{}{}:
				case <-s.jobs.ctx.Done():
					s.jobs.wait.Done()
					return
				}
				defer func() { <-s.jobs.images }()
				s.jobs.execute(backgroundJob{win, work, done})
			}()
		},
		Dispatch: func(fn func()) {
			s.jobs.post(s.win, fn)
		},
		After: func(delay time.Duration, fn func()) func() {
			win := s.win
			var canceled atomic.Bool
			timer := time.AfterFunc(delay, func() {
				s.jobs.post(win, func() {
					if !canceled.Load() {
						fn()
					}
				})
			})

			return func() {
				canceled.Store(true)
				timer.Stop()
			}
		},
	}
}

// Let a save finish before closing the store, even when a system quit
// bypasses the UI's settings-busy check.
func (s *Shell) runSaveJob(work func() error, done func(error)) {
	s.jobs.wait.Add(1)
	s.runJob(func() error {
		defer s.jobs.wait.Done()
		return work()
	}, done)
}

func (s *Shell) stopJobs() {
	s.pages.Bilibili.Stop()
	s.pages.Douyin.Stop()
	s.pages.YouTube.Stop()
	s.jobs.cancel()
}

// Wait drains native jobs after App.Run, before the shared store is closed.
func (s *Shell) Wait() { s.stopJobs(); s.jobs.wait.Wait() }
