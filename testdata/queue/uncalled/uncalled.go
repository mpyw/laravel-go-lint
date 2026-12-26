// Package uncalled holds the cases of the optional methods of a workflow. Each
// notes its call.
package uncalled

import (
	"context"
	"errors"

	"go.laravel.com"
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

// These have the options of a workflow that is given in another way.
type (
	Chunk[T any] struct{ Value T }
	Listed       struct{}
	Packaged     struct{}
)

// Handle runs the workflow.
func (Chunk[T]) Handle(*workflow.Run) error { return ErrTried }

// WorkflowOptions names a queue.
func (*Chunk[T]) WorkflowOptions() workflow.Options {
	shared.Call("WorkflowOptions")

	return workflow.Options{Queue: "slow"}
}

// Handle runs the workflow.
func (Listed) Handle(*workflow.Run) error { return ErrTried }

// WorkflowName names the workflow.
func (*Listed) WorkflowName() string {
	shared.Call("WorkflowName")

	return "listed"
}

// Handle runs the workflow.
func (Packaged) Handle(*workflow.Run) error { return ErrTried }

// Failed is told of the failure.
func (*Packaged) Failed(context.Context, error) error {
	shared.Call("Failed")

	return nil
}

// A Case starts a workflow.
type Case struct {
	// Workflow is what laravel.Options.Workflows has.
	Workflow any
	Run      func(ctx context.Context) error
}

// Starts are the cases of the workflows that are started.
var Starts = []Case{
	{Order{}, func(ctx context.Context) error {
		_, err := workflow.Start(ctx, Order{ID: 1}) // want `uncalled\.Order is stored under the name of its type, since its WorkflowName method has a pointer receiver and the workflow is a value: give the method a value receiver$` `uncalled\.Order runs with the default options, since its WorkflowOptions method has a pointer receiver and the workflow is a value: give the method a value receiver` `nothing of its own runs when uncalled\.Order fails for good, since its Failed method has a pointer receiver and the workflow is a value: give the method a value receiver`
		return err
	}},
	{Mixed{}, func(ctx context.Context) error {
		_, err := workflow.StartOnce(ctx, "mixed.1", Mixed{}) // want `nothing of its own runs when uncalled\.Mixed fails for good, since its Failed method has a pointer receiver and the workflow is a value: give the method a value receiver`
		return err
	}},
	{Embedding{}, func(ctx context.Context) error {
		_, err := workflow.OnQueue("high").Start(ctx, Embedding{}) // want `uncalled\.Embedding runs with the default options, since its WorkflowOptions method has a pointer receiver and the workflow is a value: give the WorkflowOptions method of uncalled\.Slow a value receiver$`
		return err
	}},
	{Chunk[int]{}, func(ctx context.Context) error {
		_, err := workflow.OnQueue("high").StartOnce(ctx, "chunks.1", Chunk[int]{}) // want `uncalled\.Chunk\[int\] runs with the default options, since its WorkflowOptions method has a pointer receiver and the workflow is a value: give the method a value receiver`
		return err
	}},
	{shared.Remind{}, func(ctx context.Context) error {
		_, err := workflow.Start(ctx, shared.Remind{}) // want `shared\.Remind runs with the default options, since its WorkflowOptions method has a pointer receiver and the workflow is a value: give the method a value receiver`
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

// A List gives an application a workflow without a start.
type List struct {
	Workflow any
	Options  func() laravel.Options
}

type register func(*laravel.Registrar)

func (r register) Register(app *laravel.Registrar) error {
	r(app)

	return nil
}

func packaged(r register) laravel.Options {
	return laravel.Options{Packages: []laravel.Package{r}}
}

// Lists are the cases of the workflows that are listed.
var Lists = []List{
	{Listed{}, func() laravel.Options {
		return laravel.Options{Workflows: []any{Listed{}}} // want `uncalled\.Listed is stored under the name of its type, since its WorkflowName method has a pointer receiver and the workflow is a value: give the method a value receiver`
	}},
	{Packaged{}, func() laravel.Options { return packaged(func(app *laravel.Registrar) { app.Workflows(Packaged{}) }) }}, // want `nothing of its own runs when uncalled\.Packaged fails for good, since its Failed method has a pointer receiver and the workflow is a value: give the method a value receiver`
	{Kept{}, func() laravel.Options { return laravel.Options{Workflows: []any{Kept{}}} }},
	{&Listed{}, func() laravel.Options { return laravel.Options{Workflows: []any{&Listed{}}} }},
	{&Packaged{}, func() laravel.Options {
		return packaged(func(app *laravel.Registrar) { app.Workflows(&Packaged{}) })
	}},
}
