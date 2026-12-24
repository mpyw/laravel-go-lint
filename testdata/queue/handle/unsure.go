package handle

import (
	"context"

	"go.laravel.com"
	"go.laravel.com/queue"
	"go.laravel.com/schedule"
)

// A Runner is what a job is.
type Runner interface {
	Handle(ctx context.Context) error
}

// A Mailer has a method with the name of one of the queue's.
type Mailer struct{}

// Dispatch takes anything.
func (Mailer) Dispatch(context.Context, any) {}

func next() (context.Context, any) { return context.Background(), Pointed{} }

func all() (*queue.Queue, context.Context, any) { return nil, context.Background(), Pointed{} }

func pair() (Pointed, Pointed) { return Pointed{}, Pointed{} }

func generic[T any](ctx context.Context, value T) {
	type local struct{ Value T }
	_, _ = queue.Dispatch(ctx, value)
	_, _ = queue.Dispatch(ctx, Box[T]{})
	_, _ = queue.Bulk(ctx, []T{value})
	_, _ = queue.Dispatch(ctx, local{})
}

// Unsure are calls that may give the queue a job that it can run, or that say
// something else. The framework fails on most of them.
func Unsure(ctx context.Context, job any, runner Runner, jobs []any) {
	_, _ = queue.Dispatch(ctx, job)
	_, _ = queue.Dispatch(ctx, runner)
	_, _ = queue.Dispatch(ctx, any(Pointed{}))
	_, _ = queue.Dispatch(ctx, nil)
	_, _ = queue.Dispatch(next())
	_, _ = (*queue.Queue).Dispatch(all())
	_, _ = queue.Bulk(ctx, jobs...)
	_, _ = queue.Bulk(ctx, []Runner{runner})
	_ = queue.NewChain(pair())

	// They are dispatched with their own method, and nested wrongly here.
	_, _ = queue.Dispatch(ctx, queue.NewChain(Send{}))
	_, _ = queue.Dispatch(ctx, queue.NewBatch(Send{}))

	// A callback isn't a job, and has a method of its own.
	_ = queue.NewBatch(Send{}).Then(Pointed{})

	// The schedule of a test may dispatch its jobs in any way.
	s := schedule.New(schedule.Config{Dispatch: func(context.Context, any, string, string) error { return nil }})
	s.Job(Pointed{})
	schedule.New(schedule.Config{}).Job(Pointed{})
	(*schedule.Schedule).Job(s, Pointed{})

	// A dispatch of the value has one report, though this has the pointer.
	_ = laravel.Options{Jobs: []any{&Pointed{}, &ThenBatch{}}}

	dispatch := queue.Dispatch
	_, _ = dispatch(ctx, Pointed{})
	Mailer{}.Dispatch(ctx, Pointed{})
	generic(ctx, 1)
}
