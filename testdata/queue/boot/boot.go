// Package boot holds the cases of the values that an application lists as its jobs.
// Each of those with a report stops the boot.
package boot

import (
	"context"
	"time"

	"go.laravel.com"
	"go.laravel.com/queue"

	"example.com/app/queue/shared"
)

// A Ping can run.
type Ping struct{ ID int64 }

// Handle runs the job.
func (Ping) Handle(context.Context) error { return nil }

// A Full can run too, and has each optional method.
type Full struct{ ID string }

// Handle runs the job.
func (Full) Handle(context.Context) error { return nil }

// Failed is told of the failure.
func (Full) Failed(context.Context, error) error { return nil }

// Middleware wraps the job.
func (Full) Middleware() []queue.Middleware { return nil }

// JobOptions makes the job unique.
func (Full) JobOptions() queue.Options {
	return queue.Options{Unique: true, UniqueFor: time.Minute, DebounceFor: 0}
}

// UniqueID tells the jobs apart.
func (f Full) UniqueID() string { return f.ID }

// A Pointed can't: only its pointer has a Handle method.
type Pointed struct{ ID int64 }

// Handle runs the job.
func (*Pointed) Handle(context.Context) error { return nil }

// JobOptions has no report of its own, since a value of the type is no job.
func (*Pointed) JobOptions() queue.Options { return queue.Options{Tries: 5} }

// A Linked gets its Handle method from a pointer that it embeds.
type Linked struct{ *Pointed }

// A Box is generic.
type Box[T any] struct{ Value T }

// Handle runs the job.
func (*Box[T]) Handle(context.Context) error { return nil }

// A User has no Handle method.
type User struct{ ID int64 }

// These are callbacks, of each form that the framework takes.
type (
	Ran      struct{}
	RanAll   struct{}
	Caught   struct{}
	CaughtIn struct{}
	Ended    struct{}
	EndedIn  struct{}
)

// Then runs when the jobs have run.
func (Ran) Then(context.Context) error { return nil }

// Then runs when the jobs have run.
func (RanAll) Then(context.Context, *queue.Batch) error { return nil }

// Catch runs when a job fails.
func (Caught) Catch(context.Context, error) error { return nil }

// Catch runs when a job fails.
func (CaughtIn) Catch(context.Context, *queue.Batch, error) error { return nil }

// Finally runs when the jobs have ended.
func (Ended) Finally(context.Context) error { return nil }

// Finally runs when the jobs have ended.
func (EndedIn) Finally(context.Context, *queue.Batch) error { return nil }

// These have one method that the framework can't call.
type (
	Bare    struct{}
	Terse   struct{}
	Wrapped struct{}
	Single  struct{}
	Voided  struct{}
	Counted struct{}
	Then    struct{}
	Catch   struct{}
	Finally struct{}
	Loose   struct{}
)

// Handle takes no context.
func (Bare) Handle() error { return nil }

// Handle runs the job.
func (Terse) Handle(context.Context) error { return nil }

// Failed takes no context.
func (Terse) Failed(err error) error { return err }

// Handle runs the job.
func (Wrapped) Handle(context.Context) error { return nil }

// Middleware takes a context.
func (Wrapped) Middleware(context.Context) []queue.Middleware { return nil }

// Handle runs the job.
func (Single) Handle(context.Context) error { return nil }

// Middleware returns one middleware.
func (Single) Middleware() queue.Middleware { return nil }

// Handle runs the job.
func (Voided) Handle(context.Context) error { return nil }

// Middleware returns nothing.
func (Voided) Middleware() {}

// Handle runs the job.
func (Counted) Handle(context.Context) error { return nil }

// UniqueID returns a number.
func (Counted) UniqueID() int { return 1 }

// Then takes no context.
func (Then) Then() error { return nil }

// Catch takes no error.
func (Catch) Catch(context.Context) error { return nil }

// Finally takes an error.
func (Finally) Finally(context.Context, error) error { return nil }

// Failed takes no context. The framework doesn't say that the type is no job.
func (Loose) Failed(error) error { return nil }

// A Broken has two of them.
type Broken struct{}

// Handle runs the job.
func (Broken) Handle(context.Context) error { return nil }

// Failed takes no context.
func (Broken) Failed(error) error { return nil }

// UniqueID returns a number.
func (Broken) UniqueID() int { return 1 }

// A Double is a job and a callback.
type Double struct{}

// Handle runs the job.
func (Double) Handle(context.Context) error { return nil }

// Finally runs when the jobs have ended.
func (Double) Finally(context.Context) error { return nil }

// The options of these make them both unique and debounced.
type (
	Locked  struct{}
	Expires struct{}
)

// Handle runs the job.
func (Locked) Handle(context.Context) error { return nil }

// JobOptions asks for both.
func (Locked) JobOptions() queue.Options {
	return queue.Options{Unique: true, DebounceFor: 30 * time.Second}
}

// Handle runs the job.
func (*Expires) Handle(context.Context) error { return nil }

// JobOptions asks for both.
func (*Expires) JobOptions() queue.Options {
	return queue.Options{UniqueFor: time.Hour, DebounceFor: time.Minute}
}

// These are debounced only.
type (
	Debounced struct{}
	Ignored   struct{}
)

// Handle runs the job.
func (Debounced) Handle(context.Context) error { return nil }

// JobOptions debounces the job.
func (Debounced) JobOptions() queue.Options {
	return queue.Options{Unique: false, UniqueFor: 0, DebounceFor: time.Minute}
}

// DebounceID returns a number. The framework never calls it, and says nothing.
func (Debounced) DebounceID() int { return 1 }

// Handle runs the job.
func (Ignored) Handle(context.Context) error { return nil }

// A Choice is another type than the framework's.
type Choice queue.Options

// JobOptions returns something else, which the framework doesn't read.
func (Ignored) JobOptions() Choice {
	return Choice{Unique: true, DebounceFor: time.Minute}
}

// Jobs is a list as make:job writes it.
var Jobs = []any{Ping{}, Pointed{}, Linked{}, nil, Terse{}}

// Known is one that the application boots with.
var Known = []any{Ping{}, &Pointed{}}

// Paid is an event.
type Paid struct{}

// registrar is short, so that a case with a want is on one line.
type registrar = laravel.Registrar

type register func(*registrar)

func (r register) Register(app *registrar) error {
	r(app)

	return nil
}

func packaged(r register) laravel.Options {
	return laravel.Options{Packages: []laravel.Package{r}}
}

func toTerse(Paid) Terse { return Terse{} }

func toPing(Paid) Ping { return Ping{} }

// Lists are the cases: each gives an application its jobs.
var Lists = []func() laravel.Options{
	// These are no jobs.
	func() laravel.Options {
		return laravel.Options{Jobs: []any{nil}} // want `a job is nil: list a value of each job type, such as jobs\.ProcessPodcast\{\}`
	},
	func() laravel.Options {
		return laravel.Options{Jobs: []any{Ping{}, 1: Pointed{}}} // want `boot\.Pointed isn't a job or a callback: give it a method Handle\(ctx context\.Context\) error`
	},
	func() laravel.Options {
		return laravel.Options{Jobs: []any{Box[int]{}}} // want `boot\.Box\[int\] isn't a job or a callback: give it a method Handle\(ctx context\.Context\) error`
	},
	func() laravel.Options {
		return laravel.Options{Jobs: []any{&User{}}} // want `\*boot\.User isn't a job or a callback: give it a method Handle\(ctx context\.Context\) error`
	},
	func() laravel.Options {
		return laravel.Options{Jobs: []any{[]Ping{}}} // want `\[\]boot\.Ping isn't a job or a callback: give it a method Handle\(ctx context\.Context\) error`
	},
	func() laravel.Options {
		return laravel.Options{Jobs: []any{shared.Podcast{}}} // want `shared\.Podcast isn't a job or a callback: give it a method Handle\(ctx context\.Context\) error`
	},
	func() laravel.Options { return packaged(func(app *registrar) { app.Jobs(Ping{}, User{}) }) }, // want `boot\.User isn't a job or a callback: give it a method Handle\(ctx context\.Context\) error`
	func() laravel.Options { return packaged(func(app *registrar) { app.Jobs(nil) }) },            // want `a job is nil: list a value of each job type, such as jobs\.ProcessPodcast\{\}`

	// These have a method that the framework can't call.
	func() laravel.Options {
		return laravel.Options{Jobs: []any{Bare{}}} // want `the method boot\.Bare\.Handle has the wrong signature: it takes \(ctx context\.Context\) and returns an error`
	},
	func() laravel.Options {
		return laravel.Options{Jobs: []any{&Terse{}}} // want `the method \*boot\.Terse\.Failed has the wrong signature: it takes \(ctx context\.Context, err error\) and returns an error`
	},
	func() laravel.Options {
		return laravel.Options{Jobs: []any{Wrapped{}}} // want `the method boot\.Wrapped\.Middleware has the wrong signature: it takes no arguments and returns \[\]queue\.Middleware`
	},
	func() laravel.Options {
		return laravel.Options{Jobs: []any{Single{}}} // want `the method boot\.Single\.Middleware has the wrong signature: it takes no arguments and returns \[\]queue\.Middleware`
	},
	func() laravel.Options {
		return laravel.Options{Jobs: []any{Voided{}}} // want `the method boot\.Voided\.Middleware has the wrong signature: it takes no arguments and returns \[\]queue\.Middleware`
	},
	func() laravel.Options {
		return laravel.Options{Jobs: []any{Counted{}}} // want `the method boot\.Counted\.UniqueID has the wrong signature: it takes no arguments and returns a string`
	},
	func() laravel.Options {
		return laravel.Options{Jobs: []any{Then{}}} // want `the method boot\.Then\.Then has the wrong signature: it takes \(ctx context\.Context\) or \(ctx context\.Context, batch \*queue\.Batch\) and returns an error`
	},
	func() laravel.Options {
		return laravel.Options{Jobs: []any{Catch{}}} // want `the method boot\.Catch\.Catch has the wrong signature: it takes \(ctx context\.Context, err error\) or \(ctx context\.Context, batch \*queue\.Batch, err error\) and returns an error`
	},
	func() laravel.Options {
		return laravel.Options{Jobs: []any{Finally{}}} // want `the method boot\.Finally\.Finally has the wrong signature: it takes \(ctx context\.Context\) or \(ctx context\.Context, batch \*queue\.Batch\) and returns an error`
	},
	func() laravel.Options {
		return laravel.Options{Jobs: []any{Loose{}}} // want `the method boot\.Loose\.Failed has the wrong signature: it takes \(ctx context\.Context, err error\) and returns an error`
	},
	func() laravel.Options {
		return laravel.Options{Jobs: []any{Broken{}}} // want `the method boot\.Broken\.UniqueID has the wrong signature: it takes no arguments and returns a string` `the method boot\.Broken\.Failed has the wrong signature: it takes \(ctx context\.Context, err error\) and returns an error`
	},
	func() laravel.Options {
		return laravel.Options{Listeners: []laravel.Listener{laravel.ListenQueued(toTerse)}} // want `the method boot\.Terse\.Failed has the wrong signature: it takes \(ctx context\.Context, err error\) and returns an error`
	},

	// These are two things at once.
	func() laravel.Options {
		return laravel.Options{Jobs: []any{Double{}}} // want `boot\.Double is a job and a callback: give its Then, Catch, or Finally to a type of its own`
	},
	func() laravel.Options {
		return laravel.Options{Jobs: []any{Locked{}}} // want `the job boot\.Locked can't be both unique and debounced: choose Unique or UniqueFor to keep the first dispatch, or DebounceFor to keep the latest`
	},
	func() laravel.Options {
		return laravel.Options{Jobs: []any{&Expires{}}} // want `the job \*boot\.Expires can't be both unique and debounced: choose Unique or UniqueFor to keep the first dispatch, or DebounceFor to keep the latest`
	},

	// The list is in a variable, of this package and of another.
	func() laravel.Options {
		return laravel.Options{Jobs: Jobs} // want `boot\.Pointed isn't a job or a callback: give it a method Handle\(ctx context\.Context\) error` `a job is nil: list a value of each job type, such as jobs\.ProcessPodcast\{\}` `the method boot\.Terse\.Failed has the wrong signature: it takes \(ctx context\.Context, err error\) and returns an error`
	},
	func() laravel.Options {
		return laravel.Options{Jobs: (shared.Jobs)} // want `shared\.Podcast isn't a job or a callback: give it a method Handle\(ctx context\.Context\) error`
	},

	// An application boots with these.
	func() laravel.Options {
		return laravel.Options{Jobs: []any{Ping{}, Full{}, &Pointed{}, Linked{}, Debounced{}, Ignored{}}}
	},
	func() laravel.Options {
		return laravel.Options{Jobs: []any{Ran{}, RanAll{}, Caught{}, CaughtIn{}, Ended{}, EndedIn{}}}
	},
	func() laravel.Options { return laravel.Options{Jobs: Known} },
	func() laravel.Options { return laravel.Options{Jobs: []any{}} },
	func() laravel.Options { return packaged(func(app *registrar) { app.Jobs(Ping{}, &Pointed{}) }) },
	func() laravel.Options {
		return laravel.Options{Listeners: []laravel.Listener{laravel.ListenQueued(toPing)}}
	},
}
