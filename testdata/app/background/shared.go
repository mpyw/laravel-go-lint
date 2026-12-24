package background

import (
	"context"
	"time"

	"go.laravel.com"
	"go.laravel.com/cache"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"
)

// Shared are the uses of a context that dbtransaction reports, so that backgroundctx
// doesn't. The test runs both analyzers. No use may lose its report when txbypass
// changes, and none may have two.
func Shared(r *web.Request, order *Order) {
	// dbtransaction doesn't know that the cache may run the function after the
	// commit.
	_ = db.Transaction(r, func(ctx context.Context) error {
		_, err := cache.Flexible(ctx, "orders", 0, time.Hour, func(ctx context.Context) (int, error) {
			return model.Query[Order]().Count(r) // want `^r bypasses the transaction opened with db\.Transaction; use ctx instead \[outer-context\]$`
		})

		return err
	})
	_ = db.Transaction(r, func(ctx context.Context) error {
		_, err := cache.Flexible(ctx, "orders", 0, time.Hour, func(ctx context.Context) (int, error) {
			return cache.Flexible(ctx, "count", 0, time.Hour, func(ctx context.Context) (int, error) {
				return model.Query[Order]().Count(r) // want `^r bypasses the transaction opened with db\.Transaction; use ctx instead \[outer-context\]$`
			})
		})

		return err
	})
	_ = db.Transaction(r, func(ctx context.Context) error {
		return run(func() error {
			_, err := cache.Flexible(ctx, "orders", 0, time.Hour, func(ctx context.Context) (int, error) {
				return model.Query[Order]().Count(r) // want `^r bypasses the transaction opened with db\.Transaction; use ctx instead \[outer-context\]$`
			})

			return err
		})
	})
	// Nor that a function of AfterResponse runs after it.
	_ = db.Transaction(r, func(ctx context.Context) error {
		r.AfterResponse(func() { _ = model.Create(r, order) }) // want `^r bypasses the transaction opened with db\.Transaction; use ctx instead \[outer-context\]$`

		return model.Create(ctx, order)
	})
	// The use that opens the transaction and the one in it are two edits.
	r.Background(func(ctx context.Context) error {
		return db.Transaction(r, func(tx context.Context) error { // want `^r is canceled once the response is sent, and this work may still run then, so db\.Transaction fails: use ctx instead$`
			return model.Create(r, order) // want `^r bypasses the transaction opened with db\.Transaction; use tx instead \[outer-context\]$`
		})
	})
	r.AfterResponse(func() {
		_ = db.Transaction(r, func(tx context.Context) error { // want `^r is canceled before this function runs, so db\.Transaction fails: use context\.WithoutCancel\(r\) instead$`
			return model.Create(r, order) // want `^r bypasses the transaction opened with db\.Transaction; use tx instead \[outer-context\]$`
		})
	})
	_ = db.Transaction(r, func(tx context.Context) error {
		laravel.Background(tx, func(ctx context.Context) error {
			return db.Transaction(tx, func(ctx context.Context) error { // want `^the query ran on a transaction that has ended, so the work that ran it outlived the transaction: give work that outlives a transaction db\.Outside\(ctx\), or run it after the commit with db\.AfterCommit$`
				_, err := cache.Flexible(ctx, "orders", 0, time.Hour, func(ctx context.Context) (int, error) {
					return model.Query[Order]().Count(tx) // want `^tx bypasses the transaction opened with db\.Transaction; use ctx instead \[outer-context\]$`
				})

				return err
			})
		})

		return nil
	})
}
