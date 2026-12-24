package stepped

import (
	"context"
	"time"

	"go.laravel.com"
	"go.laravel.com/workflow"
)

// A Pointed has no Handle method when it is a value. The analyzer of workflows reports
// it.
type Pointed struct{ Grace time.Duration }

// Handle runs the workflow.
func (*Pointed) Handle(*workflow.Run) error { return nil }

// Finish isn't called by the framework.
func (*Pointed) Finish(*workflow.Run) (time.Duration, error) { return 0, nil }

// A Terse has a Failed method that stops the boot, so no run returns.
type Terse struct{ Grace time.Duration }

// Handle runs the workflow.
func (Terse) Handle(*workflow.Run) (time.Duration, error) { return 0, nil }

// Failed takes no context.
func (Terse) Failed(error) error { return nil }

// A Hand isn't a workflow.
type Hand struct{}

// Handle takes something else.
func (Hand) Handle(string) (time.Duration, error) { return 0, nil }

// Handle is a function.
func Handle(*workflow.Run) (time.Duration, error) { return 0, nil }

// A Box is generic.
type Box[T any] struct{ Value T }

// Handle returns what the box holds.
func (b Box[T]) Handle(run *workflow.Run) (T, error) {
	return run.Step("value", func(context.Context) (T, error) { return b.Value, nil })
}

func resume(ctx context.Context) (context.Context, workflow.Token[time.Duration], time.Duration) {
	return ctx, "answer", time.Hour
}

// Unsure are calls that may store what can be read back, that fail for another reason
// first, or whose mistake isn't read.
func Unsure(ctx context.Context, run *workflow.Run, flow any, trials chan *Trial) laravel.Options {
	_, _ = workflow.Start(ctx, flow)
	_, _ = workflow.Start(ctx, <-trials)
	_, _ = workflow.Start(ctx, Pointed{})
	_, _ = workflow.Start(ctx, Terse{})
	_, _ = workflow.Start(ctx, Box[*time.Duration]{})

	// The step may give a nil.
	_, _ = run.Step("sender", func(context.Context) (Sender, error) { return Mail{}, nil })
	// Only the type of a result is read.
	_, _ = run.Step("answer", func(context.Context) (Answer, error) { return Answer{by: "a"}, nil })

	_, _ = workflow.Resume(resume(ctx))
	_, _ = workflow.Resume[any](ctx, "answer", time.Hour)
	_, _ = workflow.Resume[Sender](ctx, "answer", Mail{})
	start := workflow.Start
	_, _ = start(ctx, Trial{})

	return laravel.Options{Workflows: []any{Trial{}}}
}
