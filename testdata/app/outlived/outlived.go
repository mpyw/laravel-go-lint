// Package outlived holds work that waits for the commit of a transaction, and uses
// the context of that transaction, for the analyzer backgroundctx. The wants are
// the framework's words.
package outlived

import (
	"context"
	"errors"
	"time"

	"go.laravel.com"
	"go.laravel.com/cache"
	"go.laravel.com/db"
	"go.laravel.com/httpclient"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"example.com/app/app/webhooks"
)

// Order is the model that the work reads and writes.
type Order struct {
	ID   int64
	Path string
}

// Ran notes the function that has the want of a case. The oracle sets it, and each
// work calls it first there.
var Ran = func() {}

// URL answers any HTTP request. The oracle sets it.
var URL string

// Handlers each open a transaction that commits. Those whose work uses the
// transaction's context, and passes, open it with one that the response doesn't
// cancel.
var Handlers = []func(r *web.Request) error{
	func(r *web.Request) error {
		return db.Transaction(r, func(tx context.Context) error {
			laravel.Background(tx, func(context.Context) error {
				Ran()

				return model.Create(tx, &Order{}) // want `the query ran on a transaction that has ended, so the work that ran it outlived the transaction: give work that outlives a transaction db\.Outside\(ctx\), or run it after the commit with db\.AfterCommit(?<hint> \(name the context of this function literal, and use it instead of tx\))$`
			})

			return nil
		})
	},
	func(r *web.Request) error {
		return db.Transaction(r, func(tx context.Context) error {
			laravel.Background(tx, func(ctx context.Context) error {
				Ran()

				return model.Create(ctx, &Order{})
			})

			return nil
		})
	},
	func(r *web.Request) error {
		return db.Transaction(r, func(tx context.Context) error {
			return db.AfterCommit(tx, func(context.Context) error {
				Ran()

				return model.Create(tx, &Order{}) // want `the query ran on a transaction that has ended, so the work that ran it outlived the transaction: give work that outlives a transaction db\.Outside\(ctx\), or run it after the commit with db\.AfterCommit(?<hint> \(name the context of this function literal, and use it instead of tx\))$`
			})
		})
	},
	func(r *web.Request) error {
		return db.Transaction(r, func(tx context.Context) error {
			return db.AfterCommit(tx, func(ctx context.Context) error {
				Ran()

				return model.Create(tx, &Order{ID: 1}) // want `the query ran on a transaction that has ended, so the work that ran it outlived the transaction: give work that outlives a transaction db\.Outside\(ctx\), or run it after the commit with db\.AfterCommit(?<hint> \(use ctx instead of tx, whose transaction has ended\))$`
			})
		})
	},
	func(r *web.Request) error {
		return db.Transaction(r, func(tx context.Context) error {
			return db.AfterCommit(tx, func(_ context.Context) error {
				Ran()

				return model.Create(tx, &Order{ID: 2}) // want `the query ran on a transaction that has ended, so the work that ran it outlived the transaction: give work that outlives a transaction db\.Outside\(ctx\), or run it after the commit with db\.AfterCommit(?<hint> \(name the context of this function literal, and use it instead of tx\))$`
			})
		})
	},
	func(r *web.Request) error {
		return db.Transaction(r, func(tx context.Context) error {
			return db.AfterCommit(tx, func(ctx context.Context) error {
				Ran()

				return model.Create(ctx, &Order{})
			})
		})
	},
	func(r *web.Request) error {
		return db.Transaction(r, func(tx context.Context) error {
			return db.AfterCommit(tx, func(context.Context) error {
				Ran()

				return model.Create(r, &Order{})
			})
		})
	},
	func(r *web.Request) error {
		_, err := db.TransactionValueWithAttempts(r, 3, func(tx context.Context) (int, error) {
			again := tx
			laravel.Background(again, func(context.Context) error {
				Ran()
				_, err := db.Exec(again, "delete from orders") // want `the query ran on a transaction that has ended, so the work that ran it outlived the transaction: give work that outlives a transaction db\.Outside\(ctx\), or run it after the commit with db\.AfterCommit(?<hint> \(name the context of this function literal, and use it instead of again\))$`

				return err
			})

			return 1, nil
		})

		return err
	},
	// The work isn't in the transaction, so it can't open a savepoint in it.
	func(r *web.Request) error {
		return db.Transaction(r, func(tx context.Context) error {
			laravel.Background(tx, func(context.Context) error {
				Ran()

				return db.Transaction(
					tx, // want `the query ran on a transaction that has ended, so the work that ran it outlived the transaction: give work that outlives a transaction db\.Outside\(ctx\), or run it after the commit with db\.AfterCommit(?<hint> \(name the context of this function literal, and use it instead of tx\))$`
					func(ctx context.Context) error { return model.Create(ctx, &Order{}) },
				)
			})

			return nil
		})
	},
	// Work that a savepoint starts waits for the outermost commit.
	func(r *web.Request) error {
		return db.Transaction(r, func(outer context.Context) error {
			return db.Transaction(outer, func(inner context.Context) error {
				laravel.Background(inner, func(context.Context) error {
					Ran()

					return model.Create(outer, &Order{}) // want `the query ran on a transaction that has ended, so the work that ran it outlived the transaction: give work that outlives a transaction db\.Outside\(ctx\), or run it after the commit with db\.AfterCommit(?<hint> \(name the context of this function literal, and use it instead of outer\))$`
				})

				return nil
			})
		})
	},
	func(r *web.Request) error {
		return db.Transaction(r, func(outer context.Context) error {
			return db.Transaction(outer, func(inner context.Context) error {
				laravel.Background(inner, func(context.Context) error {
					Ran()

					return model.Create(inner, &Order{}) // want `the query ran on a transaction that has ended, so the work that ran it outlived the transaction: give work that outlives a transaction db\.Outside\(ctx\), or run it after the commit with db\.AfterCommit(?<hint> \(name the context of this function literal, and use it instead of inner\))$`
				})

				return nil
			})
		})
	},
	// A query runs on the connection of its context, unless On gives it one.
	func(r *web.Request) error {
		return db.Transaction(r, func(tx context.Context) error {
			laravel.Background(tx, func(context.Context) error {
				Ran()
				_, err := db.Table("orders").Where("id", ">", 1).Count(tx) // want `the query ran on a transaction that has ended, so the work that ran it outlived the transaction: give work that outlives a transaction db\.Outside\(ctx\), or run it after the commit with db\.AfterCommit(?<hint> \(name the context of this function literal, and use it instead of tx\))$`

				return err
			})

			return nil
		})
	},
	func(r *web.Request) error {
		return db.Transaction(r, func(tx context.Context) error {
			laravel.Background(tx, func(context.Context) error {
				Ran()
				_, err := model.Query[Order]().Where("id", ">", 1).Get(tx) // want `the query ran on a transaction that has ended, so the work that ran it outlived the transaction: give work that outlives a transaction db\.Outside\(ctx\), or run it after the commit with db\.AfterCommit(?<hint> \(name the context of this function literal, and use it instead of tx\))$`

				return err
			})

			return nil
		})
	},
	func(r *web.Request) error {
		return db.Transaction(r, func(tx context.Context) error {
			laravel.Background(tx, func(context.Context) error {
				Ran()
				_, err := db.Table("orders").Value[time.Duration](tx, "id") // want `the query ran on a transaction that has ended, so the work that ran it outlived the transaction: give work that outlives a transaction db\.Outside\(ctx\), or run it after the commit with db\.AfterCommit(?<hint> \(name the context of this function literal, and use it instead of tx\))$`

				return err
			})

			return nil
		})
	},
	func(r *web.Request) error {
		return db.Transaction(context.WithoutCancel(r), func(tx context.Context) error {
			laravel.Background(tx, func(ctx context.Context) error {
				Ran()
				_, err := db.Table("orders").On(db.From(ctx)).Where("id", ">", 1).Count(tx)

				return err
			})

			return nil
		})
	},
	func(r *web.Request) error {
		return db.Transaction(context.WithoutCancel(r), func(tx context.Context) error {
			laravel.Background(tx, func(ctx context.Context) error {
				Ran()
				_, err := db.From(ctx).Exec(tx, "delete from orders")

				return err
			})

			return nil
		})
	},
	// An HTTP request has no transaction.
	func(r *web.Request) error {
		return db.Transaction(context.WithoutCancel(r), func(tx context.Context) error {
			laravel.Background(tx, func(context.Context) error {
				Ran()

				return webhooks.Send(tx, URL)
			})

			return nil
		})
	},
	func(r *web.Request) error {
		return db.Transaction(context.WithoutCancel(r), func(tx context.Context) error {
			laravel.Background(tx, func(context.Context) error {
				Ran()

				return announce(tx, &Order{}) // want `the query ran on a transaction that has ended, so the work that ran it outlived the transaction: give work that outlives a transaction db\.Outside\(ctx\), or run it after the commit with db\.AfterCommit(?<hint> \(name the context of this function literal, and use it instead of tx\))$`
			})

			return nil
		})
	},
	// What the work starts runs after the commit too.
	func(r *web.Request) error {
		return db.Transaction(r, func(tx context.Context) error {
			laravel.Background(tx, func(ctx context.Context) error {
				laravel.Background(ctx, func(context.Context) error {
					Ran()

					return model.Create(tx, &Order{}) // want `the query ran on a transaction that has ended, so the work that ran it outlived the transaction: give work that outlives a transaction db\.Outside\(ctx\), or run it after the commit with db\.AfterCommit(?<hint> \(name the context of this function literal, and use it instead of tx\))$`
				})

				return nil
			})

			return nil
		})
	},
	func(r *web.Request) error {
		return db.Transaction(r, func(tx context.Context) error {
			laravel.Background(tx, func(ctx context.Context) error {
				_, err := cache.Flexible(ctx, "orders", 0, time.Hour, func(context.Context) (int, error) {
					Ran()

					return model.Query[Order]().Count(tx) // want `the query ran on a transaction that has ended, so the work that ran it outlived the transaction: give work that outlives a transaction db\.Outside\(ctx\), or run it after the commit with db\.AfterCommit(?<hint> \(name the context of this function literal, and use it instead of tx\))$`
				})

				return err
			})

			return nil
		})
	},
	// The function of the cache is given what the cache is given, the ended transaction.
	func(r *web.Request) error {
		return db.Transaction(r, func(tx context.Context) error {
			return db.AfterCommit(tx, func(context.Context) error {
				_, err := cache.Remember(tx, "count", time.Hour, func(ctx context.Context) (int, error) {
					Ran()

					return model.Query[Order]().Count(tx) // want `the query ran on a transaction that has ended, so the work that ran it outlived the transaction: give work that outlives a transaction db\.Outside\(ctx\), or run it after the commit with db\.AfterCommit$`
				})

				return err
			})
		})
	},
	func(r *web.Request) error {
		return db.Transaction(r, func(tx context.Context) error {
			return db.AfterCommit(tx, func(ctx context.Context) error {
				_, err := cache.Flexible(tx, "fresh", time.Hour, time.Hour, func(ctx context.Context) (int, error) {
					Ran()

					return model.Query[Order]().Count(tx) // want `the query ran on a transaction that has ended, so the work that ran it outlived the transaction: give work that outlives a transaction db\.Outside\(ctx\), or run it after the commit with db\.AfterCommit$`
				})

				return err
			})
		})
	},
	func(r *web.Request) error {
		return db.Transaction(r, func(tx context.Context) error {
			return db.AfterCommit(tx, func(ctx context.Context) error {
				return db.Transaction(ctx, func(inner context.Context) error {
					Ran()

					return model.Create(tx, &Order{}) // want `the query ran on a transaction that has ended, so the work that ran it outlived the transaction: give work that outlives a transaction db\.Outside\(ctx\), or run it after the commit with db\.AfterCommit(?<hint> \(use inner instead of tx, whose transaction has ended\))$`
				})
			})
		})
	},
	func(r *web.Request) error {
		return db.Transaction(r, func(tx context.Context) error {
			return db.AfterCommit(tx, func(context.Context) error {
				return db.Transaction(r, func(inner context.Context) error {
					Ran()

					return model.Create(tx, &Order{}) // want `the query ran on a transaction that has ended, so the work that ran it outlived the transaction: give work that outlives a transaction db\.Outside\(ctx\), or run it after the commit with db\.AfterCommit(?<hint> \(use inner instead of tx, whose transaction has ended\))$`
				})
			})
		})
	},
	// The name of the work's context stands for another one.
	func(r *web.Request) error {
		return db.Transaction(r, func(tx context.Context) error {
			return db.AfterCommit(tx, func(ctx context.Context) error {
				Ran()
				ctx = tx

				return errors.Join(ctx.Err(), model.Create(tx, &Order{})) // want `the query ran on a transaction that has ended, so the work that ran it outlived the transaction: give work that outlives a transaction db\.Outside\(ctx\), or run it after the commit with db\.AfterCommit$`
			})
		})
	},
	func(r *web.Request) error {
		return db.Transaction(r, func(tx context.Context) error {
			return db.AfterCommit(tx, func(ctx context.Context) error {
				Ran()
				if ctx := tx; ctx != nil {
					return model.Create(tx, &Order{}) // want `the query ran on a transaction that has ended, so the work that ran it outlived the transaction: give work that outlives a transaction db\.Outside\(ctx\), or run it after the commit with db\.AfterCommit$`
				}

				return ctx.Err()
			})
		})
	},
}

// announce posts the order, and then saves it.
func announce(ctx context.Context, order *Order) error {
	if _, err := httpclient.Post(ctx, URL); err != nil {
		return err
	}

	return model.Create(ctx, order)
}
