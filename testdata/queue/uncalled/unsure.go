package uncalled

import (
	"context"

	"go.laravel.com"
	"go.laravel.com/queue"
	"go.laravel.com/workflow"
)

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

// Unsure starts workflows that have their report elsewhere, or none.
func Unsure(ctx context.Context) {
	// Starts has the reports of this type.
	_, _ = workflow.Start(ctx, Order{ID: 2})

	_ = laravel.Options{Workflows: All} // want `the method uncalled\.Unused\.WorkflowName has a pointer receiver, so workflows would ignore it: use a value receiver, or register a \*uncalled\.Unused instead$`

	// An application of its own knows this one, which Starts has a start of, and
	// another one knows the value.
	_ = laravel.Options{Workflows: []any{&Kept{}}}
	_ = laravel.Options{Workflows: []any{Kept{}}}
	_, _ = queue.Dispatch(ctx, Send{})
	generic[int](ctx)
}
