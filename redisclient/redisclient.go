// Package redisclient defines an analyzer that reports a Close of a Redis client
// that go.laravel.com/redis shares among its callers, such as
// defer redis.From(r).Close(). Each later command on the connection fails, also
// those of the cache and the sessions that are kept there, with go-redis's own
// error, which doesn't say who closed the client.
package redisclient

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/infra/redis"
)

// Analyzer reports a Close of a Redis client that the application shares.
var Analyzer = &analysis.Analyzer{
	Name:     "redisclient",
	Doc:      "report a Close of a client from redis.From, redis.Connection, or the application's redis.Connections, which every caller shares, so that each later command on it fails",
	URL:      "https://mpyw.github.io/laravel-go-lint/latest/cache/#redisclient",
	Requires: []*analysis.Analyzer{inspect.Analyzer, redis.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		redis.Run(pass)

		return nil, nil
	},
}
