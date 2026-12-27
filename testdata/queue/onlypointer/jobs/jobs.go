// Package jobs holds jobs and callbacks that its list has as pointers.
package jobs

import (
	"context"

	"go.laravel.com/queue"
)

// Mail runs as a pointer only.
type Mail struct{}

// Handle runs the job.
func (*Mail) Handle(context.Context) error { return nil }

// Import runs in both forms, and its options and its middleware are those of the pointer.
type Import struct{}

// Handle runs the job.
func (Import) Handle(context.Context) error { return nil }

// Middleware is that of the job.
func (*Import) Middleware() []queue.Middleware { return nil }

// JobOptions are those of the job.
func (*Import) JobOptions() queue.Options { return queue.Options{Tries: 2} }

// Ended runs when the jobs of a batch have run, as a pointer only.
type Ended struct{}

// Then runs the callback.
func (*Ended) Then(context.Context) error { return nil }

// Settled runs when a batch has ended, and its pointer when a job has failed.
type Settled struct{}

// Finally runs the callback.
func (Settled) Finally(context.Context) error { return nil }

// Catch runs the callback.
func (*Settled) Catch(context.Context, error) error { return nil }

// Both is listed in both forms, in two lists.
type Both struct{}

// Handle runs the job.
func (*Both) Handle(context.Context) error { return nil }

// All is a list as make:job writes it, and Before an older one.
var (
	All    = []any{&Mail{}, &Import{}, &Ended{}, &Settled{}, &Both{}}
	Before = []any{Both{}}
)
