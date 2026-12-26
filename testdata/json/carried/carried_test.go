package carried

import (
	"context"
	"testing"
	"time"

	"go.laravel.com/log"
	"go.laravel.com/queue"
)

// A fake records the job, and stores nothing. Nobody runs this.
func faked(t *testing.T, ctx context.Context) {
	_, _ = queue.Dispatch(log.WithHidden(ctx, "a", time.Second), Import{})
}
