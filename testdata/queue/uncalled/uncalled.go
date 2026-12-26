// Package uncalled holds the cases of the optional methods of a workflow that only its
// pointer has. Each notes its call.
package uncalled

import (
	"context"
	"errors"

	"go.laravel.com/workflow"

	"example.com/app/queue/shared"
)

// ErrTried is what a workflow returns, so that its Failed method runs.
var ErrTried = errors.New("the run fails")

// An Order has each method on its pointer.
type Order struct{ ID int64 }

// Handle runs the workflow.
func (Order) Handle(*workflow.Run) error { return ErrTried }

// WorkflowName names the workflow.
func (*Order) WorkflowName() string {
	shared.Call("WorkflowName")

	return "orders"
}

// WorkflowOptions names a queue.
func (*Order) WorkflowOptions() workflow.Options {
	shared.Call("WorkflowOptions")

	return workflow.Options{Queue: "slow"}
}

// Failed is told of the failure.
func (*Order) Failed(context.Context, error) error {
	shared.Call("Failed")

	return nil
}

// A Kept has each on a value.
type Kept struct{ ID int64 }

// Handle runs the workflow, and has an output.
func (Kept) Handle(*workflow.Run) (int, error) { return 0, ErrTried }

// WorkflowName names the workflow.
func (Kept) WorkflowName() string {
	shared.Call("WorkflowName")

	return "kept"
}

// WorkflowOptions names a queue.
func (Kept) WorkflowOptions() workflow.Options {
	shared.Call("WorkflowOptions")

	return workflow.Options{Queue: "slow"}
}

// Failed is told of the failure.
func (Kept) Failed(context.Context, error) error {
	shared.Call("Failed")

	return nil
}

// A Mixed has one on a value, and one on its pointer.
type Mixed struct{}

// Handle runs the workflow, and has an output.
func (Mixed) Handle(*workflow.Run) (int, error) { return 0, ErrTried }

// WorkflowName names the workflow.
func (Mixed) WorkflowName() string {
	shared.Call("WorkflowName")

	return "mixed"
}

// Failed is told of the failure.
func (*Mixed) Failed(context.Context, error) error {
	shared.Call("Failed")

	return nil
}

// Slow is embedded for its options, which only its pointer has.
type Slow struct{}

// WorkflowOptions names a queue.
func (*Slow) WorkflowOptions() workflow.Options {
	shared.Call("WorkflowOptions")

	return workflow.Options{Queue: "slow"}
}

// An Embedding gets its options from a value, and a Linking from a pointer.
type (
	Embedding struct{ Slow }
	Linking   struct{ *Slow }
)

// Handle runs the workflow.
func (Embedding) Handle(*workflow.Run) error { return ErrTried }

// Handle runs the workflow.
func (Linking) Handle(*workflow.Run) error { return ErrTried }

// A Renamed has methods with other signatures on its pointer, and one that reflect doesn't
// list.
type Renamed struct{}

// Handle runs the workflow.
func (Renamed) Handle(*workflow.Run) error { return nil }

// WorkflowName has a type parameter.
func (*Renamed) WorkflowName[T any]() string { return "renamed" }

// WorkflowOptions returns something else.
func (*Renamed) WorkflowOptions() []string { return nil }

// Failed takes no context.
func (*Renamed) Failed(error) error { return nil }

// A Chunk is generic.
type Chunk[T any] struct{ Value T }

// Handle runs the workflow.
func (Chunk[T]) Handle(*workflow.Run) error { return ErrTried }

// WorkflowOptions names a queue.
func (*Chunk[T]) WorkflowOptions() workflow.Options {
	shared.Call("WorkflowOptions")

	return workflow.Options{Queue: "slow"}
}

// A Case starts a workflow.
type Case struct {
	// Workflow is what laravel.Options.Workflows has.
	Workflow any
	Run      func(ctx context.Context) error
}

// Starts are the cases of the workflows that are started. Each of those with a report
// fails on an application that doesn't know the workflow, and none that lists it boots.
var Starts = []Case{
	{Order{}, func(ctx context.Context) error {
		_, err := workflow.Start(ctx, Order{ID: 1}) // want `every start of uncalled\.Order fails, since its WorkflowName method has a pointer receiver and the workflow is a value: give the method a value receiver$` `every start of uncalled\.Order fails, since its WorkflowOptions method has a pointer receiver and the workflow is a value: give the method a value receiver` `every start of uncalled\.Order fails, since its Failed method has a pointer receiver and the workflow is a value: give the method a value receiver`
		return err
	}},
	{Mixed{}, func(ctx context.Context) error {
		_, err := workflow.StartOnce(ctx, "mixed.1", Mixed{}) // want `every start of uncalled\.Mixed fails, since its Failed method has a pointer receiver and the workflow is a value: give the method a value receiver`
		return err
	}},
	{Embedding{}, func(ctx context.Context) error {
		_, err := workflow.OnQueue("high").Start(ctx, Embedding{}) // want `every start of uncalled\.Embedding fails, since its WorkflowOptions method has a pointer receiver and the workflow is a value: give the WorkflowOptions method of uncalled\.Slow a value receiver$`
		return err
	}},
	{Chunk[int]{}, func(ctx context.Context) error {
		_, err := workflow.OnQueue("high").StartOnce(ctx, "chunks.1", Chunk[int]{}) // want `every start of uncalled\.Chunk\[int\] fails, since its WorkflowOptions method has a pointer receiver and the workflow is a value: give the method a value receiver`
		return err
	}},
	{shared.Remind{}, func(ctx context.Context) error {
		_, err := workflow.Start(ctx, shared.Remind{}) // want `every start of shared\.Remind fails, since its WorkflowOptions method has a pointer receiver and the workflow is a value: give the method a value receiver`
		return err
	}},
	{Renamed{}, func(ctx context.Context) error {
		_, err := workflow.Start(ctx, Renamed{}) // want `every start of uncalled\.Renamed fails, since its Failed method has a pointer receiver and the workflow is a value: declare it as Failed\(ctx context\.Context, err error\) error, with a value receiver$` `every start of uncalled\.Renamed fails, since its WorkflowOptions method has a pointer receiver and the workflow is a value: declare it as WorkflowOptions\(\) workflow\.Options, with a value receiver$`
		return err
	}},

	// The framework calls the methods of these.
	{Kept{}, func(ctx context.Context) error {
		_, err := workflow.Start(ctx, Kept{ID: 1})
		return err
	}},
	{Linking{}, func(ctx context.Context) error {
		_, err := workflow.Start(ctx, Linking{})
		return err
	}},
	{&Order{}, func(ctx context.Context) error {
		_, err := workflow.Start(ctx, &Order{ID: 1})
		return err
	}},
	{&Kept{}, func(ctx context.Context) error {
		_, err := workflow.Start(ctx, &Kept{ID: 1})
		return err
	}},
	{&Mixed{}, func(ctx context.Context) error {
		_, err := workflow.Start(ctx, &Mixed{})
		return err
	}},
}
