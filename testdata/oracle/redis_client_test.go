package oracle_test

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"testing"

	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/redis"

	"example.com/app/infra/closed"
	"example.com/app/infra/replaced"
	"example.com/app/infra/swapped/freed"
)

// TestAClosedClientFailsEveryLaterCommand runs each case of the packages closed,
// replaced, and freed on an application of its own, and then sends a command on each of
// its two Redis connections. After a case with a want, one of them must be closed,
// and after no other. No server listens, so a command on an open client fails to
// connect.
func TestAClosedClientFailsEveryLaterCommand(t *testing.T) {
	for _, c := range slices.Concat(closed.Clients, replaced.Clients, freed.Clients) {
		file, line := placeOf(c)
		t.Run(fmt.Sprint(line), func(t *testing.T) {
			cfg := appConfig()
			server := config.RedisConnection{URL: "redis://127.0.0.1:1?max_retries=-1&dial_timeout=100ms"}
			cfg.Redis.Connections = map[string]config.RedisConnection{"default": server, "views": server}
			app, err := laravel.New(laravel.Options{Config: cfg, Drivers: []db.Driver{sqlite.Driver}, Logger: slog.New(slog.DiscardHandler)})
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = app.Close() }()
			ctx := app.Context(context.Background())
			c(ctx)
			reported := len(wantsWithin(t, file, line)) > 0
			isClosed := false
			for _, name := range []string{"default", "views"} {
				err := redis.Connection(ctx, name).Ping(ctx).Err()
				// go-redis's own error, which doesn't say who closed the client.
				isClosed = isClosed || err.Error() == "redis: client is closed"
			}
			if isClosed != reported {
				t.Errorf("a connection is closed: %t, and an analyzer says that one is: %t", isClosed, reported)
			}
		})
	}
}
