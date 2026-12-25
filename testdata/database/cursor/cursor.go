// Package cursor holds loops over a cursor in a transaction, for dbquery. The
// oracle runs each case of Transactions, Seeders, and Migrations on a database
// with two members. One with a want must fail with the framework's words, and one
// without must pass.
package cursor

import (
	"context"
	"fmt"
	"log"

	"go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"example.com/app/database/cursor/members"
)

type (
	// A Case opens a transaction, and loops over a cursor in it.
	Case   func(ctx context.Context) error
	member = members.Member
	// A list has a Cursor that isn't the framework's.
	list []member
)

func (l list) Cursor(context.Context) func(yield func(int, member) bool) {
	return func(yield func(int, member) bool) {
		for i, m := range l {
			if !yield(i, m) {
				return
			}
		}
	}
}

const all = "select id, name from members"

// Transactions are the cases of db.Transaction and the functions like it.
var Transactions = []Case{
	func(ctx context.Context) error {
		return db.Transaction(ctx, func(tx context.Context) error {
			for m, err := range db.Cursor[member](tx, all) {
				if err != nil {
					return err
				}
				m.Name += "!"
				if err := model.Save(tx, &m); err != nil { // want `a cursor holds the transaction's connection until its loop ends: read the rows with Select or Get first when the loop needs to run queries`
					return err
				}
			}
			return nil
		})
	},
	func(ctx context.Context) error {
		return db.TransactionWithAttempts(ctx, 2, func(tx context.Context) error {
			for m, err := range db.Table("members").OrderBy("id").Cursor[member](tx) {
				if err != nil {
					return err
				}
				_, err = db.Exec(tx, "update members set name = 'x' where id = ?", m.ID) // want `a cursor holds the transaction's connection until its loop ends: read the rows with Select or Get first when the loop needs to run queries`
				if err != nil {
					return err
				}
			}
			return nil
		})
	},
	func(ctx context.Context) error {
		_, err := db.TransactionValue(ctx, func(tx context.Context) (int, error) {
			for m, err := range model.Query[member]().OrderBy("id").Cursor(tx) {
				if err != nil {
					return 0, err
				}
				if _, err := db.Table("members").WhereEq("id", m.ID).Delete(tx); err != nil { // want `a cursor holds the transaction's connection until its loop ends: read the rows with Select or Get first when the loop needs to run queries`
					return 0, err
				}
			}
			return 1, nil
		})
		return err
	},
	func(ctx context.Context) error {
		_, err := db.TransactionValueWithAttempts(ctx, 2, func(tx context.Context) (int, error) {
			for _, err := range db.Cursor[member](tx, all) {
				if err != nil {
					return 0, err
				}
				return db.Table("members").Count(tx) // want `a cursor holds the transaction's connection until its loop ends: read the rows with Select or Get first when the loop needs to run queries`
			}
			return 1, nil
		})
		return err
	},

	// A function that queries with its context, in this package and in another.
	func(ctx context.Context) error {
		return db.Transaction(ctx, func(tx context.Context) error {
			for m, err := range db.Cursor[member](tx, all) {
				if err != nil {
					return err
				}
				if err := rename(tx, m.ID); err != nil { // want `a cursor holds the transaction's connection until its loop ends: read the rows with Select or Get first when the loop needs to run queries`
					return err
				}
			}
			return nil
		})
	},
	func(ctx context.Context) error {
		return db.Transaction(ctx, func(tx context.Context) error {
			for m, err := range db.Cursor[member](tx, all) {
				if err != nil {
					return err
				}
				if err := members.Forget(tx, m.ID); err != nil { // want `a cursor holds the transaction's connection until its loop ends: read the rows with Select or Get first when the loop needs to run queries`
					return err
				}
			}
			return nil
		})
	},

	// A variable of the context, a nested transaction, and a nested cursor.
	func(ctx context.Context) error {
		return db.Transaction(ctx, func(tx context.Context) error {
			same := tx
			for m, err := range db.Cursor[member](same, all) {
				if err != nil {
					return err
				}
				if err := rename(tx, m.ID); err != nil { // want `a cursor holds the transaction's connection until its loop ends: read the rows with Select or Get first when the loop needs to run queries`
					return err
				}
			}
			return nil
		})
	},
	func(ctx context.Context) error {
		return db.Transaction(ctx, func(tx context.Context) error {
			for m, err := range db.Cursor[member](tx, all) {
				if err != nil {
					return err
				}
				if err := db.Transaction(tx, func(inner context.Context) error { return rename(inner, m.ID) }); err != nil { // want `a cursor holds the transaction's connection until its loop ends: read the rows with Select or Get first when the loop needs to run queries`
					return err
				}
			}
			return nil
		})
	},
	func(ctx context.Context) error {
		return db.Transaction(ctx, func(tx context.Context) error {
			for _, err := range db.Cursor[member](tx, all) {
				if err != nil {
					return err
				}
				for m, err := range db.Table("members").Cursor[member](tx) { // want `a cursor holds the transaction's connection until its loop ends: read the rows with Select or Get first when the loop needs to run queries`
					if err != nil {
						return err
					}
					if err := rename(tx, m.ID); err != nil {
						return err
					}
				}
			}
			return nil
		})
	},
	// A cursor in the savepoint of another transaction.
	func(ctx context.Context) error {
		return db.Transaction(ctx, func(outer context.Context) error {
			return db.Transaction(outer, func(inner context.Context) error {
				for m, err := range db.Cursor[member](inner, all) {
					if err != nil {
						return err
					}
					if err := rename(inner, m.ID); err != nil { // want `a cursor holds the transaction's connection until its loop ends: read the rows with Select or Get first when the loop needs to run queries`
						return err
					}
				}
				return nil
			})
		})
	},

	// What an if of the loop's error holds besides its body.
	func(ctx context.Context) error {
		return db.Transaction(ctx, func(tx context.Context) error {
			for m, err := range db.Cursor[member](tx, all) {
				if err != nil {
					return err
				} else if err := rename(tx, m.ID); err != nil { // want `a cursor holds the transaction's connection until its loop ends: read the rows with Select or Get first when the loop needs to run queries`
					return err
				}
			}
			return nil
		})
	},
	func(ctx context.Context) error {
		return db.Transaction(ctx, func(tx context.Context) error {
			for m, err := range db.Cursor[member](tx, all) {
				if err = rename(tx, m.ID); err != nil { // want `a cursor holds the transaction's connection until its loop ends: read the rows with Select or Get first when the loop needs to run queries`
					return err
				}
			}
			return nil
		})
	},
	func(ctx context.Context) error {
		return db.Transaction(ctx, func(tx context.Context) error {
			for m, err := range db.Cursor[member](tx, all) {
				if err != nil {
					return err
				}
				if m.ID > 1 {
					continue
				}
				for range 2 {
					if m.ID != 0 {
						return rename(tx, m.ID) // want `a cursor holds the transaction's connection until its loop ends: read the rows with Select or Get first when the loop needs to run queries`
					}
				}
			}
			return nil
		})
	},

	func(ctx context.Context) error {
		return db.Transaction(ctx, func(tx context.Context) error {
			for m, err := range db.Cursor[member](tx, all) {
				defer func() { log.Print(err) }()
				if err != nil {
					return err
				}
				return rename(tx, m.ID) // want `a cursor holds the transaction's connection until its loop ends: read the rows with Select or Get first when the loop needs to run queries`
			}
			return nil
		})
	},
	func(ctx context.Context) error {
		return db.Transaction(ctx, func(tx context.Context) error {
			var last *member
			for m, err := range db.Cursor[member](tx, all) {
				if err != nil {
					return err
				}
				if last != nil {
					return rename(tx, last.ID) // want `a cursor holds the transaction's connection until its loop ends: read the rows with Select or Get first when the loop needs to run queries`
				}
				last = &m
			}
			return nil
		})
	},
	func(ctx context.Context) error {
		return db.Transaction(ctx, func(tx context.Context) error {
			for _, err := range db.Cursor[member](tx, all) {
				if err != nil {
					return err
				}
				for i := range 2 {
					return rename(tx, int64(i)) // want `a cursor holds the transaction's connection until its loop ends: read the rows with Select or Get first when the loop needs to run queries`
				}
			}
			return nil
		})
	},

	// Rows that are read first, and a loop that reads them by the page.
	func(ctx context.Context) error {
		return db.Transaction(ctx, func(tx context.Context) error {
			all, err := db.Select[member](tx, all)
			if err != nil {
				return err
			}
			for _, m := range all {
				if err := rename(tx, m.ID); err != nil {
					return err
				}
			}
			return nil
		})
	},
	func(ctx context.Context) error {
		return db.Transaction(ctx, func(tx context.Context) error {
			for m, err := range model.Query[member]().LazyByID(tx, 1) {
				if err != nil {
					return err
				}
				if err := rename(tx, m.ID); err != nil {
					return err
				}
			}
			return nil
		})
	},
	// Queries before and after the loop, and a loop without one.
	func(ctx context.Context) error {
		return db.Transaction(ctx, func(tx context.Context) error {
			if err := rename(tx, 1); err != nil {
				return err
			}
			names := ""
			for m, err := range db.Cursor[member](tx, all) {
				if err != nil {
					return err
				}
				names += fmt.Sprint(m.Name)
			}
			return rename(tx, 2)
		})
	},
	// A query for the error of the cursor, which then holds nothing.
	func(ctx context.Context) error {
		return db.Transaction(ctx, func(tx context.Context) error {
			for _, err := range db.Cursor[member](tx, "select missing from members") {
				if err != nil {
					return rename(tx, 1)
				}
			}
			return nil
		})
	},
	func(ctx context.Context) error {
		return db.Transaction(ctx, func(tx context.Context) error {
			for _, err := range db.Cursor[member](tx, "select missing from members") {
				if err == nil {
					continue
				}
				return rename(tx, 1)
			}
			return nil
		})
	},
	func(ctx context.Context) error {
		return db.Transaction(ctx, func(tx context.Context) error {
			for _, err := range db.Cursor[member](tx, "select missing from members") {
				if func() bool { return err != nil }() {
					return rename(tx, 1)
				}
			}
			return nil
		})
	},
	// Work that the loop puts off until it has ended.
	func(ctx context.Context) error {
		return db.Transaction(ctx, func(tx context.Context) error {
			var later []func() error
			for m, err := range db.Cursor[member](tx, all) {
				if err != nil {
					return err
				}
				later = append(later, func() error { return rename(tx, m.ID) })
			}
			for _, do := range later {
				if err := do(); err != nil {
					return err
				}
			}
			return nil
		})
	},
	func(ctx context.Context) error {
		return db.Transaction(ctx, func(tx context.Context) (err error) {
			for m, failure := range db.Cursor[member](tx, all) {
				if failure != nil {
					return failure
				}
				defer rename(tx, m.ID)
			}
			return nil
		})
	},
	// Contexts of other connections, and of none.
	func(ctx context.Context) error {
		return db.Transaction(ctx, func(tx context.Context) error {
			for m, err := range db.Cursor[member](tx, all) {
				if err != nil {
					return err
				}
				if _, err := db.Table("members").WhereEq("id", m.ID).Exists(db.Outside(tx)); err != nil {
					return err
				}
			}
			return nil
		})
	},
	func(ctx context.Context) error {
		return db.Transaction(ctx, func(tx context.Context) error {
			for m, err := range db.Cursor[member](db.Outside(tx), all) {
				if err != nil {
					return err
				}
				if err := rename(tx, m.ID); err != nil {
					return err
				}
			}
			return nil
		})
	},
	func(ctx context.Context) error {
		pool := db.From(ctx)
		return db.Transaction(ctx, func(tx context.Context) error {
			for m, err := range db.Table("members").On(pool).Cursor[member](tx) {
				if err != nil {
					return err
				}
				if _, err := db.Table("members").WhereEq("id", m.ID).Exists(tx); err != nil {
					return err
				}
			}
			for m, err := range db.Cursor[member](tx, all) {
				if err != nil {
					return err
				}
				if _, err := db.Table("members").On(pool).WhereEq("id", m.ID).Exists(tx); err != nil {
					return err
				}
			}
			for m, err := range model.Query[member]().On(pool).Cursor(tx) {
				if err != nil {
					return err
				}
				if _, err := db.Table("members").WhereEq("id", m.ID).Exists(tx); err != nil {
					return err
				}
			}
			return nil
		})
	},
	func(ctx context.Context) error {
		return db.Transaction(ctx, func(tx context.Context) error {
			for _, m := range (list{{ID: 1}}).Cursor(tx) {
				if err := rename(tx, m.ID); err != nil {
					return err
				}
			}
			return nil
		})
	},
	// Outside a transaction, each query has a connection of its own.
	func(ctx context.Context) error {
		for m, err := range db.Cursor[member](ctx, all) {
			if err != nil {
				return err
			}
			if _, err := db.Table("members").WhereEq("id", m.ID).Exists(ctx); err != nil {
				return err
			}
		}
		return nil
	},
	func(ctx context.Context) error {
		return Transaction(ctx, func(ctx context.Context) error {
			for m, err := range db.Cursor[member](ctx, all) {
				if err != nil {
					return err
				}
				if _, err := db.Table("members").WhereEq("id", m.ID).Exists(ctx); err != nil {
					return err
				}
			}
			return nil
		})
	},
}

// Transaction isn't db's.
func Transaction(ctx context.Context, run func(ctx context.Context) error) error { return run(ctx) }

func rename(ctx context.Context, id int64) error {
	_, err := db.Table("members").WhereEq("id", id).Update(ctx, db.Values{"name": "renamed"})
	return err
}

// Seeders run in one transaction.
var Seeders = []laravel.Seeder{
	{Name: "literal", Run: func(ctx context.Context) error {
		for m, err := range db.Cursor[member](ctx, all) {
			if err != nil {
				return err
			}
			if err := rename(ctx, m.ID); err != nil { // want `a cursor holds the transaction's connection until its loop ends: read the rows with Select or Get first when the loop needs to run queries`
				return err
			}
		}
		return nil
	}},
	{Name: "named", Run: seed},
	{Name: "again", Run: seed},
	{Name: "fine", Run: func(ctx context.Context) error { return rename(ctx, 1) }},
}

func seed(ctx context.Context) error {
	for m, err := range db.Cursor[member](ctx, all) {
		if err != nil {
			return err
		}
		if err := rename(ctx, m.ID); err != nil { // want `a cursor holds the transaction's connection until its loop ends: read the rows with Select or Get first when the loop needs to run queries`
			return err
		}
	}
	return nil
}

// Migrations each run in a transaction, but for those with NoTransaction.
var Migrations = []db.Migration{
	{Name: "in_a_transaction", Run: backfill},
	{Name: "in_one_too", NoTransaction: false, Run: func(ctx context.Context) error {
		for m, err := range db.Cursor[member](ctx, all) {
			if err != nil {
				return err
			}
			if err := rename(ctx, m.ID); err != nil { // want `a cursor holds the transaction's connection until its loop ends: read the rows with Select or Get first when the loop needs to run queries`
				return err
			}
		}
		return nil
	}},
	{Name: "in_none", NoTransaction: true, Run: func(ctx context.Context) error {
		for m, err := range db.Cursor[member](ctx, all) {
			if err != nil {
				return err
			}
			if _, err := db.Table("members").WhereEq("id", m.ID).Exists(ctx); err != nil {
				return err
			}
		}
		return nil
	}},
}

func backfill(ctx context.Context) error {
	for m, err := range db.Cursor[member](ctx, all) {
		if err != nil {
			return err
		}
		if err := rename(ctx, m.ID); err != nil { // want `a cursor holds the transaction's connection until its loop ends: read the rows with Select or Get first when the loop needs to run queries`
			return err
		}
	}
	return nil
}
