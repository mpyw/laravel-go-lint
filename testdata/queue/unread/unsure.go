package unread

import (
	"context"
	"time"

	"go.laravel.com/queue"
)

// These have options that do nothing, but none that says more than the queue does, or
// they are changed where nobody sees it here.
type (
	Plain    struct{ Failing }
	Base     struct{ Failing }
	Extended struct{ Base }
	Handed   struct{ Failing }
	Odd      struct{}
	Kept     struct{ Options queue.Options }
	Between  struct{ Failing }
	Styled   struct{ Failing }
	Assigned struct{ Failing }
)

// JobOptions says what is true without it: no wait, and one error.
func (Plain) JobOptions() queue.Options {
	if Runs > 0 {
		return queue.Options{Backoff: nil, MaxErrors: 1}
	}

	return queue.Options{Backoff: []time.Duration{}, MaxErrors: Runs}
}

// Defaults aren't the job's own.
func (Plain) Defaults() queue.Options {
	return queue.Options{Backoff: []time.Duration{time.Second}}
}

// JobOptions returns its result by name.
func (Assigned) JobOptions() (options queue.Options) {
	options.Backoff = []time.Duration{time.Second}

	return
}

// JobOptions is for the types that embed a Base.
func (Base) JobOptions() queue.Options {
	return queue.Options{Backoff: []time.Duration{time.Second}}
}

// JobOptions adds the tries.
func (e Extended) JobOptions() queue.Options {
	options := e.Base.JobOptions()
	options.Tries = 3

	return options
}

var waiting = queue.Options{Backoff: []time.Duration{time.Second}}

// JobOptions returns a variable.
func (Handed) JobOptions() queue.Options { return waiting }

// JobOptions isn't the framework's.
func (Odd) JobOptions() (queue.Options, error) {
	return queue.Options{Backoff: []time.Duration{time.Second}}, nil
}

// Handle runs the job.
func (Kept) Handle(context.Context) error { return nil }

// JobOptions returns what the job was dispatched with.
func (k Kept) JobOptions() queue.Options { return k.Options }

var _ = Kept{queue.Options{Backoff: []time.Duration{time.Second}}}

// JobOptions has a function that returns other options.
func (Between) JobOptions() queue.Options {
	options := func() queue.Options {
		return queue.Options{Backoff: []time.Duration{time.Second}}
	}()
	options.Tries = 3

	return options
}

// JobOptions returns nothing that the queue reads.
func (Styled) JobOptions() map[string]int { return map[string]int{"Backoff": 1} }

// JobOptions is a function, not a method.
func JobOptions() queue.Options {
	return queue.Options{Backoff: []time.Duration{time.Second}}
}
