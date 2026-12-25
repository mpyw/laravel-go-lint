package callback

import (
	"context"

	"go.laravel.com/queue"
)

// Bare is no job and no callback, and neither is the value of a Loose.
type (
	Bare  struct{}
	Loose struct{}
)

// Then runs the callback.
func (*Loose) Then(context.Context) error { return nil }

// Mixed has a Catch that takes no error, on its pointer.
type Mixed struct{}

// Then runs the callback.
func (Mixed) Then(context.Context) error { return nil }

// Catch runs the callback.
func (*Mixed) Catch(context.Context) error { return nil }

// Unsure are the callbacks that have no report. The boot stops for the types, or the
// application doesn't know them, or their type isn't known.
func Unsure(ctx context.Context, callback any) {
	_, _ = queue.NewBatch(Import{}).Then(Bare{}, Loose{}, callback).Dispatch(ctx)
	_, _ = queue.NewBatch(Import{}).Catch(Mixed{}).Dispatch(ctx)
	generic[int](ctx)
}

func generic[T any](ctx context.Context) {
	type local struct{ Finished }
	_, _ = queue.NewBatch(Import{}).Catch(local{}).Dispatch(ctx)
	_, _ = queue.NewChain(Import{}).Catch(local{}).Dispatch(ctx)
}
