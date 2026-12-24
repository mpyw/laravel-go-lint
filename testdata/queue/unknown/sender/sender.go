// Package sender dispatches jobs, which the package listing lists.
package sender

import (
	"context"

	"go.laravel.com"
	"go.laravel.com/queue"
)

// These can run in both forms.
type (
	Digest struct{ ID int64 }
	Alert  struct{ ID int64 }
	Fine   struct{ ID int64 }
	Mixed  struct{ ID int64 }
	Shared struct{ ID int64 }
	Often  struct{ ID int64 }
)

// Handle runs the job.
func (Digest) Handle(context.Context) error { return nil }

// Handle runs the job.
func (Alert) Handle(context.Context) error { return nil }

// Handle runs the job.
func (Fine) Handle(context.Context) error { return nil }

// Handle runs the job.
func (Mixed) Handle(context.Context) error { return nil }

// Handle runs the job.
func (Shared) Handle(context.Context) error { return nil }

// Handle runs the job.
func (Often) Handle(context.Context) error { return nil }

// All is a list as make:job writes it.
var All = []any{Digest{}, Fine{}}

// Cases are the dispatches. The place of one is in the report at the list.
var Cases = []func(ctx context.Context) error{
	func(ctx context.Context) error { return queue.DispatchSync(ctx, &Digest{ID: 1}) },
	func(ctx context.Context) error { return second(queue.Bulk(ctx, &Digest{ID: 2}, &Digest{ID: 3})) },
	func(ctx context.Context) error { return queue.DispatchSync(ctx, Alert{ID: 1}) },
	func(ctx context.Context) error { return queue.DispatchSync(ctx, Fine{ID: 1}) },
	func(ctx context.Context) error { return queue.DispatchSync(ctx, &Often{ID: 1}) },
	func(ctx context.Context) error { return queue.DispatchSync(ctx, &Often{ID: 2}) },
	func(ctx context.Context) error { return queue.DispatchSync(ctx, &Often{ID: 3}) },
	func(ctx context.Context) error { return queue.DispatchSync(ctx, &Often{ID: 4}) },
	func(ctx context.Context) error { return queue.DispatchSync(ctx, &Often{ID: 5}) },
}

func second[T any](_ T, err error) error { return err }

// Register lists a pointer for an application that installs this package.
func Register(app *laravel.Registrar) { app.Jobs(&Shared{}) }

// Share dispatches it.
func Share(ctx context.Context) error { return queue.DispatchSync(ctx, &Shared{ID: 1}) }

// Unsure dispatches a job in the form in which only one of two applications knows it.
func Unsure(ctx context.Context) error { return queue.DispatchSync(ctx, &Mixed{ID: 1}) }
