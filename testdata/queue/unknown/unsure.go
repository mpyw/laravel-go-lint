package unknown

import (
	"context"

	"go.laravel.com"
	"go.laravel.com/queue"
)

// An application may know these in the form that they are dispatched in, or their
// lists aren't read.
type (
	Titled     struct{}
	Both       struct{}
	Heard      struct{}
	Tested     struct{}
	Tried      struct{}
	Box[T any] struct{ Value T }
	Assigned   struct{}
	Missing    struct{}
)

// Handle runs the job.
func (Titled) Handle(context.Context) error { return nil }

// JobName names the pointer only, so an application may know both forms.
func (*Titled) JobName() string { return "titled" }

// Handle runs the job.
func (Both) Handle(context.Context) error { return nil }

// Handle runs the job.
func (Heard) Handle(context.Context) error { return nil }

// Handle runs the job.
func (Tested) Handle(context.Context) error { return nil }

// Handle runs the job.
func (Tried) Handle(context.Context) error { return nil }

// Handle runs the job.
func (Box[T]) Handle(context.Context) error { return nil }

// Handle runs the job.
func (Assigned) Handle(context.Context) error { return nil }

// Handle runs the job.
func (Missing) Handle(context.Context) error { return nil }

// A Paid is an event.
type Paid struct{}

// More is given to an application.
var More = []any{Titled{}, Both{}, Heard{}, Box[int]{}, Tried{}}

// Kept isn't.
var Kept = []any{Missing{}}

// Unsure has no report.
func Unsure(ctx context.Context) {
	type local struct{ Both }
	_ = laravel.Options{Jobs: More}
	_ = laravel.Options{Jobs: []any{&Both{}, local{}}}
	_ = laravel.ListenQueued(func(Paid) *Heard { return nil })
	var options laravel.Options
	options.Jobs = []any{Assigned{}}

	_, _ = queue.Dispatch(ctx, &Titled{})
	_, _ = queue.Dispatch(ctx, &Both{})
	_, _ = queue.Dispatch(ctx, Both{})
	_, _ = queue.Dispatch(ctx, &Heard{})
	_, _ = queue.Dispatch(ctx, &Box[int]{})
	_, _ = queue.Dispatch(ctx, &local{})
	_, _ = queue.Dispatch(ctx, &Assigned{})
	_, _ = queue.Dispatch(ctx, &Missing{})
	_, _ = queue.Dispatch(ctx, &Tested{})
}
