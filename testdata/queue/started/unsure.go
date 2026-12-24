package started

import (
	"context"

	"go.laravel.com/queue"
	"go.laravel.com/workflow"
)

// A Runner is what a workflow is.
type Runner interface {
	Handle(run *workflow.Run) error
}

// An Engine has a method with the name of one of the framework's.
type Engine struct{}

// Start takes anything.
func (Engine) Start(context.Context, any) {}

func next() (context.Context, any) { return context.Background(), Pointed{} }

func generic[T any](ctx context.Context, value T) {
	_, _ = workflow.Start(ctx, value)
	_, _ = workflow.Start(ctx, Box[T]{})
}

// Unsure are calls that may start a workflow that can run, or that start none. The
// framework fails on most of them.
func Unsure(ctx context.Context, value any, runner Runner, workflows *workflow.Workflows) {
	_, _ = workflow.Start(ctx, value)
	_, _ = workflow.Start(ctx, runner)
	_, _ = workflow.Start(ctx, any(Pointed{}))
	_, _ = workflow.Start(ctx, nil)
	_, _ = workflow.Start(next())
	generic(ctx, 1)

	start := workflow.Start
	_, _ = start(ctx, Pointed{})
	Engine{}.Start(ctx, Pointed{})

	// A test saves a run that it advances itself.
	_, _ = workflows.Save(ctx, Pointed{})

	// The queue is given these, and another analyzer reports them.
	_, _ = queue.Dispatch(ctx, Onboard{})
	_, _ = queue.Dispatch(ctx, Pointed{})
	_, _ = queue.Dispatch(ctx, Job{})
}
