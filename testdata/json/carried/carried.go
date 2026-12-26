// Package carried holds the cases of the hidden values that a queued job and a workflow
// carry.
package carried

import (
	"context"
	"time"

	"go.laravel.com/log"
	"go.laravel.com/queue"
	"go.laravel.com/web"
	"go.laravel.com/workflow"

	"example.com/app/json/cases"
)

// An Import is a job.
type Import struct{}

// Handle runs the job.
func (Import) Handle(context.Context) error { return nil }

// An Onboard is a workflow.
type Onboard struct{}

// Handle runs the workflow.
func (Onboard) Handle(*workflow.Run) error { return nil }

// A Trace is a value.
type Trace struct{ Took time.Duration }

func dispatched(ctx context.Context) (*web.Response, error) {
	_, err := queue.Dispatch(ctx, Import{})

	return nil, err
}

// queued is a case with a queue that stores jobs.
func queued(fails string, run func(r *web.Request) (*web.Response, error)) cases.Case {
	return cases.Case{Fails: fails, At: run, Run: run, Queued: true, Jobs: []any{Import{}}, Workflows: []any{Onboard{}}}
}

// Cases are what the oracle runs.
var Cases = []cases.Case{
	queued("couldn't carry its context", func(r *web.Request) (*web.Response, error) {
		_, err := queue.Dispatch(log.WithHidden(r, "wait", time.Second), Import{}) // want `every dispatch to a worker with the hidden value time\.Duration fails, since encoding/json/v2 can't encode it: use an int64 instead, such as a number of seconds$`

		return nil, err
	}),
	queued("couldn't carry its context", func(r *web.Request) (*web.Response, error) {
		ctx := log.WithHidden(r, "trace", Trace{}) // want `every dispatch to a worker with the hidden value carried\.Trace fails, since encoding/json/v2 can't encode its field Took of type time\.Duration: use an int64 instead, such as a number of seconds$`
		ctx = log.With(ctx, "a", 1)
		_, err := queue.Dispatch(ctx, Import{})

		return nil, err
	}),
	queued("couldn't carry its context", func(r *web.Request) (*web.Response, error) {
		var ctx context.Context = r
		ctx = log.WithHidden(ctx, "stats", map[string]any{"took": time.Second}) // want `this start of a workflow with the hidden value map\[string\]interface \{\} fails, since encoding/json/v2 can't encode its element \["took"\] of type time\.Duration: use an int64 instead, such as a number of seconds$`
		_, err := workflow.Start(ctx, Onboard{})

		return nil, err
	}),
	queued("couldn't carry its context", func(r *web.Request) (*web.Response, error) {
		ctx, cancel := context.WithTimeout(log.WithHidden(r, "wait", time.Second), time.Minute) // want `every start of a workflow with the hidden value time\.Duration fails, since`
		defer cancel()
		_, err := new(workflow.PendingStart).OnQueue("a").StartOnce(ctx, "a", Onboard{})

		return nil, err
	}),
	queued("", func(r *web.Request) (*web.Response, error) {
		ctx := log.WithHidden(r, "wait", 60)
		if _, err := workflow.Start(ctx, Onboard{}); err != nil {
			return nil, err
		}
		_, err := queue.Dispatch(ctx, Import{})

		return nil, err
	}),
	queued("", func(r *web.Request) (*web.Response, error) {
		// The later value of a key replaces the first one, and so does a removal.
		ctx := log.WithHidden(log.WithHidden(r, "wait", time.Second), "wait", 1)
		if _, err := queue.Dispatch(ctx, Import{}); err != nil {
			return nil, err
		}
		_, err := queue.Dispatch(log.WithoutHidden(log.WithHidden(r, "wait", time.Second), "a", "wait"), Import{})

		return nil, err
	}),
	{Jobs: []any{Import{}}, Run: func(r *web.Request) (*web.Response, error) {
		// Nothing stores a value that stays in the process.
		ctx := log.WithHidden(r, "wait", time.Second)
		_, _ = log.Hidden[time.Duration](ctx, "wait")

		return nil, ctx.Err()
	}},
	{Jobs: []any{Import{}}, Run: func(r *web.Request) (*web.Response, error) {
		// The connection sync runs the job at once.
		_, err := queue.OnConnection("sync").Dispatch(log.WithHidden(r, "wait", time.Second), Import{})

		return nil, err
	}},
}
