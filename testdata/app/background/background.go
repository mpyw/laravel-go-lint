// Package background holds background work that uses the request that started it,
// for the analyzer backgroundctx. The wants are in its own words, since the
// framework says nothing: what the work runs fails with "context canceled".
package background

import (
	"context"
	"time"

	"go.laravel.com"
	"go.laravel.com/cache"
	"go.laravel.com/db"
	"go.laravel.com/httpclient"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"example.com/app/app/shipping"
	"example.com/app/app/webhooks"
)

// Order is the model that the work reads and writes.
type Order struct {
	ID   int64
	Path string
}

// Sent waits until the response of the request is sent. The oracle sets it, and
// each work calls it first, in the function that has its want.
var Sent = func() {}

// URL answers any HTTP request. The oracle sets it.
var URL string

// Handlers start background work.
var Handlers = []web.Handler{
	func(r *web.Request) *web.Response {
		r.Background(func(ctx context.Context) error {
			Sent()

			return model.Create(r, &Order{}) // want `^r is canceled once the response is sent, and this work may still run then, so model\.Create fails: use ctx instead$`
		})

		return web.NoContent()
	},
	func(r *web.Request) *web.Response {
		r.Background(func(ctx context.Context) error {
			Sent()

			return model.Create(ctx, &Order{})
		})

		return web.NoContent()
	},
	func(r *web.Request) *web.Response {
		laravel.Background(r, func(ctx context.Context) error {
			Sent()
			_, err := httpclient.Get(r.Context(), URL) // want `^r\.Context\(\) is canceled once the response is sent, and this work may still run then, so httpclient\.Get fails: use ctx instead$`

			return err
		})

		return web.NoContent()
	},
	func(r *web.Request) *web.Response {
		laravel.Background(r, func(ctx context.Context) error {
			Sent()
			_, err := httpclient.Get(ctx, URL)

			return err
		})

		return web.NoContent()
	},
	// The work starts after the commit, and a rollback drops it.
	func(r *web.Request) *web.Response {
		err := db.Transaction(r, func(ctx context.Context) error {
			laravel.Background(ctx, func(ctx context.Context) error {
				Sent()
				_, err := db.Table("orders").Count(r) // want `^r is canceled once the response is sent, and this work may still run then, so db\.Query\.Count fails: use ctx instead$`

				return err
			})

			return model.Create(ctx, &Order{})
		})
		if err != nil {
			return web.Fail(err)
		}

		return web.NoContent()
	},
	func(r *web.Request) *web.Response {
		ctx := r.Context()
		r.Background(func(context.Context) error {
			Sent()

			return db.Transaction(
				ctx, // want `^ctx is canceled once the response is sent, and this work may still run then, so db\.Transaction fails: use the context that the function is given instead$`
				func(ctx context.Context) error { return model.Create(ctx, &Order{}) },
			)
		})

		return web.NoContent()
	},
	func(r *web.Request) *web.Response {
		(*web.Request).Background(r, func(_ context.Context) error {
			Sent()

			return webhooks.Send(r, URL) // want `^r is canceled once the response is sent, and this work may still run then, so httpclient\.Post in webhooks\.Send fails: use the context that the function is given instead$`
		})

		return web.NoContent()
	},
	func(r *web.Request) *web.Response {
		r.Background(func(ctx context.Context) error {
			Sent()

			return shipping.Announce(r, URL) // want `^r is canceled once the response is sent, and this work may still run then, so httpclient\.Post in shipping\.Announce fails: use ctx instead$`
		})

		return web.NoContent()
	},
	func(r *web.Request) *web.Response {
		client := &webhooks.Client{URL: URL}
		r.Background(func(ctx context.Context) error {
			Sent()

			return client.Send(r) // want `^r is canceled once the response is sent, and this work may still run then, so httpclient\.Post in webhooks\.Client\.Send fails: use ctx instead$`
		})

		return web.NoContent()
	},
	func(r *web.Request) *web.Response {
		r.Background(func(ctx context.Context) error {
			Sent()

			return save(1, r) // want `^r is canceled once the response is sent, and this work may still run then, so model\.Create in background\.save fails: use r\.WithContext\(ctx\) instead$`
		})

		return web.NoContent()
	},
	func(r *web.Request) *web.Response {
		r.Background(func(ctx context.Context) error {
			Sent()

			return save(1, r.WithContext(ctx))
		})

		return web.NoContent()
	},
	func(r *web.Request) *web.Response {
		r.Background(func(ctx context.Context) error {
			Sent()
			r := r.WithContext(ctx)

			return model.Create(r, &Order{Path: r.URL.Path})
		})

		return web.NoContent()
	},
	// What the request holds is still there.
	func(r *web.Request) *web.Response {
		r.Background(func(ctx context.Context) error {
			Sent()

			return model.Create(ctx, &Order{Path: webhooks.Path(r) + r.PathValue("id") + r.ID()})
		})

		return web.NoContent()
	},
	func(r *web.Request) *web.Response {
		r.Background(func(ctx context.Context) error {
			return run(func() error {
				Sent()

				return model.Create(r, &Order{}) // want `^r is canceled once the response is sent, and this work may still run then, so model\.Create fails: use ctx instead$`
			})
		})

		return web.NoContent()
	},
	func(r *web.Request) *web.Response {
		r.Background(func(ctx context.Context) error {
			Sent()

			return webhooks.Detached(r, URL)
		})

		return web.NoContent()
	},
	// The function that db.Transaction runs has a context of its own.
	func(r *web.Request) *web.Response {
		r.Background(func(ctx context.Context) error {
			return db.Transaction(ctx, func(tx context.Context) error {
				Sent()

				return model.Create(r, &Order{}) // want `^r is canceled once the response is sent, and this work may still run then, so model\.Create fails: use tx instead$`
			})
		})

		return web.NoContent()
	},
	func(r *web.Request) *web.Response {
		var first, ctx = 1, r.Context()
		r.Background(func(context.Context) error {
			Sent()

			return model.Create(ctx, &Order{ID: int64(first)}) // want `^ctx is canceled once the response is sent, and this work may still run then, so model\.Create fails: use the context that the function is given instead$`
		})

		return web.NoContent()
	},
	// The cache has no value, so it runs its function in the work.
	func(r *web.Request) *web.Response {
		laravel.Background(r, func(ctx context.Context) error {
			_, err := cache.Flexible(ctx, "orders", 0, time.Hour, func(ctx context.Context) (int, error) {
				Sent()

				return model.Query[Order]().Count(r) // want `^r is canceled once the response is sent, and this work may still run then, so model\.Builder\.Count fails: use ctx instead$`
			})

			return err
		})

		return web.NoContent()
	},
	// dbtransaction doesn't report r here, since r doesn't open the transaction.
	func(r *web.Request) *web.Response {
		r.Background(func(ctx context.Context) error {
			return db.Transaction(ctx, func(ctx context.Context) error {
				_, err := cache.Flexible(ctx, "orders", 0, time.Hour, func(ctx context.Context) (int, error) {
					Sent()

					return model.Query[Order]().Count(r) // want `^r is canceled once the response is sent, and this work may still run then, so model\.Builder\.Count fails: use ctx instead$`
				})

				return err
			})
		})

		return web.NoContent()
	},
	// Nor here, since the work is outside the transaction.
	func(r *web.Request) *web.Response {
		err := db.Transaction(r, func(ctx context.Context) error {
			laravel.Background(ctx, func(ctx context.Context) error {
				_, err := cache.Flexible(ctx, "orders", 0, time.Hour, func(ctx context.Context) (int, error) {
					Sent()

					return model.Query[Order]().Count(r) // want `^r is canceled once the response is sent, and this work may still run then, so model\.Builder\.Count fails: use ctx instead$`
				})

				return err
			})

			return nil
		})
		if err != nil {
			return web.Fail(err)
		}

		return web.NoContent()
	},
	// The second r is dbtransaction's to report.
	func(r *web.Request) *web.Response {
		r.Background(func(ctx context.Context) error {
			Sent()

			return db.Transaction(
				r, // want `^r is canceled once the response is sent, and this work may still run then, so db\.Transaction fails: use ctx instead$`
				func(tx context.Context) error { return model.Create(r, &Order{}) },
			)
		})

		return web.NoContent()
	},
	// The work starts more work.
	func(r *web.Request) *web.Response {
		r.Background(func(ctx context.Context) error {
			laravel.Background(ctx, func(later context.Context) error {
				Sent()

				return model.Create(r, &Order{}) // want `^r is canceled once the response is sent, and this work may still run then, so model\.Create fails: use later instead$`
			})

			return nil
		})

		return web.NoContent()
	},
	func(r *web.Request) *web.Response {
		r.Background(func(ctx context.Context) error {
			create := func(r *web.Request) error {
				Sent()

				return model.Create(r, &Order{})
			}

			return create(r.WithContext(ctx))
		})

		return web.NoContent()
	},
}

// Refreshes give the cache a function that computes a value. It runs at once for
// the first request, and in the background for a later one, which gets the old
// value.
var Refreshes = []web.Handler{
	func(r *web.Request) *web.Response {
		n, err := cache.Flexible(r, "orders", 0, time.Hour, func(ctx context.Context) (int, error) {
			Sent()

			return model.Query[Order]().Count(r) // want `^r is canceled once the response is sent, and this work may still run then, so model\.Builder\.Count fails: use ctx instead$`
		})
		if err != nil {
			return web.Fail(err)
		}

		return web.JSON(n)
	},
	func(r *web.Request) *web.Response {
		n, err := cache.From(r).Flexible(r, "orders", 0, time.Hour, func(ctx context.Context) (int, error) {
			Sent()

			return model.Query[Order]().Count(r) // want `^r is canceled once the response is sent, and this work may still run then, so model\.Builder\.Count fails: use ctx instead$`
		})
		if err != nil {
			return web.Fail(err)
		}

		return web.JSON(n)
	},
	func(r *web.Request) *web.Response {
		n, err := cache.Flexible(r, "orders", 0, time.Hour, func(ctx context.Context) (int, error) {
			Sent()

			return model.Query[Order]().Count(ctx)
		})
		if err != nil {
			return web.Fail(err)
		}

		return web.JSON(n)
	},
}

// run calls f. The oracle finds the wants of f by where it starts, which it can't
// tell when the compiler puts f in the function around it.
//
//go:noinline
func run(f func() error) error { return f() }

// save creates orders with the request's context. It calls itself.
func save(n int, r *web.Request) error {
	if n > 1 {
		if err := save(n-1, r); err != nil {
			return err
		}
	}

	return model.Create(r.Context(), &Order{Path: r.URL.Path})
}
