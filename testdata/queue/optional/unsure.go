package optional

import (
	"context"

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

	// Dispatches has the report of this type.
	_, _ = queue.Dispatch(ctx, Retried{ID: 2})

	// The boot fails on it, and nothing here dispatches it.
	_ = laravel.Options{Jobs: []any{Broken{}, nil}}
	app.Jobs(Broken{})

	_ = laravel.Options{Jobs: All}
	_ = laravel.Options{Jobs: append(All, Unused{}), Commands: nil}
	_ = laravel.Options{Workflows: []any{Unused{}}}
	_ = Settings{Jobs: []any{Unused{}}}
	generic[int](ctx)
}
