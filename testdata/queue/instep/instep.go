// Package instep holds the cases of workflow.CurrentStep, which panics for any context but
// that of a step. A run of one with a report fails.
package instep

import (
	"context"
	"sync"

	"go.laravel.com/workflow"
)

// Flow runs one of the Cases.
type Flow struct{ Case int }

// Handle runs the case.
func (f Flow) Handle(run *workflow.Run) error { return Cases[f.Case](run) }

func pay(_ context.Context, _ string) error { return nil }

// Cases are the bodies of the workflow.
var Cases = []func(run *workflow.Run) error{
	func(run *workflow.Run) error {
		return pay(run, workflow.CurrentStep(run).Key) // want `workflow\.CurrentStep needs the ctx that a step's work receives, but ctx isn't one: call it inside the work of run\.Step$`
	},
	func(run *workflow.Run) error {
		return run.Do("pay", func(ctx context.Context) error {
			return pay(ctx, workflow.CurrentStep(run).Key) // want `workflow\.CurrentStep needs the ctx that a step's work receives, but ctx isn't one: call it inside the work of run\.Step(?<hint> \(give it ctx, the context of the step, not the run\))$`
		}, workflow.Tries(1))
	},
	func(run *workflow.Run) error {
		_, err := (*workflow.Run).Step[string](run, "pay", func(step context.Context) (string, error) {
			return workflow.CurrentStep((run)).Key, pay(step, "") // want `workflow\.CurrentStep needs the ctx that a step's work receives, but ctx isn't one: call it inside the work of run\.Step(?<hint> \(give it step, the context of the step, not the run\))$`
		}, workflow.Tries(1))
		return err
	},
	func(run *workflow.Run) error {
		_, err := run.Go("pay", func(context.Context) (string, error) {
			return workflow.CurrentStep(run).Key, nil // want `workflow\.CurrentStep needs the ctx that a step's work receives, but ctx isn't one: call it inside the work of run\.Step$`
		}, workflow.Tries(1)).Wait()
		return err
	},
	func(run *workflow.Run) error {
		return run.Do("pay", func(ctx context.Context) error {
			ctx = context.WithoutCancel(run)
			return pay(ctx, workflow.CurrentStep(run).Key) // want `workflow\.CurrentStep needs the ctx that a step's work receives, but ctx isn't one: call it inside the work of run\.Step$`
		}, workflow.Tries(1))
	},
	func(run *workflow.Run) error {
		return run.Do("pay", func(ctx context.Context) error {
			key := func(ctx context.Context) string {
				return workflow.CurrentStep(run).Key // want `workflow\.CurrentStep needs the ctx that a step's work receives, but ctx isn't one: call it inside the work of run\.Step$`
			}
			return pay(ctx, key(run))
		}, workflow.Tries(1))
	},
	func(run *workflow.Run) error {
		return with(run, func(ctx context.Context) error {
			return pay(ctx, workflow.CurrentStep(run).Key) // want `workflow\.CurrentStep needs the ctx that a step's work receives, but ctx isn't one: call it inside the work of run\.Step$`
		})
	},
	func(run *workflow.Run) error {
		work := with
		return work(run, func(ctx context.Context) error {
			return pay(ctx, workflow.CurrentStep(run).Key) // want `workflow\.CurrentStep needs the ctx that a step's work receives, but ctx isn't one: call it inside the work of run\.Step$`
		})
	},

	func(run *workflow.Run) error {
		var g group
		var key string
		g.Go(func() error {
			key = workflow.CurrentStep(run).Key // want `workflow\.CurrentStep needs the ctx that a step's work receives, but ctx isn't one: call it inside the work of run\.Step$`
			return nil
		})
		return pay(run, key)
	},
	direct,

	func(run *workflow.Run) error {
		return run.Do("pay", func(ctx context.Context) error {
			return pay(ctx, workflow.CurrentStep(ctx).Key)
		})
	},
	func(run *workflow.Run) error {
		return run.Do("pay", func(ctx context.Context) error {
			return pay(ctx, workflow.CurrentStep(context.WithoutCancel(ctx)).Key)
		})
	},
}

func with(ctx context.Context, work func(ctx context.Context) error) error { return work(ctx) }

// Unsure has a context that may be of a step.
func Unsure(ctx context.Context) string { return workflow.CurrentStep(ctx).Key }

// A group runs functions, as that of golang.org/x/sync/errgroup does.
type group struct{}

// Go runs work.
func (group) Go(work func() error) { _ = work() }

// Waiting asks the run in a goroutine, whose panic would end the process.
func Waiting(run *workflow.Run) {
	var wg sync.WaitGroup
	wg.Go(func() {
		_ = workflow.CurrentStep(run).Key // want `workflow\.CurrentStep needs the ctx that a step's work receives, but ctx isn't one: call it inside the work of run\.Step$`
	})
	wg.Wait()
}

// direct is a case too.
func direct(run *workflow.Run) error {
	return pay(run, workflow.CurrentStep(run).Key) // want `workflow\.CurrentStep needs the ctx that a step's work receives, but ctx isn't one: call it inside the work of run\.Step$`
}
