package outlived

import (
	"context"
	"time"

	"go.laravel.com"
	"go.laravel.com/cache"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"
)

// Unsure are the uses of a transaction's context in work that may run while the
// transaction is open, or whose query may run elsewhere. The oracle runs none:
// whether one fails depends on which is faster.
func Unsure(r *web.Request, query *db.Query) {
	_ = db.Transaction(r, func(tx context.Context) error {
		// The request has no transaction, so this work starts at once.
		r.Background(func(context.Context) error { return model.Create(tx, &Order{}) })
		laravel.Background(r, func(context.Context) error { return model.Create(tx, &Order{}) })
		laravel.Background(db.Outside(tx), func(context.Context) error { return model.Create(tx, &Order{}) })
		// So does a refresh, and the first call computes the value here.
		_, err := cache.Flexible(tx, "orders", 0, time.Hour, func(context.Context) (int, error) {
			return model.Query[Order]().Count(tx)
		})

		return err
	})
	// The inner transaction is no savepoint of the outer one, which is open when the
	// inner one commits.
	_ = db.Transaction(r, func(outer context.Context) error {
		return db.Transaction(db.Connection(outer, "reports"), func(inner context.Context) error {
			laravel.Background(inner, func(context.Context) error { return model.Create(outer, &Order{}) })

			return nil
		})
	})
	// The query may have a connection of its own.
	_ = db.Transaction(r, func(tx context.Context) error {
		laravel.Background(tx, func(context.Context) error {
			if _, err := query.Count(tx); err != nil {
				return err
			}
			if _, err := recent(query).Count(tx); err != nil {
				return err
			}
			_, err := func() *db.Query { return query }().Count(tx)

			return err
		})

		return nil
	})
	// CreateDatabase opens a connection of its own.
	_ = db.Transaction(r, func(tx context.Context) error {
		laravel.Background(tx, func(context.Context) error { return db.CreateDatabase(tx, db.Config{}) })

		return nil
	})
}

func recent(query *db.Query) *db.Query { return query.OrderBy("id") }

// Record gives its work the context of a transaction that it doesn't open.
func Record(ctx context.Context) {
	laravel.Background(ctx, func(context.Context) error { return model.Create(ctx, &Order{}) })
}

// Cleanup runs a function after the response that the work after a commit gives. Its
// report has no hint, since the function is given no context. The oracle doesn't run it:
// nothing gets the error.
func Cleanup(r *web.Request) error {
	return db.Transaction(r, func(tx context.Context) error {
		return db.AfterCommit(tx, func(context.Context) error {
			r.AfterResponse(func() {
				_ = model.Create(tx, &Order{}) // want `the query ran on a transaction that has ended, so the work that ran it outlived the transaction: give work that outlives a transaction db\.Outside\(ctx\), or run it after the commit with db\.AfterCommit$`
			})

			return nil
		})
	})
}
