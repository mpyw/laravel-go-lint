package optional

import (
	"context"

	"go.laravel.com"
	"go.laravel.com/queue"
)

// These are listed here as values, where the framework's words are the report, or as
// pointers, or by nothing.
type (
	Booted  struct{}
	Pointed struct{}
	Heard   struct{}
	Unused  struct{}
)

// Handle runs the job.
func (Booted) Handle(context.Context) error { return nil }

// JobOptions gives the job five tries.
func (*Booted) JobOptions() queue.Options { return queue.Options{Tries: 5} }

// Handle runs the job.
func (Pointed) Handle(context.Context) error { return nil }

// Failed is told of the failure.
func (*Pointed) Failed(context.Context, error) error { return nil }

// Handle runs the job.
func (Heard) Handle(context.Context) error { return nil }

// JobOptions gives the job five tries.
func (*Heard) JobOptions() queue.Options { return queue.Options{Tries: 5} }

// Handle runs the job.
func (Unused) Handle(context.Context) error { return nil }

// JobOptions gives the job five tries.
func (*Unused) JobOptions() queue.Options { return queue.Options{Tries: 5} }

// All is a list that nothing gives an application.
var All = []any{Unused{}}

// Settings has a field with the name of one of laravel.Options.
type Settings struct{ Jobs []any }

// A Paid is an event.
type Paid struct{}

func toHeard(Paid) Heard { return Heard{} }

func generic[T any](ctx context.Context) {
	_, _ = queue.Dispatch(ctx, Chunk[T]{})
}

// Unsure dispatches jobs that have their report elsewhere, or none.
func Unsure(ctx context.Context) {
	// Dispatches has the report of this type.
	_, _ = queue.Dispatch(ctx, Retried{ID: 2})

	_ = laravel.Options{Jobs: []any{Booted{}}} // want `the method optional\.Booted\.JobOptions has a pointer receiver, so the queue would ignore it: use a value receiver, or register a \*optional\.Booted instead$`
	_, _ = queue.Dispatch(ctx, Booted{})
	_ = laravel.ListenQueued(toHeard) // want `the method optional\.Heard\.JobOptions has a pointer receiver, so the queue would ignore it: use a value receiver, or register a \*optional\.Heard instead$`
	_, _ = queue.Dispatch(ctx, Heard{})

	// The application knows the pointer, and refuses the value for that.
	_ = laravel.Options{Jobs: []any{&Pointed{}}}
	_, _ = queue.Dispatch(ctx, Pointed{}) // want `optional\.Pointed isn't a job the application knows: add optional\.Pointed\{\} to laravel\.Options\.Jobs(?<hint> \(the list has &optional\.Pointed\{\}: don't add this, and dispatch that\))$`

	_ = []*laravel.Options{{Jobs: []any{Unused{}}}}
	var options laravel.Options
	options.Jobs = []any{Unused{}}
	_ = laravel.Options{Jobs: append(All, Unused{}), Commands: nil}
	_ = Settings{Jobs: []any{Unused{}}}
	generic[int](ctx)
}

// A Stuck can't run, and has options of its pointer too.
type Stuck struct{}

// Handle runs the job.
func (*Stuck) Handle(context.Context) error { return nil }

// JobOptions asks for more tries.
func (*Stuck) JobOptions() queue.Options { return queue.Options{Tries: 5} }

// Stick dispatches a job whose report is that of its Handle.
func Stick(ctx context.Context) {
	_, _ = queue.Dispatch(ctx, Stuck{}) // want `every dispatch of optional\.Stuck fails, since its Handle method has a pointer receiver and the job is a value: give the method a value receiver$`
}
