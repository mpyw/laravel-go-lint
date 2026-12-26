// Package committed holds handlers that answer a failure in a transaction.
package committed

import (
	"context"
	"errors"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"
)

// Order is a row that a handler writes.
type Order struct {
	ID     int64
	Number string
}

// Item is a part of an order. Its number is unique.
type Item struct {
	ID     int64
	Number string
}

func respond(res *web.Response, err error) *web.Response {
	if err != nil {
		return web.Fail(err)
	}
	return res
}

func order(ctx context.Context) *Order { return &Order{Number: "1"} }

func item(ctx context.Context) *Item { return &Item{Number: "taken"} }

// Cases are handlers that commit the transaction, and answer with the failure of the item.
// SQLite and MySQL then keep the order.
var Cases = []func(r *web.Request) *web.Response{
	func(r *web.Request) *web.Response {
		return respond(db.TransactionValue(r, func(ctx context.Context) (*web.Response, error) {
			if err := model.Create(ctx, order(ctx)); err != nil {
				return nil, err
			}
			if err := model.Create(ctx, item(ctx)); err != nil {
				return web.Fail(err), nil // want `^the transaction isn't rolled back here, since its function returns a nil error: return err, and call web\.Fail outside the transaction$`
			}
			return web.NoContent(), nil
		}))
	},
	func(r *web.Request) *web.Response {
		var res *web.Response
		err := db.Transaction(r, func(ctx context.Context) error {
			err := model.Create(ctx, order(ctx))
			if err != nil {
				return err
			}
			err = model.Create(ctx, item(ctx))
			if err != nil {
				res = web.Fail(fmt.Errorf("item: %w", err)) // want `^the transaction isn't rolled back here, since its function returns a nil error: return fmt\.Errorf\("item: %w", err\), and call web\.Fail outside the transaction`
				return nil
			}
			res = web.NoContent()
			return nil
		})
		return respond(res, err)
	},
	func(r *web.Request) *web.Response {
		return respond(db.TransactionValueWithAttempts(r, 3, func(ctx context.Context) (*web.Response, error) {
			_, err := db.Table("orders").InsertGetID(ctx, db.Values{"number": "1"})
			if err != nil {
				return nil, err
			}
			if _, err := db.Table("items").InsertGetID(ctx, db.Values{"number": "taken"}); err != nil {
				return web.Fail(err), nil // want `^the transaction isn't rolled back here, since its function returns a nil error: return err, and call web\.Fail outside the transaction`
			}
			return web.NoContent(), nil
		}))
	},
	func(r *web.Request) *web.Response {
		var res *web.Response
		err := db.TransactionWithAttempts(r, 2, func(ctx context.Context) error {
			db.Table("orders").Insert(ctx, db.Values{"number": "1"})
			if err := db.Table("items").Where("id", ">", 0).Insert(ctx, db.Values{"number": "taken"}); err != nil {
				res = web.Fail(err) // want `^the transaction isn't rolled back here, since its function returns a nil error: return err, and call web\.Fail outside the transaction`
				return nil
			}
			return nil
		})
		return respond(res, err)
	},
	func(r *web.Request) *web.Response {
		return respond(db.TransactionValue(r, func(ctx context.Context) (*web.Response, error) {
			if err := model.Create(ctx, order(ctx)); err != nil {
				return nil, err
			}
			_, err := model.Query[Item]().Where("number", "=", "other").Update(ctx, db.Values{"number": "2"})
			if err != nil {
				return nil, err
			}
			if _, err = model.Query[Item]().Where("number", "=", "2").Update(ctx, db.Values{"number": "3"}); err != nil {
				return nil, err
			}
			if err := model.Create(ctx, item(ctx)); err != nil {
				return web.Fail(err), nil // want `^the transaction isn't rolled back here, since its function returns a nil error: return err, and call web\.Fail outside the transaction`
			}
			return web.NoContent(), nil
		}))
	},
	// The failure is given another status.
	func(r *web.Request) *web.Response {
		return respond(db.TransactionValue(r, func(ctx context.Context) (*web.Response, error) {
			if err := model.Create(ctx, order(ctx)); err != nil {
				return nil, err
			}
			if err := model.Create(ctx, item(ctx)); err != nil {
				return web.Fail(&web.Error{Status: 409, Err: err}), nil // want `^the transaction isn't rolled back here, since its function returns a nil error: return the error, and call web\.Fail outside the transaction`
			}
			return web.NoContent(), nil
		}))
	},
	// The write that fails is that of a builder.
	func(r *web.Request) *web.Response {
		return respond(db.TransactionValue(r, func(ctx context.Context) (*web.Response, error) {
			if err := model.Create(ctx, order(ctx)); err != nil {
				return nil, err
			}
			if err := model.Create(ctx, &Item{Number: "new"}); err != nil {
				return nil, err
			}
			if _, err := db.Table("items").UpdateFrom(ctx, "orders as o", func(q *db.Query) *db.Query {
				return q.WhereColumn("o.id", "<>", "items.id").WhereEq("items.number", "new")
			}, db.Values{"number": "taken"}); err != nil {
				return web.Fail(err), nil // want `^the transaction isn't rolled back here, since its function returns a nil error: return err, and call web\.Fail outside the transaction`
			}
			return web.NoContent(), nil
		}))
	},
	func(r *web.Request) *web.Response {
		return respond(db.TransactionValue(r, func(ctx context.Context) (*web.Response, error) {
			if err := model.Create(ctx, order(ctx)); err != nil {
				return nil, err
			}
			if err := model.Create(ctx, &Item{Number: "new"}); err != nil {
				return nil, err
			}
			if _, err := model.Query[Item]().Where("number", "=", "new").Update(ctx, db.Values{"number": "taken"}); err != nil {
				return web.Fail(err), nil // want `^the transaction isn't rolled back here, since its function returns a nil error: return err, and call web\.Fail outside the transaction`
			}
			return web.NoContent(), nil
		}))
	},
}

func attempts(pin string) error { return errors.New("the pin is wrong") }

var chosen = db.Table("items")

var other *db.DB

func items() *db.Query { return db.Table("items") }

var made = items

func detach(ctx *context.Context) { *ctx = db.Outside(*ctx) }

// Silent are the right handlers.
var Silent = []func(r *web.Request) *web.Response{
	// Nothing was written before the write that fails.
	func(r *web.Request) *web.Response {
		return respond(db.TransactionValue(r, func(ctx context.Context) (*web.Response, error) {
			if err := model.Create(ctx, item(ctx)); err != nil {
				return web.Fail(err), nil
			}
			return web.NoContent(), nil
		}))
	},
	// The count of the attempts is kept for a wrong pin.
	func(r *web.Request) *web.Response {
		return respond(db.TransactionValue(r, func(ctx context.Context) (*web.Response, error) {
			if err := model.Create(ctx, order(ctx)); err != nil {
				return nil, err
			}
			if err := attempts(r.PathValue("pin")); err != nil {
				return web.Fail(err), nil
			}
			return web.NoContent(), nil
		}))
	},
	// One of the writes is outside the transaction.
	func(r *web.Request) *web.Response {
		return respond(db.TransactionValue(r, func(ctx context.Context) (*web.Response, error) {
			if err := model.Create(db.Outside(ctx), order(ctx)); err != nil {
				return nil, err
			}
			if err := model.Create(ctx, item(ctx)); err != nil {
				return web.Fail(err), nil
			}
			return web.NoContent(), nil
		}))
	},
	func(r *web.Request) *web.Response {
		return respond(db.TransactionValue(r, func(ctx context.Context) (*web.Response, error) {
			if err := model.Create(ctx, order(ctx)); err != nil {
				return nil, err
			}
			if err := model.Create(db.Outside(ctx), item(ctx)); err != nil {
				return web.Fail(err), nil
			}
			return web.NoContent(), nil
		}))
	},
	func(r *web.Request) *web.Response {
		return respond(db.TransactionValue(r, func(ctx context.Context) (*web.Response, error) {
			ctx = db.Outside(ctx)
			if err := model.Create(ctx, order(ctx)); err != nil {
				return nil, err
			}
			if err := model.Create(ctx, item(ctx)); err != nil {
				return web.Fail(err), nil
			}
			return web.NoContent(), nil
		}))
	},
	// A query that may be on another connection.
	func(r *web.Request) *web.Response {
		return respond(db.TransactionValue(r, func(ctx context.Context) (*web.Response, error) {
			if err := chosen.Insert(ctx, db.Values{"number": "1"}); err != nil {
				return nil, err
			}
			if err := model.Create(ctx, item(ctx)); err != nil {
				return web.Fail(err), nil
			}
			return web.NoContent(), nil
		}))
	},
	// The write before may not run.
	func(r *web.Request) *web.Response {
		return respond(db.TransactionValue(r, func(ctx context.Context) (*web.Response, error) {
			if r.PathValue("order") != "" {
				if err := model.Create(ctx, order(ctx)); err != nil {
					return nil, err
				}
			}
			if err := model.Create(ctx, item(ctx)); err != nil {
				return web.Fail(err), nil
			}
			return web.NoContent(), nil
		}))
	},
	// The branch is for one failure, or does more than answer.
	func(r *web.Request) *web.Response {
		return respond(db.TransactionValue(r, func(ctx context.Context) (*web.Response, error) {
			if err := model.Create(ctx, order(ctx)); err != nil {
				return nil, err
			}
			if err := model.Create(ctx, item(ctx)); err != nil && errors.Is(err, context.Canceled) {
				return web.Fail(err), nil
			}
			if err := model.Create(ctx, item(ctx)); err != nil {
				fmt.Println(err)
				return web.Fail(err), nil
			}
			return web.NoContent(), nil
		}))
	},
	// The error isn't the write's, or the response isn't its failure.
	func(r *web.Request) *web.Response {
		return respond(db.TransactionValue(r, func(ctx context.Context) (*web.Response, error) {
			if err := model.Create(ctx, order(ctx)); err != nil {
				return nil, err
			}
			err := model.Create(ctx, item(ctx))
			other := attempts("")
			if other != nil {
				return web.Fail(other), nil
			}
			if err == nil {
				return web.NoContent(), nil
			}
			if err != nil {
				return web.Fail(errors.New("no")), nil
			}
			return nil, err
		}))
	},
	func(r *web.Request) *web.Response {
		return respond(db.TransactionValue(r, func(ctx context.Context) (*web.Response, error) {
			if err := model.Create(ctx, order(ctx)); err != nil {
				return nil, err
			}
			if err := model.Create(ctx, item(ctx)); err != nil {
				return web.Redirect("/orders").With("error", err.Error()), nil
			}
			return web.NoContent(), nil
		}))
	},
	func(r *web.Request) *web.Response {
		return respond(db.TransactionValue(r, func(ctx context.Context) (*web.Response, error) {
			if err := model.Create(ctx, order(ctx)); err != nil {
				return nil, err
			}
			if err := model.Create(ctx, item(ctx)); err != nil {
				res := web.Fail(err)
				return res, err
			}
			return web.NoContent(), nil
		}))
	},
	// A variable of the function itself is lost with it.
	func(r *web.Request) *web.Response {
		err := db.Transaction(r, func(ctx context.Context) error {
			var res *web.Response
			if err := model.Create(ctx, order(ctx)); err != nil {
				return err
			}
			if err := model.Create(ctx, item(ctx)); err != nil {
				res = web.Fail(err)
				return nil
			}
			_ = res
			return nil
		})
		return respond(web.NoContent(), err)
	},
	// The transaction around this one rolls back, and a context may be that of one.
	func(r *web.Request) *web.Response {
		var res *web.Response
		err := db.Transaction(r, func(outer context.Context) (err error) {
			res, err = db.TransactionValue(outer, func(ctx context.Context) (*web.Response, error) {
				if err := model.Create(ctx, order(ctx)); err != nil {
					return nil, err
				}
				if err := model.Create(ctx, item(ctx)); err != nil {
					return web.Fail(err), nil
				}
				return web.NoContent(), nil
			})
			if err == nil && res.Status >= 400 {
				return errors.New("the item is taken")
			}
			return err
		})
		if res != nil {
			return res
		}
		return respond(res, err)
	},
	func(r *web.Request) *web.Response { return respond(buy(r)) },
	// No transaction.
	func(r *web.Request) *web.Response {
		if err := model.Create(r, order(r)); err != nil {
			return web.Fail(err)
		}
		if err := model.Create(r, item(r)); err != nil {
			return web.Fail(err)
		}
		return web.NoContent()
	},
	// The context has no name, or its address is taken.
	func(r *web.Request) *web.Response {
		return respond(db.TransactionValue(r, func(context.Context) (*web.Response, error) {
			if err := model.Create(r, order(r)); err != nil {
				return nil, err
			}
			if err := model.Create(r, item(r)); err != nil {
				return web.Fail(err), nil
			}
			return web.NoContent(), nil
		}))
	},
	func(r *web.Request) *web.Response {
		return respond(db.TransactionValue(r, func(ctx context.Context) (*web.Response, error) {
			detach(&ctx)
			if err := model.Create(ctx, order(ctx)); err != nil {
				return nil, err
			}
			if err := model.Create(ctx, item(ctx)); err != nil {
				return web.Fail(err), nil
			}
			return web.NoContent(), nil
		}))
	},
	// Queries that may be on another connection.
	func(r *web.Request) *web.Response {
		return respond(db.TransactionValue(r, func(ctx context.Context) (*web.Response, error) {
			items().Insert(ctx, db.Values{"number": "1"})
			made().Insert(ctx, db.Values{"number": "2"})
			db.Table("orders").On(other).Insert(ctx, db.Values{"number": "3"})
			if err := model.Create(ctx, item(ctx)); err != nil {
				return web.Fail(err), nil
			}
			return web.NoContent(), nil
		}))
	},
	// The branch answers in another way.
	func(r *web.Request) *web.Response {
		var res *web.Response
		var last struct {
			res *web.Response
			err error
		}
		err := db.Transaction(r, func(ctx context.Context) error {
			made := 1
			if err := model.Create(ctx, order(ctx)); err != nil {
				return err
			}
			if last.err = model.Create(ctx, item(ctx)); last.err != nil {
				return nil
			}
			err := attempts("")
			if other := model.Create(ctx, item(ctx)); err != nil {
				return other
			}
			if last.err = model.Create(ctx, item(ctx)); err != nil {
				return nil
			}
			if err := model.Create(ctx, item(ctx)); err != nil {
			}
			if err := model.Create(ctx, item(ctx)); err != nil {
				return nil
			}
			if err := model.Create(ctx, item(ctx)); err != nil {
				last.res = web.Fail(err)
				return nil
			}
			if err := model.Create(ctx, item(ctx)); err != nil {
				res = web.NoContent()
				res, last.res = web.Fail(err), res
				return nil
			}
			_ = made
			return nil
		})
		return respond(res, err)
	},
	func(r *web.Request) *web.Response {
		return respond(db.TransactionValue(r, func(ctx context.Context) (*web.Response, error) {
			if err := model.Create(ctx, order(ctx)); err != nil {
				return nil, err
			}
			saved := web.NoContent()
			if err := model.Create(ctx, item(ctx)); err != nil {
				return saved, nil
			}
			if err := model.Create(ctx, item(ctx)); err != nil {
				return web.NoContent(), nil
			}
			if err := model.Create(ctx, item(ctx)); err != nil {
				return web.Fail(errors.New("the item is taken")), nil
			}
			return saved, nil
		}))
	},
	// A function that isn't written here.
	func(r *web.Request) *web.Response {
		return respond(db.TransactionValue(r, place))
	},
}

func place(ctx context.Context) (*web.Response, error) { return web.NoContent(), nil }

// buy may be called in a transaction.
func buy(ctx context.Context) (*web.Response, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (*web.Response, error) {
		if err := model.Create(ctx, order(ctx)); err != nil {
			return nil, err
		}
		if err := model.Create(ctx, item(ctx)); err != nil {
			return web.Fail(err), nil
		}
		return web.NoContent(), nil
	})
}
