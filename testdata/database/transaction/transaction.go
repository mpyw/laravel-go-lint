// Package transaction holds queries inside a transaction, for the analyzer
// dbtransaction. The wants are in txbypass's words, since the framework says
// nothing of most of them. txbypass has the rest of its cases in its own
// repository.
package transaction

import (
	"context"

	"go.laravel.com/db"
)

// A Query runs a query with a context.
type Query func(ctx context.Context) error

// A Case runs queries inside a transaction that it opens.
type Case func(ctx context.Context, query Query) error

// Contexts give their query a context. One with a want is outside the
// transaction, or the framework refuses the query.
var Contexts = []Case{
	func(ctx context.Context, query Query) error {
		return db.Transaction(ctx, func(tx context.Context) error {
			return query(ctx) // want `^ctx bypasses the transaction opened with db\.Transaction; use tx instead \[outer-context\]$`
		})
	},
	func(ctx context.Context, query Query) error {
		return db.Transaction(ctx, func(tx context.Context) error {
			return query(tx)
		})
	},
	func(ctx context.Context, query Query) error {
		return db.TransactionWithAttempts(ctx, 3, func(tx context.Context) error {
			return query(ctx) // want `^ctx bypasses the transaction opened with db\.TransactionWithAttempts; use tx instead \[outer-context\]$`
		})
	},
	func(ctx context.Context, query Query) error {
		return db.TransactionWithAttempts(ctx, 3, func(tx context.Context) error {
			return query(tx)
		})
	},
	func(ctx context.Context, query Query) error {
		_, err := db.TransactionValue(ctx, func(tx context.Context) (int, error) {
			return 1, query(ctx) // want `^ctx bypasses the transaction opened with db\.TransactionValue; use tx instead \[outer-context\]$`
		})
		return err
	},
	func(ctx context.Context, query Query) error {
		_, err := db.TransactionValue(ctx, func(tx context.Context) (int, error) {
			return 1, query(tx)
		})
		return err
	},
	func(ctx context.Context, query Query) error {
		_, err := db.TransactionValueWithAttempts(ctx, 3, func(tx context.Context) (int, error) {
			return 1, query(ctx) // want `^ctx bypasses the transaction opened with db\.TransactionValueWithAttempts; use tx instead \[outer-context\]$`
		})
		return err
	},
	func(ctx context.Context, query Query) error {
		_, err := db.TransactionValueWithAttempts(ctx, 3, func(tx context.Context) (int, error) {
			return 1, query(tx)
		})
		return err
	},

	// A nested transaction holds the connection.
	func(ctx context.Context, query Query) error {
		return db.Transaction(ctx, func(outer context.Context) error {
			return db.Transaction(outer, func(inner context.Context) error {
				return query(outer) // want `^outer bypasses the transaction opened with db\.Transaction; use inner instead \[outer-context\]$`
			})
		})
	},
	func(ctx context.Context, query Query) error {
		return db.Transaction(ctx, func(outer context.Context) error {
			return db.Transaction(outer, func(inner context.Context) error {
				return query(ctx) // want `^ctx bypasses the transaction opened with db\.Transaction; use inner instead \[outer-context\]$`
			})
		})
	},
	func(ctx context.Context, query Query) error {
		return db.Transaction(ctx, func(outer context.Context) error {
			return db.Transaction(outer, func(inner context.Context) error {
				return query(inner)
			})
		})
	},

	// A connection has the transaction that is begun on it.
	func(ctx context.Context, query Query) error {
		conn := db.From(ctx)
		tx, err := conn.Begin(ctx)
		if err != nil {
			return err
		}
		defer tx.Rollback(ctx)

		return query(conn.Context(ctx)) // want `^conn bypasses the transaction opened with Begin; use tx instead \[outer-handle\]$`
	},
	func(ctx context.Context, query Query) error {
		conn := db.From(ctx)
		tx, err := conn.Begin(ctx)
		if err != nil {
			return err
		}
		defer tx.Rollback(ctx)

		return query(tx.Context(ctx))
	},
}

// Deliberate are queries that run outside the transaction on purpose, on which
// the analyzer is silent.
var Deliberate = []Case{
	func(ctx context.Context, query Query) error {
		return db.Transaction(ctx, func(tx context.Context) error {
			return query(db.Outside(tx))
		})
	},
	func(ctx context.Context, query Query) error {
		return db.Transaction(ctx, func(tx context.Context) error {
			return query(db.Outside(ctx))
		})
	},
	func(ctx context.Context, query Query) error {
		return db.Transaction(ctx, func(tx context.Context) error {
			return db.AfterCommit(tx, func(context.Context) error {
				return query(ctx)
			})
		})
	},
	func(ctx context.Context, query Query) error {
		return db.Transaction(ctx, func(tx context.Context) error {
			//txbypass:ignore outer-context // the query must survive a rollback
			return query(ctx)
		})
	},
}
