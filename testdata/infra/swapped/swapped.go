// Package swapped replaces a connection for the packages that import it, for
// redisclient.
package swapped

import (
	"context"

	"go.laravel.com/config"
	"go.laravel.com/redis"
)

// Swap gives the connection called views another client, and leaves the one that it had
// open.
func Swap(ctx context.Context) {
	redis.Manager(ctx).Add("views", config.RedisConnection{URL: "redis://127.0.0.1:2?max_retries=-1&dial_timeout=100ms"})
}
