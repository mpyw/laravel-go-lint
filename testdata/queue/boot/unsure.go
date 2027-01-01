package boot

import (
	"context"
	"time"

	"go.laravel.com"
	"go.laravel.com/queue"

	"example.com/app/queue/shared"
)

// A Runner is what a job is.
type Runner interface {
	Handle(ctx context.Context) error
}

// These lists aren't those that their variables start with.
var (
	Later   = []any{Pointed{}}
	Lent    = []any{Pointed{}}
	Mended  = []any{Pointed{}}
	Pierced = []any{Pointed{}}
	Added   = append([]any{}, Pointed{})
	Awaited []any
	Mixed   = []any{Runner(Ping{}), any(User{})}
)

func init() {
	Later = []any{Ping{}}
	fill(&Lent)
	Mended[0] = &Pointed{}
	first := &Pierced[0]
	*first = &Pointed{}
	Awaited = []any{User{}}
}

func fill(jobs *[]any) { *jobs = nil }

// A Settings has a field with the name of one of laravel.Options.
type Settings struct{ Jobs []any }

// These may be both unique and debounced, but not by what their package shows.
type (
	Asked  struct{ Wait time.Duration }
	Given  struct{ shared.Both }
	Copied struct{}
)

// Handle runs the job.
func (Asked) Handle(context.Context) error { return nil }

// JobOptions depends on the job.
func (a Asked) JobOptions() queue.Options {
	return queue.Options{Unique: true, DebounceFor: a.Wait}
}

// Handle runs the job.
func (Copied) Handle(context.Context) error { return nil }

var both = queue.Options{Unique: true, DebounceFor: time.Minute}

// JobOptions returns a variable.
func (Copied) JobOptions() queue.Options { return both }

// A Changed has options that its method sets one by one.
type Changed struct{}

// Handle runs the job.
func (Changed) Handle(context.Context) error { return nil }

// JobOptions returns a variable of its own.
func (Changed) JobOptions() queue.Options {
	options := both

	return options
}

func generic[T any](app *laravel.Registrar, value T) {
	type local struct{ Value T }
	app.Jobs(value, Box[T]{}, local{})
}

// Unsure are lists that may hold jobs that the application boots with, or whose
// values aren't shown where they are given. The framework refuses many of them.
func Unsure(app *laravel.Registrar, value any, runner Runner, jobs []any) {
	app.Jobs(value, runner, any(User{}))
	app.Jobs(jobs...)
	app.Jobs(Jobs...)
	generic(app, 1)

	_ = laravel.Options{Jobs: Later}
	_ = laravel.Options{Jobs: Lent}
	_ = laravel.Options{Jobs: Mended}
	_ = laravel.Options{Jobs: Pierced}
	_ = laravel.Options{Jobs: Added}
	_ = laravel.Options{Jobs: Awaited}
	_ = laravel.Options{Jobs: Mixed}
	_ = laravel.Options{Jobs: jobs}
	_ = laravel.Options{Jobs: append(Jobs, User{})}
	_ = laravel.Options{Jobs: []any{Asked{}, Given{}, Copied{}, Changed{}}}
	var options laravel.Options
	options.Jobs = []any{User{}}

	// The boot fails on these too, but may panic first.
	_ = laravel.ListenQueued(func(Paid) *Terse { return nil })
	_ = laravel.ListenQueued(func(Paid) queue.Job { return nil })

	// These are no jobs of an application.
	_ = Settings{Jobs: []any{User{}}}
	_ = Settings{Jobs: Jobs}
	_, _ = queue.New(queue.Config{Jobs: []any{User{}}})
}
