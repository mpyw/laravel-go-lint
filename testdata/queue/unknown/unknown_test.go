package unknown

import (
	"context"

	"go.laravel.com"
	"go.laravel.com/queue"
)

// What a test lists or dispatches has no report.
func inTest(ctx context.Context) laravel.Options {
	_, _ = queue.Dispatch(ctx, &Tried{})

	return laravel.Options{Jobs: []any{Tested{}}}
}

var _ = inTest
