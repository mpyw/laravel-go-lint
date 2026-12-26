package background

import (
	"context"
	"errors"
	"io"
	"time"

	"go.laravel.com"
	"go.laravel.com/cache"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"example.com/app/app/webhooks"
)

// Canceled start background work that uses a context that the handler cancels as it
// returns.
var Canceled = []web.Handler{
	func(r *web.Request) *web.Response {
		ctx, cancel := context.WithTimeout(r, time.Minute)
		defer cancel()
		laravel.Background(ctx, func(context.Context) error {
			Sent()

			return webhooks.Send(ctx, URL) // want `^httpclient\.Post in webhooks\.Send fails when it runs after the function around it returns, since defer cancel\(\) cancels ctx then: name the context of this function literal, such as ctx, and use it$`
		})

		return web.NoContent()
	},
	func(r *web.Request) *web.Response {
		ctx, cancel := context.WithTimeout(r, time.Minute)
		defer cancel()
		laravel.Background(ctx, func(ctx context.Context) error {
			Sent()

			return webhooks.Send(ctx, URL)
		})

		return web.NoContent()
	},
	func(r *web.Request) *web.Response {
		timed, stop := context.WithDeadline(context.WithoutCancel(r), time.Now().Add(time.Minute))
		defer stop()
		r.Background(func(ctx context.Context) error {
			Sent()

			return model.Create(timed, &Order{}) // want `^model\.Create fails when it runs after the function around it returns, since defer stop\(\) cancels timed then: use context\.WithoutCancel\(timed\)$`
		})

		return web.NoContent()
	},
	// The function is in a variable that only the call uses.
	func(r *web.Request) *web.Response {
		work := func(ctx context.Context) error {
			Sent()

			return model.Create(r, &Order{}) // want `^model\.Create fails when it runs after the response, since r is canceled then: use ctx$`
		}
		r.Background(work)

		return web.NoContent()
	},
}

// Finished give Laravel a function that uses a context that is canceled by then, each time.
var Finished = []web.Handler{
	func(r *web.Request) *web.Response {
		ctx, cancel := context.WithTimeout(r, time.Minute)
		defer cancel()
		laravel.OnFinish(ctx, func(context.Context) error {
			Sent()

			return model.Create(ctx, &Order{}) // want `^model\.Create fails here, since defer cancel\(\) cancels ctx before this function runs: name the context of this function literal, such as ctx, and use it$`
		})

		return web.NoContent()
	},
	func(r *web.Request) *web.Response {
		ctx, cancel := context.WithTimeout(r, time.Minute)
		defer cancel()
		laravel.OnFinish(ctx, func(ctx context.Context) error {
			Sent()

			return model.Create(ctx, &Order{})
		})

		return web.NoContent()
	},
	func(r *web.Request) *web.Response {
		ctx, cancel := context.WithDeadline(r, time.Now().Add(time.Minute))
		defer cancel()
		r.AfterResponse(func() {
			Sent()
			Cleaned(model.Create(ctx, &Order{})) // want `^model\.Create fails here, since defer cancel\(\) cancels ctx before this function runs: use context\.WithoutCancel\(ctx\)$`
		})

		return web.NoContent()
	},
	func(r *web.Request) *web.Response {
		ctx, cancel := context.WithTimeout(r, time.Minute)
		defer cancel()

		return web.Stream(func(io.Writer) error {
			Sent()
			Cleaned(model.Create(ctx, &Order{})) // want `^model\.Create fails here, since defer cancel\(\) cancels ctx before this function runs: use r$`

			return nil
		})
	},
	func(r *web.Request) *web.Response {
		ctx, cancel := context.WithTimeout(r, time.Minute)
		defer cancel()

		return web.Stream(func(io.Writer) error {
			Sent()
			Cleaned(model.Create(context.WithoutCancel(ctx), &Order{}))

			return nil
		})
	},
	// The function of the transaction returns before the commit.
	func(r *web.Request) *web.Response {
		if err := db.Transaction(r, func(tx context.Context) error {
			timed, cancel := context.WithTimeout(tx, time.Minute)
			defer cancel()

			return db.AfterCommit(timed, func(ctx context.Context) error {
				Sent()

				return webhooks.Send(timed, URL) // want `^httpclient\.Post in webhooks\.Send fails here, since defer cancel\(\) cancels timed before this function runs: use ctx$`
			})
		}); err != nil {
			return web.Fail(err)
		}

		return web.NoContent()
	},
	func(r *web.Request) *web.Response {
		if err := db.Transaction(r, func(tx context.Context) error {
			timed, cancel := context.WithTimeout(tx, time.Minute)
			defer cancel()
			laravel.Background(timed, func(ctx context.Context) error {
				Sent()

				return webhooks.Send(timed, URL) // want `^httpclient\.Post in webhooks\.Send fails here, since defer cancel\(\) cancels timed before this function runs: use ctx$`
			})

			return nil
		}); err != nil {
			return web.Fail(err)
		}

		return web.NoContent()
	},
	func(r *web.Request) *web.Response {
		held, stop := context.WithCancelCause(r)
		defer stop(nil)
		laravel.OnFinish(r, func(ctx context.Context) error {
			Sent()

			return model.Create(held, &Order{}) // want `^model\.Create fails here, since defer stop\(nil\) cancels held before this function runs: use ctx$`
		})

		return web.NoContent()
	},
	// Background work has an end of its own.
	func(r *web.Request) *web.Response {
		r.Background(func(ctx context.Context) error {
			timed, cancel := context.WithTimeout(ctx, time.Minute)
			defer cancel()
			laravel.OnFinish(timed, func(ctx context.Context) error {
				Sent()

				return model.Create(timed, &Order{}) // want `^model\.Create fails here, since defer cancel\(\) cancels timed before this function runs: use ctx$`
			})

			return nil
		})

		return web.NoContent()
	},
	func(r *web.Request) *web.Response {
		timed, cancel := context.WithTimeout(context.WithoutCancel(r), time.Minute)
		defer cancel()
		r.AfterResponse(func() {
			Sent()
			Cleaned(model.Create(timed, &Order{})) // want `^model\.Create fails here, since defer cancel\(\) cancels timed before this function runs: use context\.WithoutCancel\(timed\)$`
		})

		return web.NoContent()
	},
	// The handler doesn't.
	func(r *web.Request) *web.Response {
		timed, cancel := context.WithTimeout(r, time.Minute)
		defer cancel()
		if err := db.Transaction(timed, func(tx context.Context) error {
			return db.AfterCommit(tx, func(context.Context) error {
				Sent()

				return webhooks.Send(timed, URL)
			})
		}); err != nil {
			return web.Fail(err)
		}

		return web.NoContent()
	},
	// The context that is there may be over too, so the report doesn't name it.
	func(r *web.Request) *web.Response {
		timed, cancel := context.WithTimeout(r, time.Minute)
		defer cancel()
		laravel.OnFinish(r, func(context.Context) error {
			_, err := cache.Remember(timed, "orders", time.Hour, func(ctx context.Context) (int, error) {
				Sent()

				return model.Query[Order]().Count(timed) // want `^model\.Builder\.Count fails here, since defer cancel\(\) cancels timed before this function runs: use context\.WithoutCancel\(timed\)$`
			})

			return err
		})

		return web.NoContent()
	},
	func(r *web.Request) *web.Response {
		timed, cancel := context.WithTimeout(r, time.Minute)
		defer cancel()
		laravel.OnFinish(r, func(ctx context.Context) error {
			Sent()
			ctx = timed

			return errors.Join(ctx.Err(), model.Create(timed, &Order{})) // want `^model\.Create fails here, since defer cancel\(\) cancels timed before this function runs: use context\.WithoutCancel\(timed\)$`
		})

		return web.NoContent()
	},
}

// Elsewhere use a context of another connection, or run where no request is in sight. The
// context of the work would run the query on the default connection. The oracle doesn't run
// it: its application has one connection.
func Elsewhere(r *web.Request, ctx context.Context) *web.Response {
	timed, cancel := context.WithTimeout(db.Connection(r, "reports"), time.Minute)
	defer cancel()
	laravel.OnFinish(r, func(ctx context.Context) error {
		return model.Create(timed, &Order{}) // want `^model\.Create fails here, since defer cancel\(\) cancels timed before this function runs: use context\.WithoutCancel\(timed\)$`
	})
	laravel.OnFinish(timed, func(ctx context.Context) error {
		return model.Create(timed, &Order{}) // want `^model\.Create fails here, since defer cancel\(\) cancels timed before this function runs: use ctx$`
	})
	laravel.Background(db.Connection(r, "reports"), func(ctx context.Context) error {
		return model.Create(r, &Order{}) // want `^model\.Create fails when it runs after the response, since r is canceled then: use context\.WithoutCancel\(r\)$`
	})
	(*web.Request).Background(r, func(ctx context.Context) error {
		return model.Create(r, &Order{}) // want `^model\.Create fails when it runs after the response, since r is canceled then: use ctx$`
	})
	other, stop := context.WithTimeout(ctx, time.Minute)
	defer stop()
	again, end := context.WithTimeout(r, time.Minute)
	defer end()

	return web.Stream(func(io.Writer) error {
		for r := range 1 {
			_ = model.Create(again, &Order{ID: int64(r + 1)}) // want `^model\.Create fails here, since defer end\(\) cancels again before this function runs: use context\.WithoutCancel\(again\)$`
		}

		return model.Create(other, &Order{}) // want `^model\.Create fails here, since defer stop\(\) cancels other before this function runs: use context\.WithoutCancel\(other\)$`
	})
}

// Serve registers functions that run while its context is live.
func Serve(ctx context.Context, routes *routing.Router, listen func(func(context.Context) error)) error {
	timed, cancel := context.WithTimeout(ctx, time.Hour)
	defer cancel()
	routes.Get("/ticks", func(*web.Request) *web.Response {
		return web.Stream(func(io.Writer) error { return model.Create(timed, &Order{}) })
	})
	listen(func(event context.Context) error {
		laravel.OnFinish(event, func(context.Context) error { return model.Create(timed, &Order{}) })
		laravel.Background(event, func(context.Context) error { return model.Create(timed, &Order{}) })

		return nil
	})

	return timed.Err()
}

// Kept are contexts that a function may not cancel, or not before the work ends.
func Kept(r *web.Request, order *Order, stored map[string]context.Context) {
	// This one isn't made here.
	saved, ok := stored["orders"]
	if !ok {
		return
	}
	r.Background(func(context.Context) error { return model.Create(saved, order) })
	// It is canceled when the work ends.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(r), time.Minute)
	r.Background(func(context.Context) error {
		defer cancel()

		return model.Create(ctx, order)
	})
	// The function stops the work when it returns, on purpose.
	poll, halt := context.WithCancel(context.WithoutCancel(r))
	defer halt()
	r.Background(func(context.Context) error {
		for poll.Err() == nil {
			if err := model.Create(poll, order); err != nil {
				return err
			}
		}

		return nil
	})
	// Another function gives this one, and may keep it alive.
	other, done := lease(r)
	defer done()
	r.Background(func(context.Context) error { return model.Create(other, order) })
	borrow := lease
	lent, back := borrow(r)
	defer back()
	r.Background(func(context.Context) error { return model.Create(lent, order) })
	// The function defers something else.
	third, stop := context.WithTimeout(context.WithoutCancel(r), time.Minute)
	defer done()
	r.Background(func(context.Context) error { return errors.Join(model.Create(third, order), third.Err()) })
	stop()
	// The variable holds another context later.
	fourth, end := context.WithTimeout(r, time.Minute)
	defer end()
	r.Background(func(context.Context) error { return model.Create(fourth, order) })
	fourth = context.WithoutCancel(r)
	// A part of a struct isn't followed.
	var held struct {
		ctx    context.Context
		cancel func()
		work   func(context.Context) error
	}
	held.ctx, end = context.WithTimeout(r, time.Minute)
	defer end()
	r.Background(func(context.Context) error { return model.Create(held.ctx, order) })
	var kept context.Context
	kept, held.cancel = context.WithTimeout(context.WithoutCancel(r), time.Minute)
	defer func() { stop() }()
	r.Background(func(context.Context) error { return model.Create(kept, order) })
	held.work = func(context.Context) error { return model.Create(r, order) }
	r.Background(held.work)
	// dbtransaction doesn't follow a function that is made beside another value.
	work, n := func(context.Context) error { return model.Create(r, order) }, 1
	r.Background(work)
	order.ID = int64(n)
	// dbtransaction reports this one, since the cache may run the function at once.
	fifth, last := context.WithTimeout(r, time.Minute)
	defer last()
	_ = db.Transaction(fifth, func(tx context.Context) error {
		_, err := cache.Flexible(tx, "orders", 0, time.Hour, func(ctx context.Context) (int, error) {
			return model.Query[Order]().Count(fifth) // want `^fifth bypasses the transaction opened with db\.Transaction; use tx instead \[outer-context\]$`
		})

		return err
	})
}

// Reused gives work a context that is another one by the time that the work runs, or not.
func Reused(r *web.Request, ctx context.Context, order *Order) error {
	r.Background(func(context.Context) error { return model.Create(ctx, order) })
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()

	return model.Create(ctx, order)
}

func lease(r *web.Request) (context.Context, func()) {
	return context.WithoutCancel(r), func() {}
}

// Unknown gives a cleanup a context that may have the transaction that has ended, so its
// report names no other. The oracle doesn't run it: the framework names the transaction.
func Unknown(r *web.Request) error {
	return db.Transaction(r, func(tx context.Context) error {
		// This one can't have it. dbtransaction reads the request where it stands, so the one
		// mistake has two reports.
		own, stop := context.WithTimeout(r, time.Minute) // want `^r bypasses the transaction opened with db\.Transaction; use tx instead \[outer-context\]$`
		defer stop()
		r.AfterResponse(func() {
			_ = model.Create(own, &Order{}) // want `^model\.Create fails here, since defer stop\(\) cancels own before this function runs: use context\.WithoutCancel\(own\)$`
		})
		timed, cancel := context.WithTimeout(context.WithoutCancel(tx), time.Minute)
		defer cancel()
		r.AfterResponse(func() {
			_ = webhooks.Send(timed, URL)     // want `^httpclient\.Post in webhooks\.Send fails here, since defer cancel\(\) cancels timed before this function runs: use context\.WithoutCancel\(timed\)$`
			_ = model.Create(timed, &Order{}) // want `^model\.Create fails here, since defer cancel\(\) cancels timed before this function runs$`
		})

		return nil
	})
}
