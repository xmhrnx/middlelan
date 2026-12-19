package toolkit

import (
	"context"

	"github.com/xmhrnx/middlelan/ui/session"
)

// ToolRunner runs one tool job at a time in the background. Starting a new
// job cancels the previous one.
type ToolRunner struct {
	Shell   *session.State
	cancel  context.CancelFunc
	Running bool
	gen     int
}

// Start runs job on a goroutine; done runs on the UI goroutine after it.
func (r *ToolRunner) Start(job func(ctx context.Context)) {
	r.stop()
	ctx, cancel := context.WithCancel(context.Background())
	r.cancel, r.Running = cancel, true
	r.gen++
	gen := r.gen
	go func() {
		defer cancel()
		job(ctx)
		r.Shell.Services.App.Post(func() {
			if r.gen == gen {
				r.Running, r.cancel = false, nil
			}
		})
	}()
}

// stop cancels the running job.
func (r *ToolRunner) stop() {
	if r.cancel != nil {
		r.cancel()
	}
	r.Running, r.cancel = false, nil
}

// Post runs fn on the UI goroutine if the job that calls it is still the
// current one.
func (r *ToolRunner) Post(fn func()) {
	gen := r.gen
	r.Shell.Services.App.Post(func() {
		if r.gen == gen {
			fn()
		}
	})
}
