package guiruntime

import "time"

// Runtime schedules work outside the view, and delivers completion on the UI
// thread. Dispatch runs fn on the UI thread directly. After's returned
// callback cancels a scheduled timer.
type Runtime struct {
	Run          func(work func() error, done func(error))
	Background   func(work func() error, done func(error))
	Image        func(work func() error, done func(error))
	Dispatch     func(func())
	After        func(time.Duration, func()) func()
	OpenFile     func(string) error
	OpenLocation func(string) error
	// Notify shows a transient toast in the window corner; failed marks it
	// as an error, which stays until the user closes it.
	Notify func(message string, failed bool)
}

// OnComplete publishes state after a job or dispatch changes the caller's model.
// Timers and images publish only where their callbacks change observed data.
func (r Runtime) OnComplete(publish func()) Runtime {
	wrap := func(run func(func() error, func(error))) func(func() error, func(error)) {
		if run == nil {
			return nil
		}

		return func(work func() error, done func(error)) {
			run(work, func(err error) {
				defer publish()
				if done != nil {
					done(err)
				}
			})
		}
	}
	r.Run = wrap(r.Run)
	r.Background = wrap(r.Background)
	if dispatch := r.Dispatch; dispatch != nil {
		r.Dispatch = func(fn func()) { dispatch(func() { defer publish(); fn() }) }
	}

	return r
}
