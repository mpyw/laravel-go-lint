// Package freed closes the client of a connection that another package replaces, for
// redisclient. The Close is right, and has no report. The oracle runs each case of Clients,
// as it does those of package replaced.
package freed

import (
	"context"

	"go.laravel.com/redis"

	"example.com/app/infra/swapped/nightly"
)

// Clients each let nightly replace a connection, and close the client that it had.
var Clients = []func(ctx context.Context){
	func(ctx context.Context) {
		old := redis.Connection(ctx, "views")
		nightly.Run(ctx)
		_ = old.Close()
	},
}
