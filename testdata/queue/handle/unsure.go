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

// Bulk takes anything.
func (Mailer) Bulk(context.Context, ...any) {}

// A Slow has options that no dispatch finds, which has a report where the queue gets it.
type Slow struct{}

// Handle runs the job.
func (Slow) Handle(context.Context) error { return nil }

// JobOptions asks for more tries.
func (*Slow) JobOptions() queue.Options { return queue.Options{Tries: 5} }

func next() (context.Context, queue.Job) { return context.Background(), Slow{} }

func all() (*queue.Queue, context.Context, queue.Job) { return nil, context.Background(), Slow{} }

func pair() (Pointed, Pointed) { return Pointed{}, Pointed{} }

func generic[T any](ctx context.Context, value T) {
	type local struct{ Value T }
	_, _ = queue.Bulk(ctx, value, Box[T]{}, local{})
	_, _ = queue.Bulk(ctx, []T{value})
}

// Unsure are calls that may give the queue a job that it can run, or that say
// something else. The framework fails on most of them.
func Unsure(ctx context.Context, job any, runner Runner, jobs []any) {
	_, _ = queue.Bulk(ctx, job, any(Pointed{}), nil)
	_, _ = queue.Dispatch(ctx, runner)
	_, _ = queue.Dispatch(ctx, nil)
	_, _ = queue.Dispatch(next())
	_, _ = (*queue.Queue).Dispatch(all())
	_, _ = queue.Bulk(ctx, jobs...)
	_, _ = queue.Bulk(ctx, []Runner{runner})
	_ = queue.NewChain(pair())

	// A callback isn't a job, and has a method of its own.
	_ = queue.NewBatch(Send{}).Then(Pointed{})

	// The schedule of a test may dispatch its jobs in any way.
	s := schedule.New(schedule.Config{Dispatch: func(context.Context, queue.Job, string, string) error { return nil }})
	s.Job(Slow{})
	schedule.New(schedule.Config{}).Job(Slow{})
	(*schedule.Schedule).Job(s, Slow{})

	// A dispatch of the value has one report, though this has the pointer.
	_ = laravel.Options{Jobs: []any{&ThenBatch{}}}

	dispatch := queue.Bulk
	_, _ = dispatch(ctx, Pointed{})
	Mailer{}.Bulk(ctx, Pointed{})
	generic(ctx, 1)
}
