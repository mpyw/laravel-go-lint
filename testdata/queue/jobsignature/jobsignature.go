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

// Retried reads its options from a context.
type Retried struct{}

// Handle runs the job.
func (Retried) Handle(context.Context) error { return nil }

// JobOptions gives the job five tries.
func (Retried) JobOptions(context.Context) queue.Options {
	shared.Call("JobOptions")

	return queue.Options{Tries: 5}
}

// Loose gives a pointer, and has a pointer receiver.
type Loose struct{}

// Handle runs the job.
func (Loose) Handle(context.Context) error { return nil }

// JobOptions gives the job five tries.
func (*Loose) JobOptions() *queue.Options {
	shared.Call("JobOptions")

	return &queue.Options{Tries: 5}
}

// Linked is a pointer, whose methods may have pointer receivers.
type Linked struct{}

// Handle runs the job.
func (*Linked) Handle(context.Context) error { return nil }

// JobOptions gives the job five tries.
func (*Linked) JobOptions() []queue.Options {
	shared.Call("JobOptions")

	return nil
}

// Tried is embedded for its options.
type Tried struct{}

// JobOptions gives the job five tries.
func (Tried) JobOptions() (queue.Options, error) {
	shared.Call("JobOptions")

	return queue.Options{Tries: 5}, nil
}

// Fallible has the options of Tried.
type Fallible struct{ Tried }

// Handle runs the job.
func (Fallible) Handle(context.Context) error { return nil }

// Crossed has the options of a workflow.
type Crossed struct{}

// Handle runs the job.
func (Crossed) Handle(context.Context) error { return nil }

// JobOptions names a queue.
func (Crossed) JobOptions() workflow.Options {
	shared.Call("JobOptions")

	return workflow.Options{Queue: "slow"}
}

// Filled fills in the options.
type Filled struct{}

// Handle runs the job.
func (Filled) Handle(context.Context) error { return nil }

// JobOptions gives the job five tries.
func (Filled) JobOptions(options *queue.Options) {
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
func (j Debounced) DebounceID() int64 {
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
func (j *Slow) DebounceID(context.Context) string {
	shared.Call("DebounceID")

	return j.ID
}

// Tuned is what an Optioned gets its options from.
type Tuned interface {
	JobOptions(ctx context.Context) queue.Options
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
func (Boxed[T]) JobOptions(context.Context) queue.Options {
	return queue.Options{Tries: 5}
}

// Numbered has a number of options.
type Numbered struct{}

// Handle runs the job.
func (Numbered) Handle(context.Context) error { return nil }

// JobOptions counts something.
func (Numbered) JobOptions() int { return 5 }

// Charged is run by code of its own, which asks for the options.
type Charged struct{}

// Handle runs the job.
func (Charged) Handle(context.Context) error { return nil }

// JobOptions gives the options of a customer.
func (Charged) JobOptions(customer int64) queue.Options { return queue.Options{Tries: int(customer)} }

func charge(customer int64) queue.Options { return Charged{}.JobOptions(customer) }

// Plain has an ID, and no options that ask for it.
type Plain struct{}

// Handle runs the job.
func (Plain) Handle(context.Context) error { return nil }

// DebounceID tells something apart.
func (Plain) DebounceID() int64 { return 1 }

// Broken has two such methods.
type Broken struct{}

// Handle runs the job.
func (Broken) Handle(context.Context) error { return nil }

// JobOptions gives nothing.
func (Broken) JobOptions() {}

// DebounceID tells something apart.
func (Broken) DebounceID() int64 { return 1 }

// Foreign has the method of another package.
type Foreign struct{ shared.Tuned }

// Handle runs the job.
func (Foreign) Handle(context.Context) error { return nil }

// Stopped has the other methods that every job may have.
type Stopped struct{}

// Handle runs the job.
func (Stopped) Handle(context.Context) error { return nil }

// Middleware takes a context.
func (Stopped) Middleware(context.Context) []queue.Middleware { return nil }

// Failed takes no context.
func (Stopped) Failed(error) error { return nil }

// JobName takes a language.
func (Stopped) JobName(language string) string { return language }

// UniqueID gives a number.
func (Stopped) UniqueID() int64 { return 1 }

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

// A Case dispatches a job.
type Case struct {
	// Job is what laravel.Options.Jobs has.
	Job any
	Run func(ctx context.Context) error
}

// Dispatches are the cases of the jobs that are dispatched. Each of those with a report
// fails on an application that doesn't know the job, and none that lists it boots.
var Dispatches = []Case{
	{Retried{}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Retried{}) // want `every dispatch of jobsignature\.Retried fails, since its JobOptions method has the wrong signature: declare it as JobOptions\(\) queue\.Options$`
		return err
	}},
	{Loose{}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Loose{}) // want `every dispatch of jobsignature\.Loose fails, since its JobOptions method has a pointer receiver and the job is a value: declare it as JobOptions\(\) queue\.Options, with a value receiver$`
		return err
	}},
	{&Linked{}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, &Linked{}) // want `every dispatch of \*jobsignature\.Linked fails, since its JobOptions method has the wrong signature: declare it as JobOptions\(\) queue\.Options$`
		return err
	}},
	{Fallible{}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Fallible{}) // want `every dispatch of jobsignature\.Fallible fails, since its JobOptions method has the wrong signature: declare the JobOptions method of jobsignature\.Tried as JobOptions\(\) queue\.Options$`
		return err
	}},
	{Crossed{}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Crossed{}) // want `every dispatch of jobsignature\.Crossed fails, since its JobOptions method has the wrong signature: declare it as JobOptions\(\) queue\.Options$`
		return err
	}},
	{Filled{}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Filled{}) // want `every dispatch of jobsignature\.Filled fails, since its JobOptions method has the wrong signature: declare it as JobOptions\(\) queue\.Options$`
		return err
	}},
	{Debounced{}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Debounced{}) // want `every dispatch of jobsignature\.Debounced fails, since its DebounceID method has the wrong signature: declare it as DebounceID\(\) string$`
		return err
	}},
	{Slow{}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Slow{}) // want `every dispatch of jobsignature\.Slow fails, since its DebounceID method has a pointer receiver and the job is a value: declare it as DebounceID\(\) string, with a value receiver$`
		return err
	}},
	{Optioned{}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Optioned{}) // want `every dispatch of jobsignature\.Optioned fails, since its JobOptions method has the wrong signature: declare JobOptions\(\) queue\.Options on jobsignature\.Optioned$`
		return err
	}},
	{Boxed[int]{}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Boxed[int]{}) // want `every dispatch of jobsignature\.Boxed\[int\] fails, since its JobOptions method has the wrong signature: declare it as JobOptions\(\) queue\.Options$`
		return err
	}},
	{Numbered{}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Numbered{}) // want `every dispatch of jobsignature\.Numbered fails, since its JobOptions method has the wrong signature: declare it as JobOptions\(\) queue\.Options$`
		return err
	}},
	{Charged{}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Charged{}) // want `every dispatch of jobsignature\.Charged fails, since its JobOptions method has the wrong signature: rename it, or declare it as JobOptions\(\) queue\.Options$`
		return err
	}},
	{Plain{}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Plain{}) // want `every dispatch of jobsignature\.Plain fails, since its DebounceID method has the wrong signature: declare it as DebounceID\(\) string$`
		return err
	}},
	{Broken{}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Broken{}) // want `every dispatch of jobsignature\.Broken fails, since its DebounceID method has the wrong signature: declare it as DebounceID\(\) string$` `every dispatch of jobsignature\.Broken fails, since its JobOptions method has the wrong signature: declare it as JobOptions\(\) queue\.Options$`
		return err
	}},
	{Foreign{}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Foreign{}) // want `every dispatch of jobsignature\.Foreign fails, since its JobOptions method has the wrong signature: declare the JobOptions method of shared\.Tuned as JobOptions\(\) queue\.Options$`
		return err
	}},
	{Stopped{}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Stopped{}) // want `every dispatch of jobsignature\.Stopped fails, since its Failed method has the wrong signature: declare it as Failed\(ctx context\.Context, err error\) error$` `every dispatch of jobsignature\.Stopped fails, since its Middleware method has the wrong signature: declare it as Middleware\(\) \[\]queue\.Middleware$` `every dispatch of jobsignature\.Stopped fails, since its UniqueID method has the wrong signature: declare it as UniqueID\(\) string$` `every dispatch of jobsignature\.Stopped fails, since its JobName method has the wrong signature: declare it as JobName\(\) string$`
		return err
	}},

	// The framework calls the methods of these.
	{Kept{}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Kept{})
		return err
	}},
	{&Kept{}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, &Kept{})
		return err
	}},
}
