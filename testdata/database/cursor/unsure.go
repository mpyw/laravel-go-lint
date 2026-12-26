package cursor

import (
	"context"
	"errors"

	"go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"example.com/app/database/cursor/members"
)

type (
	// A Broken is no model, since it has no ID.
	Broken struct{ Name string }
	// A Joined holds a join row, and its builder's Cursor runs no query.
	Joined struct {
		members.Member
		Join struct{ Role string } `model:"join"`
	}
)

// Unsure are loops that the analyzer leaves alone. The oracle doesn't run them:
// the framework refuses most of their queries.
var Unsure = []Case{
	// The cursor, its query, or the function of the transaction is in a variable.
	func(ctx context.Context) error {
		return db.Transaction(ctx, func(tx context.Context) error {
			rows := db.Cursor[member](tx, all)
			for m := range rows {
				if err := rename(tx, m.ID); err != nil {
					return err
				}
			}
			return nil
		})
	},
	func(ctx context.Context) error {
		q := db.Table("members")
		return db.Transaction(ctx, func(tx context.Context) error {
			for m, err := range q.Cursor[member](tx) {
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
		work := func(tx context.Context) error {
			for m, err := range db.Cursor[member](tx, all) {
				if err != nil {
					return err
				}
				if err := rename(tx, m.ID); err != nil {
					return err
				}
			}
			return nil
		}
		return db.Transaction(ctx, work)
	},
	func(ctx context.Context) error {
		return db.Transaction(ctx, func(tx context.Context) error {
			work := func() error {
				for m, err := range db.Cursor[member](tx, all) {
					if err != nil {
						return err
					}
					if err := rename(tx, m.ID); err != nil {
						return err
					}
				}
				return nil
			}
			return work()
		})
	},
	// The transaction's function may be any, and has a context without a name.
	func(ctx context.Context) error {
		return db.Transaction(ctx, func(context.Context) error { return errStop })
	},
	func(ctx context.Context) error { return db.Transaction(ctx, nil) },
	// A model that the framework panics on.
	func(ctx context.Context) error {
		return db.Transaction(ctx, func(tx context.Context) error {
			for _, err := range model.Query[Broken]().Cursor(tx) {
				if err != nil {
					return err
				}
				if err := rename(tx, 1); err != nil {
					return err
				}
			}
			return nil
		})
	},
	// A cursor that runs no query gives one error, and holds nothing.
	func(ctx context.Context) error {
		return db.Transaction(ctx, func(tx context.Context) error {
			for _, err := range model.Query[Joined]().Cursor(tx) {
				if err != nil {
					return err
				}
				if err := rename(tx, 1); err != nil {
					return err
				}
			}
			return nil
		})
	},
	// The loop's error is used in another way than if err != nil, so the code may
	// run for an error only.
	func(ctx context.Context) error {
		return db.Transaction(ctx, func(tx context.Context) error {
			for m, err := range db.Cursor[member](tx, all) {
				if errors.Is(err, errStop) {
					continue
				}
				if err := rename(tx, m.ID); err != nil {
					return err
				}
			}
			return nil
		})
	},
	func(ctx context.Context) error {
		return db.Transaction(ctx, func(tx context.Context) error {
			for m, err := range db.Cursor[member](tx, all) {
				if err != errStop {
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
		return db.Transaction(ctx, func(tx context.Context) error {
			var m member
			var err error
			for m, err = range db.Cursor[member](tx, all) {
				if err := rename(tx, m.ID); err != nil {
					return err
				}
			}
			return err
		})
	},
	// A goroutine waits for the cursor, or fails when it runs before the end.
	func(ctx context.Context) error {
		return db.Transaction(ctx, func(tx context.Context) error {
			for m, err := range db.Cursor[member](tx, all) {
				if err != nil {
					return err
				}
				go rename(tx, m.ID)
			}
			return nil
		})
	},
	// A context made from the transaction's.
	func(ctx context.Context) error {
		return db.Transaction(ctx, func(tx context.Context) error {
			for m, err := range db.Cursor[member](tx, all) {
				if err != nil {
					return err
				}
				if err := rename(db.Concurrent(tx), m.ID); err != nil {
					return err
				}
			}
			return nil
		})
	},
	// A function that loops, which a transaction may call.
	func(ctx context.Context) error { return db.Transaction(ctx, renameAll) },
}

func renameAll(ctx context.Context) error { return loop(ctx) }

func loop(ctx context.Context) error {
	for m, err := range db.Cursor[member](ctx, all) {
		if err != nil {
			return err
		}
		if err := rename(ctx, m.ID); err != nil {
			return err
		}
	}
	return nil
}

var (
	concurrently = true
	errStop      = errors.New("stop")
)

// Late are entries that may not run in a transaction, or hold no function.
var (
	Late     = []db.Migration{{Name: "maybe", NoTransaction: concurrently, Run: loop}}
	Unnamed  = []db.Migration{{"unkeyed", loop, false}}
	Borrowed = []laravel.Seeder{{Name: "elsewhere"}, {Name: "variable", Run: held}}
	held     = loop
)
