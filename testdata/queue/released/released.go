// Package released holds the cases of the jobs that ask to run again with
// queue.Release. Each of those with a report never does.
package released

import (
	"context"
	"time"

	"go.laravel.com/queue"
)

// Releases counts the releases that the jobs asked for.
var Releases int

// soon notes a release.
func soon() time.Duration {
	Releases++

	return 0
}

// A Wait has no options.
type Wait struct{ Uploaded bool }

// Handle runs the job.
func (j Wait) Handle(context.Context) error {
	if !j.Uploaded {
		return queue.Release(soon()) // want `^released\.Wait never runs again after this release, since a job has a single try by default: declare JobOptions\(\) queue\.Options on released\.Wait, and return a RetryFor, such as time\.Hour$`
	}

	return nil
}

// An Only has a single try.
type Only struct{}

// Handle runs the job.
func (Only) Handle(context.Context) error {
	return (queue.Release(soon())) // want `^released\.Only never runs again after this release, since its JobOptions method allows a single try: set RetryFor there, such as time\.Hour$`
}

// JobOptions gives the job one try.
func (Only) JobOptions() queue.Options {
	return queue.Options{Queue: "slow", Tries: 1, MaxErrors: 3}
}

// Once is embedded for its options.
type Once struct{}

// JobOptions gives the job one try.
func (Once) JobOptions() queue.Options { return queue.Options{Tries: 1} }

// A Borrowed gets its options from a Once.
type Borrowed struct{ Once }

// Handle runs the job.
func (Borrowed) Handle(context.Context) error {
	return queue.Release(soon()) // want `released\.Borrowed never runs again after this release, since its JobOptions method allows a single try: set RetryFor in that of released\.Once, such as time\.Hour$`
}

// A Reset has the zero value of each option.
type Reset struct{}

// Handle runs the job.
func (*Reset) Handle(context.Context) error {
	return queue.Release(soon()) // want `\*released\.Reset never runs again after this release, since its JobOptions method allows a single try: set RetryFor there, such as time\.Hour`
}

// JobOptions sets nothing.
func (*Reset) JobOptions() queue.Options {
	return queue.Options{Tries: 0, RetryFor: 0 * time.Second}
}

// A Blank names the options that it returns, and sets none.
type Blank struct{}

// Handle runs the job.
func (Blank) Handle(context.Context) error {
	return queue.Release(soon()) // want `^released\.Blank never runs again after this release, since its JobOptions method allows a single try: set RetryFor there, such as time\.Hour$`
}

// JobOptions returns the zero value.
func (Blank) JobOptions() (options queue.Options) { return }

// A Later may release itself in two places, and has one report.
type Later struct{ Early bool }

// Handle runs the job.
func (j Later) Handle(context.Context) error {
	defer func() { _ = recover() }()
	if j.Early {
		return queue.Release(soon()) // want `released\.Later never runs again after this release, since a job has a single try by default: declare JobOptions\(\) queue\.Options on released\.Later, and return a RetryFor, such as time\.Hour`
	}

	return queue.Release(soon())
}

// A Named has a name for its error.
type Named struct{}

// Handle runs the job.
func (Named) Handle(context.Context) (err error) {
	return queue.Release(soon()) // want `released\.Named never runs again after this release, since a job has a single try by default: declare JobOptions\(\) queue\.Options on released\.Named, and return a RetryFor, such as time\.Hour`
}

// A Chore is a part of the next two, which share one report.
type Chore struct{}

// Handle runs the job.
func (Chore) Handle(context.Context) error {
	return queue.Release(soon()) // want `released\.Weekly never runs again after this release, since a job has a single try by default: declare JobOptions\(\) queue\.Options on released\.Weekly, and return a RetryFor, such as time\.Hour`
}

// These run a Chore. The last has the tries for it.
type (
	Weekly  struct{ Chore }
	Nightly struct{ Chore }
	Hourly  struct{ Chore }
)

// JobOptions gives the job three tries.
func (Hourly) JobOptions() queue.Options { return queue.Options{Tries: 3} }

func hold(context.Context, func(context.Context) error) error { return queue.Release(soon()) }

func holdFor(int64) queue.Middleware {
	return func(context.Context, func(context.Context) error) error { return queue.Release(soon()) }
}

func through(ctx context.Context, next func(context.Context) error) error { return next(ctx) }

// These have a middleware that releases them.
type (
	Held    struct{}
	HeldFor struct{ UserID int64 }
	HeldIn  struct{}
	Patient struct{}
)

// Handle runs the job.
func (Held) Handle(context.Context) error { return nil }

// Middleware holds the job.
func (Held) Middleware() []queue.Middleware {
	return []queue.Middleware{hold, through} // want `^released\.Held never runs again after this middleware releases it, since a job has a single try by default: declare JobOptions\(\) queue\.Options on released\.Held, and return a RetryFor, such as time\.Hour$`
}

// Handle runs the job.
func (HeldFor) Handle(context.Context) error { return nil }

// Middleware holds the job.
func (j HeldFor) Middleware() []queue.Middleware {
	return []queue.Middleware{holdFor(j.UserID)} // want `released\.HeldFor never runs again after this middleware releases it, since a job has a single try by default: declare JobOptions\(\) queue\.Options on released\.HeldFor, and return a RetryFor, such as time\.Hour`
}

// Handle runs the job.
func (HeldIn) Handle(context.Context) error { return nil }

// Middleware holds the job, in the function of a literal, which starts a case of its own.
func (HeldIn) Middleware() []queue.Middleware {
	return []queue.Middleware{func(ctx context.Context, next func(context.Context) error) error { // want `released\.HeldIn never runs again after this middleware releases it, since a job has a single try by default: declare JobOptions\(\) queue\.Options on released\.HeldIn, and return a RetryFor, such as time\.Hour`
		return queue.Release(soon())
	}}
}

// Handle runs the job.
func (Patient) Handle(context.Context) error { return nil }

// Middleware holds the job.
func (Patient) Middleware() []queue.Middleware { return []queue.Middleware{hold} }

// JobOptions gives the job an hour.
func (Patient) JobOptions() queue.Options { return queue.Options{RetryFor: time.Hour} }

// The queue runs these again.
type (
	Retried  struct{}
	Windowed struct{}
	Endless  struct{}
	Chosen   struct{ Tries int }
	Lasting  struct{ Hours int64 }
	Built    struct{}
	Doubled  struct{}
)

// Handle runs the job.
func (Retried) Handle(context.Context) error { return queue.Release(soon()) }

// JobOptions gives the job two tries.
func (Retried) JobOptions() queue.Options { return queue.Options{Tries: 2} }

// Handle runs the job.
func (Windowed) Handle(context.Context) error { return queue.Release(soon()) }

// JobOptions gives the job an hour, whatever its tries.
func (Windowed) JobOptions() queue.Options {
	return queue.Options{Tries: 1, RetryFor: time.Hour}
}

// Handle runs the job.
func (Endless) Handle(context.Context) error { return queue.Release(soon()) }

// JobOptions has a window that never ends.
func (Endless) JobOptions() queue.Options { return queue.Options{RetryFor: -time.Hour} }

// Handle runs the job.
func (Chosen) Handle(context.Context) error { return queue.Release(soon()) }

// JobOptions depends on the job.
func (j Chosen) JobOptions() queue.Options { return queue.Options{Tries: j.Tries} }

// Handle runs the job.
func (Lasting) Handle(context.Context) error { return queue.Release(soon()) }

// JobOptions depends on the job.
func (j Lasting) JobOptions() queue.Options {
	return queue.Options{RetryFor: time.Duration(j.Hours) * time.Hour}
}

// Handle runs the job.
func (Built) Handle(context.Context) error { return queue.Release(soon()) }

// JobOptions returns a variable.
func (Built) JobOptions() queue.Options {
	options := queue.Options{}
	options.Tries = 3

	return options
}

// Handle runs the job.
func (Doubled) Handle(context.Context) error { return queue.Release(soon()) }

// Middleware runs a job that fails once more.
func (Doubled) Middleware() []queue.Middleware { return []queue.Middleware{twice} }

func twice(ctx context.Context, next func(context.Context) error) error {
	if err := next(ctx); err == nil {
		return nil
	}

	return next(ctx)
}

// All is a list as make:job writes it.
var All = []any{
	Wait{}, Only{}, Borrowed{}, &Reset{}, Blank{}, Named{}, Weekly{}, Nightly{}, Hourly{}, Held{}, HeldFor{}, HeldIn{}, Patient{},
	Retried{}, Windowed{}, Endless{}, Chosen{}, Lasting{}, Built{}, Doubled{},
}

// Send gives the queue a job that no list here has.
func Send(ctx context.Context) error {
	_, err := queue.Dispatch(ctx, Later{Early: true})

	return err
}

// A Case is a job, and the function that has the want on it, if any.
type Case struct {
	Job, At any
}

// Cases are the jobs of the list, and the one that Send dispatches.
var Cases = []Case{
	{Wait{}, Wait.Handle},
	{Only{}, Only.Handle},
	{Borrowed{}, Borrowed.Handle},
	{&Reset{}, (*Reset).Handle},
	{Blank{}, Blank.Handle},
	{Later{Early: true}, Later.Handle},
	{Named{}, Named.Handle},
	{Weekly{}, Chore.Handle},
	{Nightly{}, Chore.Handle},
	{Held{}, Held.Middleware},
	{HeldFor{}, HeldFor.Middleware},
	{HeldIn{}, HeldIn{}.Middleware()[0]},
	{Hourly{}, Hourly.JobOptions},
	{Patient{}, Patient.Middleware},
	{Retried{}, Retried.Handle},
	{Windowed{}, Windowed.Handle},
	{Endless{}, Endless.Handle},
	{Chosen{Tries: 2}, Chosen.Handle},
	{Lasting{Hours: 1}, Lasting.Handle},
	{Built{}, Built.Handle},
	{Doubled{}, Doubled.Handle},
}
