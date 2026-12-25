// Package closed holds Redis clients that are closed, for redisclient. The wants
// are in our words, since the framework says nothing. The oracle runs each case of
// Clients, and sends a command on the default connection after it. One with a want
// must find that connection, or the one called views, closed.
package closed

import (
	"context"
	"io"

	"go.laravel.com/config"
	"go.laravel.com/redis"
)

type closer struct{}

func (closer) Close() error { return nil }

type holder struct{ client redis.Client }

var kept redis.Client

var configured config.Redis

func open() redis.Client { return nil }

func views(ctx context.Context) redis.Client { return redis.Connection(ctx, "views") }

// Clients each use a client.
var Clients = []func(ctx context.Context){
	func(ctx context.Context) { _ = redis.From(ctx).Close() },                // want `^every later command on this Redis connection fails, since this Close closes the client that the application shares: remove the Close$`
	func(ctx context.Context) { _ = redis.Connection(ctx, "views").Close() }, // want `^every later command on this Redis connection fails, since this Close closes the client that the application shares: remove the Close$`
	func(ctx context.Context) {
		client := redis.From(ctx)
		defer client.Close() // want `^every later command on this Redis connection fails, since this Close closes the client that the application shares: remove the Close$`
	},
	func(ctx context.Context) {
		var client = redis.Connection(ctx, "views")
		defer func() {
			_ = client.Close() // want `^every later command on this Redis connection fails, since this Close closes the client that the application shares: remove the Close$`
		}()
	},
	func(ctx context.Context) {
		client, err := redis.Manager(ctx).Client("views")
		if err != nil {
			panic(err)
		}
		_ = client.Close() // want `^every later command on this Redis connection fails, since this Close closes the client that the application shares: remove the Close$`
	},
	func(ctx context.Context) {
		registry := redis.Manager(ctx)
		client, _ := registry.Client("views")
		_ = client.Close() // want `^every later command on this Redis connection fails, since this Close closes the client that the application shares: remove the Close$`
	},
	func(ctx context.Context) {
		var client redis.Client
		if ctx != nil {
			client = redis.From(ctx)
		} else {
			client = redis.Connection(ctx, "views")
		}
		_ = client.Close() // want `^every later command on this Redis connection fails, since this Close closes the client that the application shares: remove the Close$`
	},
	func(ctx context.Context) {
		client := redis.From(ctx)
		again := client
		client = again
		_ = again.Close() // want `^every later command on this Redis connection fails, since this Close closes the client that the application shares: remove the Close$`
	},
	func(ctx context.Context) {
		var client io.Closer = redis.From(ctx)
		_ = client.Close() // want `^every later command on this Redis connection fails, since this Close closes the client that the application shares: remove the Close$`
	},
	func(ctx context.Context) { _ = redis.From(ctx).(io.Closer).Close() }, // want `^every later command on this Redis connection fails, since this Close closes the client that the application shares: remove the Close$`
	func(ctx context.Context) { _ = io.Closer(redis.From(ctx)).Close() },  // want `^every later command on this Redis connection fails, since this Close closes the client that the application shares: remove the Close$`
	func(ctx context.Context) {
		client, ok := redis.From(ctx).(io.Closer)
		if ok {
			_ = client.Close() // want `^every later command on this Redis connection fails, since this Close closes the client that the application shares: remove the Close$`
		}
	},
	func(ctx context.Context) {
		client, other := redis.From(ctx), redis.Connection(ctx, "views")
		_ = (other).Close() // want `^every later command on this Redis connection fails, since this Close closes the client that the application shares: remove the Close$`
		_ = client.Close()  // want `^every later command on this Redis connection fails, since this Close closes the client that the application shares: remove the Close$`
	},

	// Not a client that is certain to be shared.
	func(ctx context.Context) { _ = closer{}.Close() },
	func(ctx context.Context) {
		var client closer
		_ = client.Close()
	},
	func(ctx context.Context) { redis.From(ctx).Ping(ctx) },
	func(ctx context.Context) {
		// The method value is kept, and not called.
		closeLater := redis.From(ctx).Close
		_ = closeLater
	},
	func(ctx context.Context) {
		pubsub := redis.From(ctx).Subscribe(ctx, "news")
		_ = pubsub.Close()
	},
	func(ctx context.Context) {
		for _, client := range []redis.Client{redis.From(ctx)} {
			client.Ping(ctx)
		}
		var client redis.Client
		if client != nil {
			_ = client.Close()
		}
	},
}

func replace(client *redis.Client) {}

// Unsure are closes that the analyzer leaves alone. The oracle doesn't run them.
var Unsure = []func(ctx context.Context){
	// Another client may be there by the time of the Close.
	func(ctx context.Context) {
		client := redis.From(ctx)
		if ctx == nil {
			client = open()
		}
		if client != nil {
			_ = client.Close()
		}
	},
	func(ctx context.Context) {
		client := redis.From(ctx)
		replace(&client)
		if client != nil {
			_ = client.Close()
		}
	},
	func(ctx context.Context) { _ = views(ctx).Close() },
	func(ctx context.Context) {
		client := views(ctx)
		_ = client.Close()
	},
	func(ctx context.Context) {
		kept = redis.From(ctx)
		_ = kept.Close()
	},
	func(ctx context.Context) {
		h := holder{redis.From(ctx)}
		_ = h.client.Close()
	},
	func(ctx context.Context) {
		clients := map[string]redis.Client{"a": redis.From(ctx)}
		client, ok := clients["a"]
		if ok {
			_ = client.Close()
		}
	},
	func(ctx context.Context) {
		var client redis.Client
		for _, client = range []redis.Client{redis.From(ctx)} {
		}
		client = redis.From(ctx)
		_ = client.Close()
	},
	func(ctx context.Context) {
		// A registry of the code's own isn't the application's.
		registry := redis.New(configured)
		client, _ := registry.Client("default")
		_ = client.Close()
		_ = registry.Close()
	},
	func(ctx context.Context) { _ = redis.Manager(ctx).Close() },
	func(ctx context.Context) {
		client, err := redis.Manager(ctx).Client("views")
		_, _ = client, err
		_ = closeAll(err)
	},
}

func closeAll(error) error { return nil }

// failed closes the error of a registry's lookup, which is no client.
func failed(ctx context.Context) {
	_, err := redis.Manager(ctx).Client("views")
	if closing, ok := err.(io.Closer); ok {
		_ = closing.Close()
	}
}

// given has a client that its caller made.
func given(client redis.Client) {
	_ = client.Close()
	client = redis.From(context.Background())
	_ = client.Close()
}

// results has a named result, which starts with nil, and may be set by a return.
func results(ctx context.Context) (client redis.Client) {
	client = redis.From(ctx)
	defer func() { _ = client.Close() }()

	return open()
}

// ofType asserts and converts to types that aren't known.
func ofType[T io.Closer](ctx context.Context) {
	if client, ok := redis.From(ctx).(T); ok {
		_ = client.Close() // want `^every later command on this Redis connection fails, since this Close closes the client that the application shares: remove the Close$`
	}
}
