// Package optional holds the cases of the optional methods of a job that only its pointer has.
package optional

import (
	"context"
	"errors"
	"time"

	"go.laravel.com/queue"

	"example.com/app/queue/shared"
)

// ErrTried is what a job that has a Failed method returns.
var ErrTried = errors.New("the job fails, so that its Failed method runs")

func through(ctx context.Context, next func(context.Context) error) error { return next(ctx) }

// A Retried has options.
type Retried struct{ ID int64 }

// Handle runs the job.
func (Retried) Handle(context.Context) error { return ErrTried }

// JobOptions gives the job five tries.
func (*Retried) JobOptions() queue.Options {
	shared.Call("JobOptions")

	return queue.Options{Tries: 5}
}

// A Watched has the other methods that every job may have.
type Watched struct{ ID int64 }

// Handle runs the job.
func (Watched) Handle(context.Context) error { return ErrTried }

// Middleware wraps the job.
func (*Watched) Middleware() []queue.Middleware {
	shared.Call("Middleware")

	return []queue.Middleware{through}
}

// Failed is told of the failure.
func (*Watched) Failed(context.Context, error) error {
	shared.Call("Failed")

	return nil
}

// JobName names the job.
func (*Watched) JobName() string {
	shared.Call("JobName")

	return "watched"
}

// A Unique runs once at a time for each ID.
type Unique struct{ ID string }

// Handle runs the job.
func (Unique) Handle(context.Context) error { return nil }

// JobOptions makes the job unique.
func (Unique) JobOptions() queue.Options {
	shared.Call("JobOptions")

	return queue.Options{Unique: true}
}

// UniqueID tells the jobs apart.
func (u *Unique) UniqueID() string {
	shared.Call("UniqueID")

	return u.ID
}

// A Held is unique for an hour.
type Held struct{ ID string }

// Handle runs the job.
func (Held) Handle(context.Context) error { return nil }

// JobOptions makes the job unique.
func (Held) JobOptions() queue.Options {
	shared.Call("JobOptions")
	options := queue.Options{Tries: 5}
	options.UniqueFor = time.Hour

	return options
}

// UniqueID tells the jobs apart.
func (h *Held) UniqueID() string {
	shared.Call("UniqueID")

	return h.ID
}

// A Locked is unique for a minute.
type Locked[T any] struct{ Value T }

// Handle runs the job.
func (Locked[T]) Handle(context.Context) error { return nil }

// JobOptions makes the job unique.
func (Locked[T]) JobOptions() queue.Options {
	return (queue.Options{Tries: 5, UniqueFor: noted(time.Minute)})
}

// noted notes the call of the JobOptions method that it gives d to, which does
// nothing but return a literal, so that the analyzer reads it.
func noted(d time.Duration) time.Duration {
	shared.Call("JobOptions")

	return d
}

// UniqueID tells the jobs apart.
func (*Locked[T]) UniqueID() string {
	shared.Call("UniqueID")

	return "a"
}

// A Named has its options in the name of its result.
type Named struct{}

// Handle runs the job.
func (Named) Handle(context.Context) error { return nil }

// JobOptions makes the job unique.
func (Named) JobOptions() (options queue.Options) {
	shared.Call("JobOptions")
	options.Unique = true

	return
}

// UniqueID tells the jobs apart.
func (*Named) UniqueID() string {
	shared.Call("UniqueID")

	return "a"
}

// A Debounced runs once for the last of its dispatches with one ID.
type Debounced struct{ ID string }

// Handle runs the job.
func (Debounced) Handle(context.Context) error { return nil }

// JobOptions debounces the job.
func (Debounced) JobOptions() queue.Options {
	shared.Call("JobOptions")

	return queue.Options{DebounceFor: time.Minute}
}

// DebounceID tells the jobs apart.
func (d *Debounced) DebounceID() string {
	shared.Call("DebounceID")

	return d.ID
}

// A Kept has each method on a value.
type Kept struct{ ID string }

// Handle runs the job.
func (Kept) Handle(context.Context) error { return ErrTried }

// JobOptions makes the job unique.
func (Kept) JobOptions() queue.Options {
	shared.Call("JobOptions")

	return queue.Options{Unique: true}
}

// Middleware wraps the job.
func (Kept) Middleware() []queue.Middleware {
	shared.Call("Middleware")

	return nil
}

// Failed is told of the failure.
func (Kept) Failed(context.Context, error) error {
	shared.Call("Failed")

	return nil
}

// JobName names the job.
func (Kept) JobName() string {
	shared.Call("JobName")

	return "kept"
}

// UniqueID tells the jobs apart.
func (k Kept) UniqueID() string {
	shared.Call("UniqueID")

	return k.ID
}

// A Late has a DebounceID on a value.
type Late struct{ ID string }

// Handle runs the job.
func (Late) Handle(context.Context) error { return nil }

// JobOptions debounces the job.
func (Late) JobOptions() queue.Options {
	shared.Call("JobOptions")

	return queue.Options{DebounceFor: time.Minute}
}

// DebounceID tells the jobs apart.
func (l Late) DebounceID() string {
	shared.Call("DebounceID")

	return l.ID
}

// Patient is embedded for its options, which only its pointer has.
type Patient struct{}

// JobOptions gives the job five tries.
func (*Patient) JobOptions() queue.Options {
	shared.Call("JobOptions")

	return queue.Options{Tries: 5}
}

// Quick is embedded for its options.
type Quick struct{}

// JobOptions gives the job a second.
func (Quick) JobOptions() queue.Options { return queue.Options{Timeout: time.Second} }

// An Embedding gets its options from a value, and a Linking from a pointer.
type (
	Embedding struct{ Patient }
	Linking   struct{ *Patient }
)

// Handle runs the job.
func (Embedding) Handle(context.Context) error { return nil }

// Handle runs the job.
func (Linking) Handle(context.Context) error { return nil }

// A Hiding has options of its own, which hide those of Quick.
type Hiding struct{ Quick }

// Handle runs the job.
func (Hiding) Handle(context.Context) error { return nil }

// JobOptions gives the job five tries.
func (*Hiding) JobOptions() queue.Options {
	shared.Call("JobOptions")

	return queue.Options{Tries: 5}
}

// An Owning has options of its own too, on a value.
type Owning struct{ Patient }

// Handle runs the job.
func (Owning) Handle(context.Context) error { return nil }

// JobOptions gives the job five tries.
func (Owning) JobOptions() queue.Options {
	shared.Call("JobOptions")

	return queue.Options{Tries: 5}
}

// A Renamed has methods with other signatures on its pointer, and one that reflect doesn't
// list.
type Renamed struct{}

// Handle runs the job.
func (Renamed) Handle(context.Context) error { return nil }

// JobOptions returns something else.
func (*Renamed) JobOptions() int { return 5 }

// Failed takes no context.
func (*Renamed) Failed(error) error { return nil }

// JobName has a type parameter.
func (*Renamed) JobName[T any]() string { return "renamed" }

// A Plain has IDs, and no options that would ask for them. The framework refuses it all the
// same.
type Plain struct{}

// Handle runs the job.
func (Plain) Handle(context.Context) error { return nil }

// UniqueID tells the jobs apart.
func (*Plain) UniqueID() string { return "a" }

// DebounceID tells the jobs apart.
func (*Plain) DebounceID() string { return "a" }

// A Chunk is generic.
type Chunk[T any] struct{ Value T }

// Handle runs the job.
func (Chunk[T]) Handle(context.Context) error { return nil }

// JobOptions gives the job five tries.
func (*Chunk[T]) JobOptions() queue.Options {
	shared.Call("JobOptions")

	return queue.Options{Tries: 5}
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
		_, err := queue.Dispatch(ctx, Retried{ID: 1}) // want `every dispatch of optional\.Retried fails, since its JobOptions method has a pointer receiver and the job is a value: give the method a value receiver`
		return err
	}},
	{Watched{}, func(ctx context.Context) error {
		_, err := queue.NewChain(Watched{ID: 1}).Dispatch(ctx) // want `every dispatch of optional\.Watched fails, since its Middleware method has a pointer receiver and the job is a value: give the method a value receiver` `every dispatch of optional\.Watched fails, since its Failed method has a pointer receiver and the job is a value: give the method a value receiver` `every dispatch of optional\.Watched fails, since its JobName method has a pointer receiver and the job is a value: give the method a value receiver`
		return err
	}},
	{Unique{}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Unique{ID: "a"}) // want `every dispatch of optional\.Unique fails, since its UniqueID method has a pointer receiver and the job is a value: give the method a value receiver`
		return err
	}},
	{Held{}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Held{ID: "a"}) // want `every dispatch of optional\.Held fails, since its UniqueID method has a pointer receiver and the job is a value: give the method a value receiver`
		return err
	}},
	{Named{}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Named{}) // want `every dispatch of optional\.Named fails, since its UniqueID method has a pointer receiver and the job is a value: give the method a value receiver`
		return err
	}},
	{Locked[int]{}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Locked[int]{}) // want `every dispatch of optional\.Locked\[int\] fails, since its UniqueID method has a pointer receiver and the job is a value: give the method a value receiver`
		return err
	}},
	{shared.Sync{}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, shared.Sync{ID: "a"}) // want `every dispatch of shared\.Sync fails, since its UniqueID method has a pointer receiver and the job is a value: give the method a value receiver`
		return err
	}},
	{Debounced{}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Debounced{ID: "a"}) // want `every dispatch of optional\.Debounced fails, since its DebounceID method has a pointer receiver and the job is a value: give the method a value receiver`
		return err
	}},
	{shared.Import{}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, shared.Import{ID: 1}) // want `every dispatch of shared\.Import fails, since its JobOptions method has a pointer receiver and the job is a value: give the method a value receiver`
		return err
	}},
	{Embedding{}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Embedding{}) // want `every dispatch of optional\.Embedding fails, since its JobOptions method has a pointer receiver and the job is a value: give the JobOptions method of optional\.Patient a value receiver$`
		return err
	}},
	{Hiding{}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Hiding{}) // want `every dispatch of optional\.Hiding fails, since its JobOptions method has a pointer receiver and the job is a value: give the method a value receiver`
		return err
	}},
	{Chunk[int]{}, func(ctx context.Context) error {
		_, err := queue.Bulk(ctx, []Chunk[int]{{Value: 1}}) // want `every dispatch of optional\.Chunk\[int\] fails, since its JobOptions method has a pointer receiver and the job is a value: give the method a value receiver`
		return err
	}},
	{Renamed{}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Renamed{}) // want `every dispatch of optional\.Renamed fails, since its Failed method has a pointer receiver and the job is a value: declare it as Failed\(ctx context\.Context, err error\) error, with a value receiver$` `every dispatch of optional\.Renamed fails, since its JobOptions method has a pointer receiver and the job is a value: declare it as JobOptions\(\) queue\.Options, with a value receiver$`
		return err
	}},
	{Plain{}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Plain{}) // want `every dispatch of optional\.Plain fails, since its UniqueID method has a pointer receiver and the job is a value: give the method a value receiver$` `every dispatch of optional\.Plain fails, since its DebounceID method has a pointer receiver and the job is a value: give the method a value receiver$`
		return err
	}},

	// The framework calls the methods of these.
	{Kept{}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Kept{ID: "a"})
		return err
	}},
	{Late{}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Late{ID: "a"})
		return err
	}},
	{Linking{}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Linking{})
		return err
	}},
	{Owning{}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Owning{})
		return err
	}},
	{&Retried{}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, &Retried{ID: 1})
		return err
	}},
	{&Watched{}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, &Watched{ID: 1})
		return err
	}},
	{&Unique{}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, &Unique{ID: "a"})
		return err
	}},
	{&Named{}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, &Named{})
		return err
	}},
	{&Locked[int]{}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, &Locked[int]{})
		return err
	}},
	{&Debounced{}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, &Debounced{ID: "a"})
		return err
	}},
}
