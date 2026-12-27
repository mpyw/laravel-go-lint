package callback

import (
	"context"

	"go.laravel.com/queue"
)

// Bare is no job and no callback.
type Bare struct{}

// Unsure are the callbacks that have no report. The boot stops for the types, or the
// application doesn't know them, or their type isn't known.
func Unsure(ctx context.Context, callback any) {
	_, _ = queue.NewBatch(Import{}).Then(Bare{}, callback).Dispatch(ctx)
	generic[int](ctx)
}

func generic[T any](ctx context.Context) {
	type local struct{ Finished }
	_, _ = queue.NewBatch(Import{}).Catch(local{}).Dispatch(ctx)
	_, _ = queue.NewChain(Import{}).Catch(local{}).Dispatch(ctx)
	// Only the pointer of this one has the method.
	type half struct{ Ended }
	_, _ = queue.NewBatch(Import{}).Then(half{}).Dispatch(ctx)
}
