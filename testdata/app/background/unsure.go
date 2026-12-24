package background

import (
	"context"
	"time"

	"go.laravel.com"
	"go.laravel.com/cache"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/web"

	"example.com/app/app/webhooks"
)

// A notifier is one of several.
type notifier interface {
	Send(ctx context.Context) error
}

type job struct{}

func (job) Handle(context.Context) error { return nil }

// Unsure are the uses of a request that may work after the response, or that
// another analyzer reports.
func Unsure(r *web.Request, n notifier, mailable mail.Mailable, order *Order) {
	// The store, the connection, and the mailer may be ones that work with a
	// context that has ended.
	r.Background(func(ctx context.Context) error {
		if err := cache.Put(r, "a", 1, time.Hour); err != nil {
			return err
		}
		if _, err := queue.Dispatch(r, job{}); err != nil {
			return err
		}

		return mail.Send(r, mailable)
	})
	// These may run no query.
	r.Background(func(ctx context.Context) error {
		if _, _, err := db.Table("orders").ToSQL(r); err != nil {
			return err
		}

		return model.LoadMissing(r, order)
	})
	// These read the request's values, or return no error.
	r.Background(func(ctx context.Context) error {
		_ = config.From(r).App.Name
		_ = db.InTransaction(r)
		for range db.Table("orders").Cursor[Order](r) {
			break
		}

		return nil
	})
	// A function in a variable, a call that gives all the arguments, and the
	// method of an interface aren't read.
	r.Background(func(ctx context.Context) error {
		send := webhooks.Send
		if err := send(r, URL); err != nil {
			return err
		}
		if err := save(next(r)); err != nil {
			return err
		}

		return n.Send(r)
	})
	// The function that calls model.Create in store may run later, or never.
	r.Background(func(ctx context.Context) error { return store(r) })
	// dbtransaction reports r here, since it doesn't know that the cache may run the
	// function after the commit.
	_ = db.Transaction(r, func(ctx context.Context) error {
		_, err := cache.Flexible(ctx, "orders", 0, time.Hour, func(ctx context.Context) (int, error) {
			return model.Query[Order]().Count(r)
		})

		return err
	})
	_ = db.Transaction(r, func(ctx context.Context) error {
		_, err := cache.Flexible(ctx, "orders", 0, time.Hour, func(ctx context.Context) (int, error) {
			return cache.Flexible(ctx, "count", 0, time.Hour, func(ctx context.Context) (int, error) {
				return model.Query[Order]().Count(r)
			})
		})

		return err
	})
	// The request is live when these run.
	_ = db.AfterCommit(r, func(ctx context.Context) error { return model.Create(r, order) })
	laravel.OnFinish(r, func(ctx context.Context) error { return model.Create(r, order) })
	// The work isn't a function literal.
	work := func(ctx context.Context) error { return model.Create(r, order) }
	r.Background(work)
	r.Background(prune)
	laravel.Background(both(r))
}

func prune(ctx context.Context) error {
	_, err := db.Table("orders").Delete(ctx)

	return err
}

func both(r *web.Request) (context.Context, func(context.Context) error) { return r, prune }

func next(r *web.Request) (int, *web.Request) { return 1, r }

func pair(r *web.Request) (int, context.Context) { return 1, r }

func store(r *web.Request) error {
	create := func() error { return model.Create(r, &Order{}) }
	if r.URL.Path == "/" {
		return nil
	}

	return create()
}

// Changed gives r another context, so that r isn't the handler's in the work.
func Changed(r *web.Request) {
	r = r.WithContext(context.WithoutCancel(r))
	r.Background(func(ctx context.Context) error { return model.Create(r, &Order{}) })
}

// Derived starts contexts from the request's. One of them doesn't end with it.
func Derived(r *web.Request) {
	detached := context.WithoutCancel(r)
	first, other := pair(r)
	var second, another = pair(r)
	r.Background(func(ctx context.Context) error {
		if err := model.Create(detached, &Order{}); err != nil {
			return err
		}

		if err := model.Create(other, &Order{ID: int64(first)}); err != nil {
			return err
		}

		return model.Create(another, &Order{ID: int64(second)})
	})
}

// Announce may run in a command, which waits for the work before its context
// ends.
func Announce(ctx context.Context) {
	laravel.Background(ctx, func(context.Context) error { return webhooks.Send(ctx, URL) })
}

var (
	never bool
	kept  *web.Request
	// No function is around this work.
	_ = never && started(cache.Flexible(kept, "orders", 0, time.Hour, func(ctx context.Context) (int, error) {
		return model.Query[Order]().Count(kept)
	}))
)

func started(int, error) bool { return true }
