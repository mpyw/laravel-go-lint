// Package started holds the cases of the values that are started as workflows.
package started

import (
	"context"
	"time"

	"go.laravel.com/workflow"

	"example.com/app/queue/shared"
)

// An Onboard can run.
type Onboard struct{ UserID int64 }

// Handle runs the workflow.
func (Onboard) Handle(*workflow.Run) error { return nil }

// A Count can too, and has an output.
type Count struct{}

// Handle runs the workflow.
func (Count) Handle(*workflow.Run) (int, error) { return 1, nil }

// A Pointed can't: only its pointer has a Handle method.
type Pointed struct{ ID int64 }

// Handle runs the workflow.
func (*Pointed) Handle(*workflow.Run) error { return nil }

// WorkflowOptions names a queue. It has no report of its own, since a value of the
// type is no workflow.
func (*Pointed) WorkflowOptions() workflow.Options { return workflow.Options{Queue: "slow"} }

// A Counted has an output, and a Handle method on its pointer too.
type Counted struct{}

// Handle runs the workflow.
func (*Counted) Handle(*workflow.Run) (int, error) { return 1, nil }

// A Holder gets its Handle method from a value that it embeds.
type Holder struct{ Pointed }

// A Box is generic.
type Box[T any] struct{ Value T }

// Handle runs the workflow.
func (*Box[T]) Handle(*workflow.Run) error { return nil }

// The Handle methods of these have another signature.
type (
	Bare   struct{}
	Remote struct{}
	Job    struct{}
)

// Handle takes no run.
func (Bare) Handle() error { return nil }

// Handle takes no run, and has a pointer receiver.
func (*Remote) Handle() error { return nil }

// Handle is that of a job.
func (Job) Handle(context.Context) error { return nil }

// A User has no Handle method.
type User struct{ ID int64 }

// A Terse has a Failed method that the framework can't call, and an Undone has one
// on its pointer.
type (
	Terse  struct{}
	Undone struct{}
)

// Handle runs the workflow.
func (Terse) Handle(*workflow.Run) error { return nil }

// Failed takes no context.
func (Terse) Failed(error) error { return nil }

// Handle runs the workflow.
func (Undone) Handle(*workflow.Run) error { return nil }

// Failed takes no context.
func (*Undone) Failed(error) error { return nil }

// A Case starts a workflow.
type Case struct {
	// Known is what laravel.Options.Workflows has, in a case without a report.
	Known []any
	// Bad is the value that can't run as a workflow, in a case with a report.
	Bad any
	Run func(ctx context.Context) error
}

// Starts are the cases of the functions that start a workflow.
var Starts = []Case{
	{nil, Pointed{}, func(ctx context.Context) error {
		_, err := workflow.Start(ctx, Pointed{ID: 1}) // want `every start of started\.Pointed fails, since its Handle method has a pointer receiver and the workflow is a value: give the method a value receiver$`
		return err
	}},
	{nil, shared.Approve{}, func(ctx context.Context) error {
		approve := shared.Approve{ID: 1}
		_, err := workflow.Start(ctx, approve) // want `every start of shared\.Approve fails, since its Handle method has a pointer receiver .*`
		return err
	}},
	{nil, Counted{}, func(ctx context.Context) error {
		_, err := workflow.StartOnce(ctx, "counts.1", Counted{}) // want `every start of started\.Counted fails, since its Handle method has a pointer receiver .*`
		return err
	}},
	{nil, Holder{}, func(ctx context.Context) error {
		_, err := workflow.OnQueue("slow").Start(ctx, Holder{}) // want `every start of started\.Holder fails, since its Handle method has a pointer receiver and the workflow is a value: give the Handle method of started\.Pointed a value receiver$`
		return err
	}},
	{nil, Box[int]{}, func(ctx context.Context) error {
		_, err := workflow.Delay(time.Hour).StartOnce(ctx, "boxes.1", Box[int]{}) // want `every start of started\.Box\[int\] fails, since its Handle method has a pointer receiver .*`
		return err
	}},
	{nil, Pointed{}, func(ctx context.Context) error {
		_, err := (*workflow.PendingStart).Start(workflow.OnQueue("slow"), ctx, Pointed{}) // want `every start of started\.Pointed fails, since its Handle method has a pointer receiver .*`
		return err
	}},

	// These have a method called Handle, and not the one that a workflow has.
	{nil, Bare{}, func(ctx context.Context) error {
		_, err := workflow.Start(ctx, Bare{}) // want `every start of started\.Bare fails, since its Handle method has the wrong signature: declare it as Handle\(run \*workflow\.Run\) error$`
		return err
	}},
	{nil, Job{}, func(ctx context.Context) error {
		_, err := workflow.Start(ctx, Job{}) // want `every start of started\.Job fails, since it is a job: dispatch it with queue\.Dispatch$`
		return err
	}},

	// These have none.
	{nil, Remote{}, func(ctx context.Context) error {
		_, err := workflow.Start(ctx, Remote{}) // want `every start of started\.Remote fails, since it isn't a workflow: give it a method Handle\(run \*workflow\.Run\) error`
		return err
	}},
	{nil, &User{}, func(ctx context.Context) error {
		_, err := workflow.Start(ctx, &User{ID: 1}) // want `every start of \*started\.User fails, since it isn't a workflow: .*`
		return err
	}},
	{nil, []Onboard{}, func(ctx context.Context) error {
		_, err := workflow.Start(ctx, []Onboard{{UserID: 1}}) // want `every start of \[\]started\.Onboard fails, since it isn't a workflow: .*`
		return err
	}},

	{nil, Terse{}, func(ctx context.Context) error {
		_, err := workflow.Start(ctx, Terse{}) // want `every start of started\.Terse fails, since its Failed method has the wrong signature: declare it as Failed\(ctx context\.Context, err error\) error$`
		return err
	}},
	{nil, Undone{}, func(ctx context.Context) error {
		_, err := workflow.Start(ctx, Undone{}) // want `every start of started\.Undone fails, since its Failed method has a pointer receiver and the workflow is a value: declare it as Failed\(ctx context\.Context, err error\) error, with a value receiver$`
		return err
	}},

	// The framework runs these.
	{[]any{Onboard{}}, nil, func(ctx context.Context) error {
		_, err := workflow.Start(ctx, Onboard{UserID: 1})
		return err
	}},
	{[]any{&Onboard{}}, nil, func(ctx context.Context) error {
		_, err := workflow.StartOnce(ctx, "users.1", &Onboard{UserID: 1})
		return err
	}},
	{[]any{&Pointed{}}, nil, func(ctx context.Context) error {
		_, err := workflow.OnQueue("slow").Start(ctx, &Pointed{ID: 1})
		return err
	}},
	{[]any{Count{}}, nil, func(ctx context.Context) error {
		_, err := workflow.OnQueue("slow").StartOnce(ctx, "counts.1", Count{})
		return err
	}},
}
