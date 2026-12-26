// Package unread holds the cases of the options that only matter to a job that runs
// again. Each job fails each time that it runs.
package unread

import (
	"context"
	"errors"
	"time"

	"go.laravel.com/queue"
)

// Runs counts the runs of the jobs.
var Runs int

// A Failing is a job that fails.
type Failing struct{}

// Handle runs the job.
func (Failing) Handle(context.Context) error {
	Runs++

	return errors.New("no")
}

// These have a single try.
type (
	Waiting  struct{ Failing }
	Single   struct{ Failing }
	Counting struct{ Failing }
	Zero     struct{ Failing }
	Either   struct {
		Failing
		Big bool
	}
	Named struct {
		Failing
		Seconds int64
	}
)

// JobOptions says nothing of the tries.
func (Waiting) JobOptions() queue.Options {
	return queue.Options{Backoff: []time.Duration{10 * time.Second}} // want `^this Backoff is never used, since these options allow a single try: set Tries to 2 or more$`
}

// JobOptions gives the job one try.
func (*Single) JobOptions() queue.Options {
	return (queue.Options{Queue: "slow", Tries: 1, Backoff: []time.Duration{time.Second, time.Minute}}) // want `^this Backoff is never used, since these options allow a single try: set Tries to 2 or more`
}

// JobOptions allows three errors.
func (Counting) JobOptions() queue.Options {
	return queue.Options{MaxErrors: 3} // want `^this MaxErrors does nothing, since these options allow a single try: set Tries to 3 or more$`
}

// JobOptions has both.
func (Zero) JobOptions() queue.Options {
	return queue.Options{
		Tries:     0,
		RetryFor:  0,
		Backoff:   []time.Duration{time.Second}, // want `^this Backoff is never used, since these options allow a single try: set Tries to 2 or more`
		MaxErrors: 2,                            // want `^this MaxErrors does nothing, since these options allow a single try: set Tries to 2 or more`
	}
}

// JobOptions gives only a big job its tries.
func (j Either) JobOptions() queue.Options {
	if j.Big {
		return queue.Options{Tries: 3, Backoff: []time.Duration{time.Second}}
	}

	return queue.Options{Backoff: []time.Duration{time.Second}} // want `^this Backoff is never used, since these options allow a single try: set Tries to 2 or more`
}

// JobOptions waits as long as the job says.
func (j Named) JobOptions() queue.Options {
	return queue.Options{Backoff: every(j.Seconds)} // want `^this Backoff is never used, since these options allow a single try: set Tries to 2 or more`
}

func every(seconds int64) []time.Duration {
	return []time.Duration{time.Duration(seconds) * time.Second}
}

// These run again.
type (
	Tried    struct{ Failing }
	Windowed struct{ Failing }
	Chosen   struct {
		Failing
		Tries int
	}
	Lasting struct{ Failing }
	Changed struct{ Failing }
)

// JobOptions gives the job its tries.
func (Tried) JobOptions() queue.Options {
	return queue.Options{Tries: 3, MaxErrors: 3, Backoff: []time.Duration{time.Second}}
}

// JobOptions gives the job an hour.
func (Windowed) JobOptions() queue.Options {
	return queue.Options{RetryFor: time.Hour, MaxErrors: 3, Backoff: []time.Duration{time.Second}}
}

// JobOptions depends on the job.
func (j Chosen) JobOptions() queue.Options {
	return queue.Options{Tries: j.Tries, Backoff: []time.Duration{time.Second}}
}

// JobOptions depends on a function.
func (Lasting) JobOptions() queue.Options {
	return queue.Options{RetryFor: hours(1), Backoff: []time.Duration{time.Second}}
}

func hours(n int) time.Duration { return time.Duration(n) * time.Hour }

// JobOptions changes a literal.
func (Changed) JobOptions() queue.Options {
	options := queue.Options{Backoff: []time.Duration{time.Second}}
	options.Tries = 3

	return options
}
