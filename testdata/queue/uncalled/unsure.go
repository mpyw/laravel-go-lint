package uncalled

import (
	"context"

	"go.laravel.com"
	"go.laravel.com/queue"
	"go.laravel.com/workflow"
)

// A Renamed has methods with the names of a workflow's, and other signatures.
// Nothing calls them, but a value receiver would stop the boot, or change nothing.
type Renamed struct{}

// Handle runs the workflow.
func (Renamed) Handle(*workflow.Run) error { return nil }

// WorkflowName has a type parameter.
func (*Renamed) WorkflowName[T any]() string { return "renamed" }

// WorkflowOptions returns something else.
func (*Renamed) WorkflowOptions() queue.Options { return queue.Options{} }

// Failed takes no context.
func (*Renamed) Failed(error) error { return nil }

// An Unused is given to nothing.
type Unused struct{}

// Handle runs the workflow.
func (Unused) Handle(*workflow.Run) error { return nil }

// WorkflowName names the workflow.
func (*Unused) WorkflowName() string { return "unused" }

// All is a list that laravel.Options.Workflows may be given.
var All = []any{Unused{}}

// A Send is a job, whose Failed method is another analyzer's to report.
type Send struct{}

// Handle runs the job.
func (Send) Handle(context.Context) error { return nil }

// Failed is told of the failure.
func (*Send) Failed(context.Context, error) error { return nil }

func generic[T any](ctx context.Context) {
	_, _ = workflow.Start(ctx, Chunk[T]{})
}

// Unsure are the workflows that have no report, although the framework calls none
// of their methods with a pointer receiver.
func Unsure(ctx context.Context) {
	_, _ = workflow.Start(ctx, Renamed{})

	// Starts has the reports of this type.
	_, _ = workflow.Start(ctx, Order{ID: 2})

	_ = laravel.Options{Workflows: All}

	// An application of its own knows this one, which Starts has a start of. Lists has
	// one that knows the value.
	_ = laravel.Options{Workflows: []any{&Kept{}}}
	_ = laravel.Options{Jobs: []any{Unused{}, Send{}}}
	_, _ = queue.Dispatch(ctx, Send{})
	generic[int](ctx)
}
