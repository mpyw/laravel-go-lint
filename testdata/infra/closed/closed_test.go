package closed

import (
	"context"
	"testing"

	"go.laravel.com/redis"
)

// A test may close a client to make its commands fail.
func TestClosed(t *testing.T) {
	ctx := context.Background()
	t.Skip()
	_ = redis.From(ctx).Close()
}
