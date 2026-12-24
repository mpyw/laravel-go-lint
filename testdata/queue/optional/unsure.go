package optional

import (
	"context"
	"time"

	"go.laravel.com"
	"go.laravel.com/queue"
)

// A Renamed has methods with the names of a job's, and other signatures. Nothing
// calls them, but a value receiver would stop the boot, or change nothing.
type Renamed struct{}

// Handle runs the job.
func (Renamed) Handle(context.Context) error { return nil }

// JobOptions returns something else.
func (*Renamed) JobOptions() int { return 5 }

// Failed takes no context.
func (*Renamed) Failed(error) error { return nil }

// JobName has a type parameter.
func (*Renamed) JobName[T any]() string { return "renamed" }

// A Plain has an ID, but no options that would ask for it.
type Plain struct{}

// Handle runs the job.
func (Plain) Handle(context.Context) error { return nil }

// UniqueID tells the jobs apart.
func (*Plain) UniqueID() string { return "a" }

// A Timed has IDs, and options that ask for none.
type Timed struct{}

// Handle runs the job.
func (Timed) Handle(context.Context) error { return nil }

// JobOptions gives the job five tries.
func (Timed) JobOptions() queue.Options { return queue.Options{Tries: 5} }

// UniqueID tells the jobs apart.
func (*Timed) UniqueID() string { return "a" }

// DebounceID tells the jobs apart.
func (*Timed) DebounceID() string { return "a" }

// The options of these ask for the ID that they don't have.
type (
	Expiring struct{}
	Waiting  struct{}
)

// Handle runs the job.
func (Expiring) Handle(context.Context) error { return nil }

// JobOptions makes the job unique.
func (Expiring) JobOptions() queue.Options { return queue.Options{Unique: true} }

// DebounceID tells the jobs apart.
func (*Expiring) DebounceID() string { return "a" }

// Handle runs the job.
func (Waiting) Handle(context.Context) error { return nil }

// JobOptions debounces the job.
func (Waiting) JobOptions() queue.Options { return queue.Options{DebounceFor: time.Minute} }

// UniqueID tells the jobs apart.
func (*Waiting) UniqueID() string { return "a" }

// These have IDs that their options don't ask for either.
type (
	Shelf[T any] struct{ Value T }
	Zero         struct{}
)

// Handle runs the job.
func (Shelf[T]) Handle(context.Context) error { return nil }

// JobOptions gives the job five tries.
func (Shelf[T]) JobOptions() queue.Options { return queue.Options{Tries: 5} }

// UniqueID tells the jobs apart.
func (*Shelf[T]) UniqueID() string { return "a" }

// Handle runs the job.
func (Zero) Handle(context.Context) error { return nil }

// JobOptions gives the job no options.
func (Zero) JobOptions() (options queue.Options) { return }

// UniqueID tells the jobs apart.
func (*Zero) UniqueID() string { return "a" }

// A Broken can't run.
type Broken struct{}

// Handle runs the job.
func (*Broken) Handle(context.Context) error { return nil }

// JobOptions gives the job five tries.
func (*Broken) JobOptions() queue.Options { return queue.Options{Tries: 5} }

// An Unused is dispatched nowhere.
type Unused struct{}

// Handle runs the job.
func (Unused) Handle(context.Context) error { return nil }

// JobOptions gives the job five tries.
func (*Unused) JobOptions() queue.Options { return queue.Options{Tries: 5} }

// All is a list that laravel.Options.Jobs may be given.
var All = []any{Unused{}}

// Settings has a field with the name of one of laravel.Options.
type Settings struct{ Jobs []any }

func generic[T any](ctx context.Context) {
	_, _ = queue.Dispatch(ctx, Chunk[T]{})
}

// Unsure are the jobs that have no report, although the framework calls none of
// their methods with a pointer receiver.
func Unsure(ctx context.Context, app *laravel.Registrar) {
	_, _ = queue.Dispatch(ctx, Renamed{})
	_, _ = queue.Dispatch(ctx, Plain{})
	_, _ = queue.Dispatch(ctx, Timed{})
	_, _ = queue.Dispatch(ctx, Expiring{})
	_, _ = queue.Dispatch(ctx, Waiting{})
	_, _ = queue.Dispatch(ctx, Shelf[int]{})
	_, _ = queue.Dispatch(ctx, Zero{})

	// Dispatches has the report of this type.
	_, _ = queue.Dispatch(ctx, Retried{ID: 2})

	// The boot fails on it, and nothing here dispatches it.
	_ = laravel.Options{Jobs: []any{Broken{}, nil}}
	app.Jobs(Broken{})

	_ = laravel.Options{Jobs: All}
	_ = []*laravel.Options{{Jobs: []any{Unused{}}}}
	var options laravel.Options
	options.Jobs = []any{Unused{}}
	_ = laravel.Options{Jobs: append(All, Unused{}), Commands: nil}
	_ = laravel.Options{Workflows: []any{Unused{}}}
	_ = Settings{Jobs: []any{Unused{}}}
	generic[int](ctx)
}
