package enclosed

import (
	"context"

	"go.laravel.com"
	"go.laravel.com/queue"
)

func pair(context.Context) (*queue.Chain, error) { return nil, nil }

func added() (*queue.Attempt, *queue.Chain) { return nil, nil }

// Unsure are the chains and the batches that have no report.
func Unsure(ctx context.Context, steps []any, batches []*queue.PendingBatch, job any) {
	// A slice may be empty, and what an interface holds isn't known.
	_, _ = queue.NewBatch(batches).Dispatch(ctx)
	_, _ = queue.NewChain(steps...).Dispatch(ctx)
	_, _ = queue.NewChain(job).Dispatch(ctx)
	// Only a chain that is written out in the batch is read.
	chain := queue.NewChain(Import{}, queue.NewBatch(Index{}))
	_, _ = queue.NewBatch(chain, wrap(queue.NewChain(Import{}, queue.NewBatch(Index{})))).Dispatch(ctx)
	// The job may run in no batch.
	queue.AttemptOf(ctx).AppendToChain(queue.NewBatch(Index{}))
	// One call gives each argument.
	_ = queue.NewChain(pair(ctx))
	(*queue.Attempt).AddToBatch(added())
}

// Register lists a chain, which the boot refuses in other words.
func Register(app *laravel.Registrar) { app.Jobs(queue.NewChain(Import{})) }

func wrap(chain *queue.Chain) *queue.Chain { return chain }
