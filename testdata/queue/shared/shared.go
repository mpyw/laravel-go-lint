// Package shared declares jobs and workflows that the fixtures of the queue area
// dispatch and start from another package.
package shared

import (
	"context"
	"time"

	"go.laravel.com/queue"
	"go.laravel.com/workflow"
)

// Called are the names of the optional methods that the framework called, in
// order.
var Called []string

// Call notes that the framework called the method called name.
func Call(name string) { Called = append(Called, name) }

// A Podcast's Handle has a pointer receiver.
type Podcast struct{ ID int64 }

// Handle runs the job.
func (*Podcast) Handle(context.Context) error { return nil }

// An Import's JobOptions has a pointer receiver.
type Import struct{ ID int64 }

// Handle runs the job.
func (Import) Handle(context.Context) error { return nil }

// JobOptions gives the job five tries.
func (*Import) JobOptions() queue.Options {
	Call("JobOptions")

	return queue.Options{Tries: 5}
}

// A Sync's UniqueID has a pointer receiver.
type Sync struct{ ID string }

// Handle runs the job.
func (Sync) Handle(context.Context) error { return nil }

// JobOptions makes the job unique.
func (Sync) JobOptions() queue.Options {
	Call("JobOptions")

	return queue.Options{Unique: true}
}

// UniqueID tells the jobs apart.
func (s *Sync) UniqueID() string {
	Call("UniqueID")

	return s.ID
}

// An Approve is a workflow whose Handle has a pointer receiver.
type Approve struct{ ID int64 }

// Handle runs the workflow.
func (*Approve) Handle(*workflow.Run) error { return nil }

// A Remind is a workflow whose WorkflowOptions has a pointer receiver.
type Remind struct{ ID int64 }

// Handle runs the workflow.
func (Remind) Handle(*workflow.Run) error { return nil }

// WorkflowOptions names a queue.
func (*Remind) WorkflowOptions() workflow.Options {
	Call("WorkflowOptions")

	return workflow.Options{Queue: "slow"}
}

// Both is a job that is unique and debounced, as only this package shows.
type Both struct{}

// Handle runs the job.
func (Both) Handle(context.Context) error { return nil }

// JobOptions asks for both.
func (Both) JobOptions() queue.Options {
	return queue.Options{Unique: true, DebounceFor: time.Minute}
}

// A Waiting releases itself, as only this package shows.
type Waiting struct{}

// Handle runs the job.
func (Waiting) Handle(context.Context) error { return queue.Release(time.Minute) }

// Hold is a middleware that releases each job.
func Hold(context.Context, func(context.Context) error) error { return queue.Release(time.Minute) }

// Options are those of a job of another package.
var Options = queue.Options{Tries: 3}

// A Tuned is embedded for its options, whose signature isn't the framework's.
type Tuned struct{}

// JobOptions gives the job five tries.
func (Tuned) JobOptions(context.Context) queue.Options { return queue.Options{Tries: 5} }

// A Title is embedded for the name that it gives a workflow.
type Title struct{}

// WorkflowName names the workflow.
func (Title) WorkflowName() string { return "orders.shared" }

// Jobs and Workflows are lists that an application gets from this package.
var (
	Jobs      = []any{Podcast{}, &Podcast{}}
	Workflows = []any{Approve{}, &Approve{}}
)
