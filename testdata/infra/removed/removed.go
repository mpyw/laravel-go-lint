// Package removed takes a connection out of the registry in a helper, for
// redisclient, which then leaves each Close of the package alone. The oracle
// doesn't run it.
package removed

import (
	"context"

	"go.laravel.com/redis"
)

func drop(ctx context.Context) error {
	remove := redis.Manager(ctx).Remove

	return remove("reports")
}

// Clients close a client that drop may have taken out of the registry.
var Clients = []func(ctx context.Context){
	func(ctx context.Context) {
		old := redis.Connection(ctx, "reports")
		_ = drop(ctx)
		_ = old.Close()
	},
}
