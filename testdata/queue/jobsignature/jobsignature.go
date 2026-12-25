// Package jobsignature holds the cases of the optional methods of a job that have another
// signature than the framework's. Each notes its call.
package jobsignature

import (
	"context"
	"time"

	"go.laravel.com/queue"
	"go.laravel.com/workflow"

	"example.com/app/queue/shared"
)

// Jobs are the jobs that the oracle dispatches.
func Jobs() []any {
	return []any{
		Retried{}, Loose{}, &Linked{}, Fallible{}, Crossed{}, Filled{}, Debounced{}, Slow{}, Optioned{}, Kept{}, &Kept{},
	}
}

// Retried reads its options from a context.
type Retried struct{}

// Handle runs the job.
func (Retried) Handle(context.Context) error { return nil }

// JobOptions gives the job five tries.
func (Retried) JobOptions(context.Context) queue.Options { // want `the queue never calls the JobOptions method of jobsignature\.Retried, since it has another signature, so the job gets the default options, such as a single try: declare it as JobOptions\(\) queue\.Options$`
	shared.Call("JobOptions")

	return queue.Options{Tries: 5}
}

// Loose gives a pointer, and has a pointer receiver.
type Loose struct{}

// Handle runs the job.
func (Loose) Handle(context.Context) error { return nil }

// JobOptions gives the job five tries.
func (*Loose) JobOptions() *queue.Options { // want `the queue never calls the JobOptions method of jobsignature\.Loose, since it has another signature, so the job gets the default options, such as a single try: declare it as JobOptions\(\) queue\.Options, with a value receiver$`
	shared.Call("JobOptions")

	return &queue.Options{Tries: 5}
}

// Linked is a pointer, whose methods may have pointer receivers.
type Linked struct{}

// Handle runs the job.
func (*Linked) Handle(context.Context) error { return nil }

// JobOptions gives the job five tries.
func (*Linked) JobOptions() []queue.Options { // want `the queue never calls the JobOptions method of jobsignature\.Linked, since it has another signature, so the job gets the default options, such as a single try: declare it as JobOptions\(\) queue\.Options$`
	shared.Call("JobOptions")

	return nil
}

// Tried is embedded for its options.
type Tried struct{}

// JobOptions gives the job five tries.
func (Tried) JobOptions() (queue.Options, error) { // want `the queue never calls the JobOptions method of jobsignature\.Fallible, since it has another signature, so the job gets the default options, such as a single try: declare the JobOptions method of jobsignature\.Tried as JobOptions\(\) queue\.Options$`
	shared.Call("JobOptions")

	return queue.Options{Tries: 5}, nil
}

// Fallible and Flaky have the options of Tried, whose method has one report.
type (
	Fallible struct{ Tried }
	Flaky    struct{ Tried }
)

// Handle runs the job.
func (Fallible) Handle(context.Context) error { return nil }

// Handle runs the job.
func (Flaky) Handle(context.Context) error { return nil }

// Crossed has the options of a workflow.
type Crossed struct{}

// Handle runs the job.
func (Crossed) Handle(context.Context) error { return nil }

// JobOptions names a queue.
func (Crossed) JobOptions() workflow.Options { // want `the queue never calls the JobOptions method of jobsignature\.Crossed, since it has another signature, so the job gets the default options, such as a single try: declare it as JobOptions\(\) queue\.Options$`
	shared.Call("JobOptions")

	return workflow.Options{Queue: "slow"}
}

// Filled fills in the options.
type Filled struct{}

// Handle runs the job.
func (Filled) Handle(context.Context) error { return nil }

// JobOptions gives the job five tries.
func (Filled) JobOptions(options *queue.Options) { // want `the queue never calls the JobOptions method of jobsignature\.Filled, since it has another signature, so the job gets the default options, such as a single try: declare it as JobOptions\(\) queue\.Options$`
	shared.Call("JobOptions")
	options.Tries = 5
}

// Debounced has an ID that is a number.
type Debounced struct{ ID int64 }

// Handle runs the job.
func (Debounced) Handle(context.Context) error { return nil }

// JobOptions debounces the job.
func (Debounced) JobOptions() queue.Options {
	shared.Call("JobOptions")

	return queue.Options{DebounceFor: time.Minute}
}

// DebounceID tells the jobs apart.
func (j Debounced) DebounceID() int64 { // want `the queue never calls the DebounceID method of jobsignature\.Debounced, since it has another signature, so a debounced job gives way to the next one with any values: declare it as DebounceID\(\) string$`
	shared.Call("DebounceID")

	return j.ID
}

// Slow has options that aren't a literal.
type Slow struct{ ID string }

// Handle runs the job.
func (Slow) Handle(context.Context) error { return nil }

// JobOptions debounces the job.
func (Slow) JobOptions() queue.Options {
	shared.Call("JobOptions")
	options := queue.Options{}
	options.DebounceFor = time.Minute

	return options
}

// DebounceID tells the jobs apart.
func (j *Slow) DebounceID(context.Context) string { // want `the queue never calls the DebounceID method of jobsignature\.Slow, since it has another signature, so a debounced job gives way to the next one with any values: declare it as DebounceID\(\) string, with a value receiver$`
	shared.Call("DebounceID")

	return j.ID
}

// Tuned is what an Optioned gets its options from.
type Tuned interface {
	JobOptions(ctx context.Context) queue.Options // want `the queue never calls the JobOptions method of jobsignature\.Optioned, since it has another signature, so the job gets the default options, such as a single try: declare JobOptions\(\) queue\.Options on jobsignature\.Optioned$`
}

// Optioned embeds an interface.
type Optioned struct {
	Tuned `json:"tuned"`
}

// Handle runs the job.
func (Optioned) Handle(context.Context) error { return nil }

// Boxed is generic.
type Boxed[T any] struct{ Value T }

// Handle runs the job.
func (Boxed[T]) Handle(context.Context) error { return nil }

// JobOptions gives the job five tries.
func (Boxed[T]) JobOptions(context.Context) queue.Options { // want `the queue never calls the JobOptions method of jobsignature\.Boxed\[T\], since it has another signature, so the job gets the default options, such as a single try: declare it as JobOptions\(\) queue\.Options$`
	return queue.Options{Tries: 5}
}

// Kept has the framework's signatures.
type Kept struct{ ID string }

// Handle runs the job.
func (Kept) Handle(context.Context) error { return nil }

// JobOptions debounces the job.
func (Kept) JobOptions() queue.Options {
	shared.Call("JobOptions")

	return queue.Options{DebounceFor: time.Minute}
}

// DebounceID tells the jobs apart.
func (j Kept) DebounceID() string {
	shared.Call("DebounceID")

	return j.ID
}
