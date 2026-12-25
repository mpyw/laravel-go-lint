// Command daemon closes clients at the end of main, which closes them anyway.
package main

import (
	"context"

	"go.laravel.com/redis"
)

type server struct{ ctx context.Context }

// main isn't a method.
func (s server) main() {
	_ = redis.From(s.ctx).Close() // want `^every later command on this Redis connection fails, since this Close closes the client that the application shares: remove the Close$`
}

func main() {
	ctx := context.Background()
	defer redis.From(ctx).Close()
	func() { _ = redis.Connection(ctx, "views").Close() }()
	server{ctx}.main()
}

func stop(ctx context.Context) {
	_ = redis.From(ctx).Close() // want `^every later command on this Redis connection fails, since this Close closes the client that the application shares: remove the Close$`
}
