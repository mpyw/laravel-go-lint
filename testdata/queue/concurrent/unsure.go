package concurrent

import (
	"context"

	"go.laravel.com/workflow"

	"example.com/app/queue/shared"
)

// The sleeps below fail each run too, but the analyzer doesn't know the name of the
// workflow, or doesn't see that the task is outstanding.

// Computed has a name that isn't a constant.
type Computed struct{ ID string }

// WorkflowName names the workflow.
func (w Computed) WorkflowName() string { return "orders." + w.ID }

// Handle runs the workflow.
func (Computed) Handle(run *workflow.Run) error {
	run.Go("count", count)

	return run.Sleep(0)
}

// Result has it in a result with a name.
type Result struct{}

// WorkflowName names the workflow.
func (Result) WorkflowName() (name string) { return }

// Handle runs the workflow.
func (Result) Handle(run *workflow.Run) error {
	run.Go("count", count)

	return run.Sleep(0)
}

// Panicking has none.
type Panicking struct{}

// WorkflowName names the workflow.
func (Panicking) WorkflowName() string { panic("no name") }

// Handle runs the workflow.
func (Panicking) Handle(run *workflow.Run) error {
	run.Go("count", count)

	return run.Sleep(0)
}

// Half has a name only as a pointer.
type Half struct{}

// WorkflowName names the workflow.
func (*Half) WorkflowName() string { return "orders.half" }

// Handle runs the workflow.
func (Half) Handle(run *workflow.Run) error {
	run.Go("count", count)

	return run.Sleep(0)
}

// Embedding has the name that another package gives.
type Embedding struct{ shared.Title }

// Handle runs the workflow.
func (Embedding) Handle(run *workflow.Run) error {
	run.Go("count", count)

	return run.Sleep(0)
}

// Base gives its Handle to a type that embeds it, which has another name.
type Base struct{}

// Handle runs the workflow.
func (Base) Handle(run *workflow.Run) error {
	run.Go("count", count)

	return run.Sleep(0)
}

// Based is the workflow.
type Based struct{ *Base }

// Generic has its type argument in its name.
type Generic[T any] struct{ Value T }

// Handle runs the workflow.
func (Generic[T]) Handle(run *workflow.Run) error {
	run.Go("count", count)

	return run.Sleep(0)
}

// helped may run in any workflow.
func helped(run *workflow.Run) error {
	run.Go("count", count)

	return run.Sleep(0)
}

// Helped has a method beside its Handle, which another workflow may call.
type Helped struct{}

// Handle runs the workflow.
func (w Helped) Handle(run *workflow.Run) error { return w.rest(run) }

func (Helped) rest(run *workflow.Run) error {
	run.Go("count", count)

	return run.Sleep(0)
}

// Handle is a function.
func Handle(run *workflow.Run) error { return helped(run) }

// A Send is a job.
type Send struct{ run *workflow.Run }

// Handle runs the job.
func (s Send) Handle(context.Context) error {
	run := s.run
	run.Go("count", count)

	return run.Sleep(0)
}

// Odd starts and ends in ways that aren't read.
type Odd struct{ task *workflow.Task[int] }

// Handle runs the workflow.
func (w Odd) Handle(run *workflow.Run) error {
	// The run has another name.
	{
		again := run
		run.Go("a", count)
		_ = again.Sleep(0)
	}
	// The task is in a field, or beside another value.
	{
		w.task = run.Go("b", count)
		_ = run.Sleep(0)
	}
	{
		task, n := run.Go("c", count), 1
		_ = run.Sleep(0)
		_, _ = task, n
	}
	// The run is an argument, or in a field.
	{
		(*workflow.Run).Go(run, "d", count)
		_ = run.Sleep(0)
	}
	{
		s := Send{run}
		s.run.Go("e", count)
		_ = s.run.Sleep(0)
	}
	// The option gives no name.
	{
		run.Go("f", count)
		_ = run.Sleep(0, workflow.Named(""))
	}
	// They run at another time.
	{
		run.Go("g", count)
		defer run.Sleep(0)
		go run.NewToken[string]()
	}
	// Any other expression starts no task.
	{
		_ = <-make(chan int)
		_ = run.Sleep(0)
	}

	return nil
}
