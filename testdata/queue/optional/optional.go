// Package optional holds the cases of the optional methods of a job.
package optional

import (
	"context"
	"errors"
	"time"

	"go.laravel.com"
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

// These have the options of a job that is given in another way.
type (
	Chunk[T any] struct{ Value T }
	Listed       struct{}
	Packaged     struct{}
	Heard        struct{}
)

// Handle runs the job.
func (Chunk[T]) Handle(context.Context) error { return nil }

// JobOptions gives the job five tries.
func (*Chunk[T]) JobOptions() queue.Options {
	shared.Call("JobOptions")

	return queue.Options{Tries: 5}
}

// Handle runs the job.
func (Listed) Handle(context.Context) error { return nil }

// JobOptions gives the job five tries.
func (*Listed) JobOptions() queue.Options {
	shared.Call("JobOptions")

	return queue.Options{Tries: 5}
}

// Handle runs the job.
func (Packaged) Handle(context.Context) error { return nil }

// JobOptions gives the job five tries.
func (*Packaged) JobOptions() queue.Options {
	shared.Call("JobOptions")

	return queue.Options{Tries: 5}
}

// Handle runs the job.
func (Heard) Handle(context.Context) error { return nil }

// JobOptions gives the job five tries.
func (*Heard) JobOptions() queue.Options {
	shared.Call("JobOptions")

	return queue.Options{Tries: 5}
}

// A Case dispatches a job.
type Case struct {
	// Job is what laravel.Options.Jobs has.
	Job any
	Run func(ctx context.Context) error
}

// Dispatches are the cases of the jobs that are dispatched.
var Dispatches = []Case{
	{Retried{}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Retried{ID: 1}) // want `optional\.Retried runs with the default options, such as a single try, since its JobOptions method has a pointer receiver and the job is a value: give the method a value receiver`
		return err
	}},
	{Watched{}, func(ctx context.Context) error {
		_, err := queue.NewChain(Watched{ID: 1}).Dispatch(ctx) // want `optional\.Watched runs without its middleware, since its Middleware method has a pointer receiver and the job is a value: give the method a value receiver` `nothing of its own runs when optional\.Watched fails for good, since its Failed method has a pointer receiver and the job is a value: give the method a value receiver` `optional\.Watched is stored under the name of its type, since its JobName method has a pointer receiver and the job is a value: give the method a value receiver`
		return err
	}},
	{Unique{}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Unique{ID: "a"}) // want `a unique optional\.Unique blocks every other, whatever its values, since its UniqueID method has a pointer receiver and the job is a value: give the method a value receiver`
		return err
	}},
	{Held{}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Held{ID: "a"}) // want `a unique optional\.Held blocks every other, whatever its values, since its UniqueID method has a pointer receiver and the job is a value: give the method a value receiver`
		return err
	}},
	{Named{}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Named{}) // want `a unique optional\.Named blocks every other, whatever its values, since its UniqueID method has a pointer receiver and the job is a value: give the method a value receiver`
		return err
	}},
	{Locked[int]{}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Locked[int]{}) // want `a unique optional\.Locked\[int\] blocks every other, whatever its values, since its UniqueID method has a pointer receiver and the job is a value: give the method a value receiver`
		return err
	}},
	{shared.Sync{}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, shared.Sync{ID: "a"}) // want `a unique shared\.Sync blocks every other, whatever its values, since its UniqueID method has a pointer receiver and the job is a value: give the method a value receiver`
		return err
	}},
	{Debounced{}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Debounced{ID: "a"}) // want `a debounced optional\.Debounced replaces the one that waits, whatever its values, since its DebounceID method has a pointer receiver and the job is a value: give the method a value receiver`
		return err
	}},
	{shared.Import{}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, shared.Import{ID: 1}) // want `shared\.Import runs with the default options, such as a single try, since its JobOptions method has a pointer receiver and the job is a value: give the method a value receiver`
		return err
	}},
	{Embedding{}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Embedding{}) // want `optional\.Embedding runs with the default options, such as a single try, since its JobOptions method has a pointer receiver and the job is a value: give the JobOptions method of optional\.Patient a value receiver$`
		return err
	}},
	{Hiding{}, func(ctx context.Context) error {
		_, err := queue.Dispatch(ctx, Hiding{}) // want `optional\.Hiding runs with the default options, such as a single try, since its JobOptions method has a pointer receiver and the job is a value: give the method a value receiver`
		return err
	}},
	{Chunk[int]{}, func(ctx context.Context) error {
		_, err := queue.Bulk(ctx, []Chunk[int]{{Value: 1}}) // want `optional\.Chunk\[int\] runs with the default options, such as a single try, since its JobOptions method has a pointer receiver and the job is a value: give the method a value receiver`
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

// A List gives an application a job without a dispatch.
type List struct {
	Job     any
	Options func() laravel.Options
}

type register func(*laravel.Registrar)

func (r register) Register(app *laravel.Registrar) error {
	r(app)

	return nil
}

func packaged(r register) laravel.Options {
	return laravel.Options{Packages: []laravel.Package{r}}
}

// A Paid is an event.
type Paid struct{}

func toHeard(Paid) Heard { return Heard{} }

// Lists are the cases of the jobs that are listed.
var Lists = []List{
	{Listed{}, func() laravel.Options {
		return laravel.Options{Jobs: []any{Listed{}}} // want `optional\.Listed runs with the default options, such as a single try, since its JobOptions method has a pointer receiver and the job is a value: give the method a value receiver`
	}},
	{Packaged{}, func() laravel.Options { return packaged(func(app *laravel.Registrar) { app.Jobs(Packaged{}) }) }}, // want `optional\.Packaged runs with the default options, such as a single try, since its JobOptions method has a pointer receiver and the job is a value: give the method a value receiver`
	{Heard{}, func() laravel.Options {
		return laravel.Options{Listeners: []laravel.Listener{laravel.ListenQueued(toHeard)}} // want `optional\.Heard runs with the default options, such as a single try, since its JobOptions method has a pointer receiver and the job is a value: give the method a value receiver$`
	}},
	{Kept{}, func() laravel.Options { return laravel.Options{Jobs: []any{0: Kept{}}} }},
	{&Listed{}, func() laravel.Options { return laravel.Options{Jobs: []any{&Listed{}}} }},
	{&Packaged{}, func() laravel.Options { return packaged(func(app *laravel.Registrar) { app.Jobs(&Packaged{}) }) }},
}
