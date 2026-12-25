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
	// This work starts at once, and may run before the commit.
	_ = db.Transaction(r, func(tx context.Context) error {
		laravel.Background(r, func(context.Context) error { return model.Create(tx, order) }) // want `^r bypasses the transaction opened with db\.Transaction; use tx instead \[outer-context\]$`

		return nil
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
			return db.Transaction(tx, func(ctx context.Context) error { // want `^the query ran on a transaction that has ended, so the work that ran it outlived the transaction: give work that outlives a transaction db\.Outside\(ctx\), or run it after the commit with db\.AfterCommit(?<hint> \(use ctx instead of tx, whose transaction has ended\))$`
				_, err := cache.Flexible(ctx, "orders", 0, time.Hour, func(ctx context.Context) (int, error) {
					return model.Query[Order]().Count(tx) // want `^tx bypasses the transaction opened with db\.Transaction; use ctx instead \[outer-context\]$`
				})

				return err
			})
		})

		return nil
	})
}

// Forms are the uses that dbtransaction leaves out, so that backgroundctx reports
// them, and those beside them. dbtransaction compares values, not requests, and
// doesn't report a request that a function takes as one. It reads the function of a
// cache.Flexible as a part of the transaction, and that of an AfterResponse not.
func Forms(r *web.Request, order *Order) {
	ctx := r.Context()
	_ = db.Transaction(r, func(tx context.Context) error {
		// dbtransaction reads this where it stands. Its fix, tx, is over in the
		// function of AfterResponse, and only the report there names the cause.
		inside := r.Context() // want `^r bypasses the transaction opened with db\.Transaction; use tx instead \[outer-context\]$`
		r.AfterResponse(func() {
			_ = model.Create(r, order)           // want `^r is canceled before this function runs, so model\.Create fails: use context\.WithoutCancel\(r\) instead$`
			_ = save(1, r)                       // want `^r is canceled before this function runs, so model\.Create in background\.save fails: use r\.WithContext\(context\.WithoutCancel\(r\)\) instead$`
			_ = model.Create(ctx, order)         // want `^ctx is canceled before this function runs, so model\.Create fails: use context\.WithoutCancel\(ctx\) instead$`
			_ = model.Create(r.Context(), order) // want `^r\.Context\(\) is canceled before this function runs, so model\.Create fails: use context\.WithoutCancel\(r\.Context\(\)\) instead$`
			_ = model.Create(inside, order)      // want `^inside is canceled before this function runs, so model\.Create fails: use context\.WithoutCancel\(inside\) instead$`
		})
		_, err := cache.Flexible(tx, "orders", 0, time.Hour, func(tx context.Context) (int, error) {
			_ = model.Create(ctx, order)         // want `^ctx is canceled once the response is sent, and this work may still run then, so model\.Create fails: use tx instead$`
			_ = model.Create(r.Context(), order) // want `^r bypasses the transaction opened with db\.Transaction; use tx instead \[outer-context\]$`
			_ = model.Create(inside, order)

			return 1, save(1, r) // want `^r is canceled once the response is sent, and this work may still run then, so model\.Create in background\.save fails: use r\.WithContext\(tx\) instead$`
		})

		return err
	})
	_ = db.Transaction(ctx, func(tx context.Context) error {
		r.AfterResponse(func() {
			_ = model.Create(ctx, order)         // want `^ctx is canceled before this function runs, so model\.Create fails: use context\.WithoutCancel\(ctx\) instead$`
			_ = model.Create(r, order)           // want `^r is canceled before this function runs, so model\.Create fails: use context\.WithoutCancel\(r\) instead$`
			_ = model.Create(r.Context(), order) // want `^r\.Context\(\) is canceled before this function runs, so model\.Create fails: use context\.WithoutCancel\(r\.Context\(\)\) instead$`
		})

		_, err := cache.Flexible(tx, "orders", 0, time.Hour, func(tx context.Context) (int, error) {
			_ = model.Create(ctx, order) // want `^ctx bypasses the transaction opened with db\.Transaction; use tx instead \[outer-context\]$`
			_ = model.Create(r, order)   // want `^r is canceled once the response is sent, and this work may still run then, so model\.Create fails: use tx instead$`

			return 1, nil
		})

		return err
	})
	_ = db.Transaction(r.Context(), func(tx context.Context) error {
		r.AfterResponse(func() {
			_ = model.Create(r, order)           // want `^r is canceled before this function runs, so model\.Create fails: use context\.WithoutCancel\(r\) instead$`
			_ = model.Create(r.Context(), order) // want `^r\.Context\(\) is canceled before this function runs, so model\.Create fails: use context\.WithoutCancel\(r\.Context\(\)\) instead$`
		})

		return nil
	})
}
