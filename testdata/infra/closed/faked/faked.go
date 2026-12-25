// Package faked replaces the client of a connection, and only a test of the command daemon
// imports it. So it hides no report of the program.
package faked

import (
	"context"

	"go.laravel.com/config"
	"go.laravel.com/redis"
)

// Replace replaces the default connection.
func Replace(ctx context.Context) {
	redis.Manager(ctx).Add("default", config.RedisConnection{})
}
