// Package transaction holds queries inside a transaction, for the analyzer
// dbtransaction. The wants are in txbypass's words, since the framework says
// nothing of most of them. txbypass has the rest of its cases in its own
// repository.
package transaction

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/web"
)

// A Query runs a query with a context.
type Query func(ctx context.Context) error

// A Case runs queries inside a transaction that it opens.
type Case func(ctx context.Context, query Query) error

// A RequestCase runs a query inside a transaction that it opens with a request.
type RequestCase func(r *web.Request, query Query) error

type key struct{}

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
		return db.Transaction(ctx, func(context.Context) error {
			return query(ctx) // want `^ctx bypasses the transaction opened with db\.Transaction; name the callback's context parameter and use it instead \[outer-context\]$`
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

// Requests give their query a request. One that is made with the transaction's
// context is inside it, and the one that opened the transaction stays outside.
var Requests = []RequestCase{
	func(r *web.Request, query Query) error {
		return db.Transaction(r, func(ctx context.Context) error {
			r := r.WithContext(ctx)

			return query(r)
		})
	},
	func(r *web.Request, query Query) error {
		return db.Transaction(r, func(ctx context.Context) error {
			tr := r.WithContext(ctx)
			if err := tr.Err(); err != nil {
				return err
			}

			return query(r) // want `^r bypasses the transaction opened with db\.Transaction; use ctx instead \[outer-context\]$`
		})
	},
	func(r *web.Request, query Query) error {
		r = r.WithContext(context.WithValue(r.Context(), key{}, 1))

		return db.Transaction(r, func(ctx context.Context) error {
			return query(r) // want `^r bypasses the transaction opened with db\.Transaction; use ctx instead \[outer-context\]$`
		})
	},
}

// Missed are queries that run outside the transaction by mistake, on which the
// analyzer is silent. Made has a context of its own, which the analyzer doesn't
// know to be made of r's.
var Missed = []RequestCase{
	func(r *web.Request, query Query) error {
		made := r.WithContext(context.WithValue(r.Context(), key{}, 1))

		return db.Transaction(r, func(ctx context.Context) error {
			return query(made)
		})
	},
	func(r *web.Request, query Query) error {
		made := r.WithContext(context.WithValue(r.Context(), key{}, 1))

		return db.Transaction(made, func(ctx context.Context) error {
			return query(r)
		})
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
