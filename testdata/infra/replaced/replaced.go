// Package replaced frees the client of a connection that it replaces, for
// redisclient. Add leaves that client open, so the Close is right and has no
// report. The oracle runs each case of Clients, and sends a command on each
// connection after it, which must reach a client that is open.
package replaced

import (
	"context"

	"go.laravel.com/config"
	"go.laravel.com/redis"
)

// server has other settings than those of the connections, so that Add replaces
// the client.
var server = config.RedisConnection{URL: "redis://127.0.0.1:2?max_retries=-1&dial_timeout=100ms"}

// Clients each replace a connection, and close the client that it had.
var Clients = []func(ctx context.Context){
	func(ctx context.Context) {
		old := redis.Connection(ctx, "views")
		redis.Manager(ctx).Add("views", server)
		_ = old.Close()
	},
}
