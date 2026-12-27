// Package aliasedlock holds the queries that lock a table by a name that isn't its alias,
// which dbquery reports in its own words. The oracle runs each case of Queries on SQLite,
// and reads the SQL that PostgreSQL and MySQL would get.
package aliasedlock

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/pagination"
)

const (
	orders = "orders"
	source = orders + " as o"
)

type (
	order struct{ ID, CustomerID int64 }
	// recent embeds the query, whose methods it has.
	recent struct{ *db.Query }
)

func o() *db.Query { return db.Table("orders as o") }

func same(q *db.Query) *db.Query { return q }

func rejoined(q *db.Query) *db.Query { return q.CrossJoin("orders") }

func on(q *db.Query) *db.Query { return q.WhereColumn("c.id", "=", "o.customer_id") }

func again(q *db.Query) *db.Query { return q.WhereColumn("orders.id", "=", "o.id") }

func ids(ctx context.Context, q *db.Query) ([]int64, error) { return q.Pluck[int64](ctx, "o.id") }

// none takes what a read returns.
func none[T any](_ T, err error) error { return err }

// Queries are the cases. A database has the tables orders, with the columns id and
// customer_id, and customers, with id.
var Queries = []func(ctx context.Context) error{
	func(ctx context.Context) error {
		return none(db.Table("orders as o").Where("o.id", "=", 1).LockForUpdate().LockOnly("orders").Get[order](ctx)) // want `^LockOnly\("orders"\) makes this query fail on PostgreSQL and MySQL, since db\.Table gives orders the alias o: write "o"$`
	},
	func(ctx context.Context) error {
		return none(db.Table("orders as o").Join("customers as c", "c.id", "=", "o.customer_id").Select("o.*").LockOnly("orders").Get[order](ctx)) // want `^LockOnly\("orders"\) makes this query fail on PostgreSQL and MySQL, since db\.Table gives orders the alias o: write "o"$`
	},
	func(ctx context.Context) error {
		return none(db.Table("orders as o").LeftJoin("customers as c", "c.id", "=", "o.customer_id").Select("o.*").LockOnly("c", "orders").SkipLocked().Get[order](ctx)) // want `^LockOnly\("orders"\) makes this query fail on PostgreSQL and MySQL, since db\.Table gives orders the alias o: write "o"$`
	},
	func(ctx context.Context) error {
		return none((db.Table("main.orders AS o")).SharedLock().LockOnly("orders").Get[order](ctx)) // want `^LockOnly\("orders"\) makes this query fail on PostgreSQL and MySQL, since db\.Table gives main\.orders the alias o: write "o"$`
	},
	func(ctx context.Context) error {
		return none(db.Table("main.orders as o").LockOnly("main.orders").Get[order](ctx)) // want `^LockOnly\("main\.orders"\) makes this query fail on PostgreSQL and MySQL, since db\.Table gives main\.orders the alias o: write "o"$`
	},
	func(ctx context.Context) error {
		return none(db.Table(source).LockOnly(orders).Get[order](ctx)) // want `^LockOnly\("orders"\) makes this query fail on PostgreSQL and MySQL, since db\.Table gives orders the alias o: write "o"$`
	},
	func(ctx context.Context) error {
		return none(db.Table("orders as o").LockOnly("o").LockOnly("orders").Get[order](ctx)) // want `^LockOnly\("orders"\) makes this query fail on PostgreSQL and MySQL, since db\.Table gives orders the alias o: write "o"$`
	},
	func(ctx context.Context) error {
		return none(db.Table("orders as o").JoinSubOn(db.Table("customers"), "c", on).Select("o.*").LockOnly("orders").Get[order](ctx)) // want `^LockOnly\("orders"\) makes this query fail on PostgreSQL and MySQL, since db\.Table gives orders the alias o: write "o"$`
	},
	func(ctx context.Context) error {
		return none((*db.Query).Count((*db.Query).LockOnly(db.Table("orders as o"), "orders"), ctx)) // want `^LockOnly\("orders"\) makes this query fail on PostgreSQL and MySQL, since db\.Table gives orders the alias o: write "o"$`
	},

	// Each other method that runs the query.
	func(ctx context.Context) error {
		var all []order
		return db.Table("orders as o").LockOnly("orders").GetInto(ctx, &all) // want `^LockOnly\("orders"\) makes`
	},
	func(ctx context.Context) error {
		return none(db.Table("orders as o").LockOnly("orders").First[order](ctx)) // want `^LockOnly\("orders"\) makes`
	},
	func(ctx context.Context) error {
		var one order
		return db.Table("orders as o").LockOnly("orders").FirstInto(ctx, &one) // want `^LockOnly\("orders"\) makes`
	},
	func(ctx context.Context) error {
		return none(db.Table("orders as o").LockOnly("orders").Find[order](ctx, 1)) // want `^LockOnly\("orders"\) makes`
	},
	func(ctx context.Context) error {
		var one order
		return db.Table("orders as o").LockOnly("orders").FindInto(ctx, &one, 1) // want `^LockOnly\("orders"\) makes`
	},
	func(ctx context.Context) error {
		return none(db.Table("orders as o").LockOnly("orders").Sole[order](ctx)) // want `^LockOnly\("orders"\) makes`
	},
	func(ctx context.Context) error {
		var one order
		return db.Table("orders as o").LockOnly("orders").SoleInto(ctx, &one) // want `^LockOnly\("orders"\) makes`
	},
	func(ctx context.Context) error {
		return none(db.Table("orders as o").LockOnly("orders").Value[int64](ctx, "o.id")) // want `^LockOnly\("orders"\) makes`
	},
	func(ctx context.Context) error {
		return none(db.Table("orders as o").LockOnly("orders").Pluck[int64](ctx, "o.id")) // want `^LockOnly\("orders"\) makes`
	},
	func(ctx context.Context) error {
		return none(db.Table("orders as o").LockOnly("orders").Exists(ctx)) // want `^LockOnly\("orders"\) makes`
	},
	func(ctx context.Context) error {
		return none(db.Table("orders as o").LockOnly("orders").CountDistinct(ctx, "o.id")) // want `^LockOnly\("orders"\) makes`
	},
	func(ctx context.Context) error {
		return none(db.Table("orders as o").LockOnly("orders").Sum[int64](ctx, "o.id")) // want `^LockOnly\("orders"\) makes`
	},
	func(ctx context.Context) error {
		return none(db.Table("orders as o").LockOnly("orders").Avg[*float64](ctx, "o.id")) // want `^LockOnly\("orders"\) makes`
	},
	func(ctx context.Context) error {
		return none(db.Table("orders as o").LockOnly("orders").Min[*int64](ctx, "o.id")) // want `^LockOnly\("orders"\) makes`
	},
	func(ctx context.Context) error {
		return none(db.Table("orders as o").LockOnly("orders").Max[*int64](ctx, "o.id")) // want `^LockOnly\("orders"\) makes`
	},
	func(ctx context.Context) error {
		return none(db.Table("orders as o").LockOnly("orders").OrderBy("o.id").Paginate[order](ctx, pagination.Page{Number: 1, Size: 5})) // want `^LockOnly\("orders"\) makes`
	},
	func(ctx context.Context) error {
		return none(db.Table("orders as o").LockOnly("orders").OrderBy("o.id").SimplePaginate[order](ctx, pagination.Page{Number: 1, Size: 5})) // want `^LockOnly\("orders"\) makes`
	},
	func(ctx context.Context) error {
		return none(db.Table("orders as o").LockOnly("orders").OrderBy("o.id").CursorPaginate[order](ctx, pagination.Page{Number: 1, Size: 5})) // want `^LockOnly\("orders"\) makes`
	},
	func(ctx context.Context) error {
		for _, err := range db.Table("orders as o").LockOnly("orders").OrderBy("o.id").Chunk[order](ctx, 5) { // want `^LockOnly\("orders"\) makes`
			return err
		}
		return nil
	},
	func(ctx context.Context) error {
		for _, err := range db.Table("orders as o").LockOnly("orders").ChunkByID[order](ctx, 5, "id") { // want `^LockOnly\("orders"\) makes`
			return err
		}
		return nil
	},
	func(ctx context.Context) error {
		for _, err := range db.Table("orders as o").LockOnly("orders").ChunkByIDDesc[order](ctx, 5, "id") { // want `^LockOnly\("orders"\) makes`
			return err
		}
		return nil
	},
	func(ctx context.Context) error {
		for _, err := range db.Table("orders as o").LockOnly("orders").LazyByID[order](ctx, 5, "id") { // want `^LockOnly\("orders"\) makes`
			return err
		}
		return nil
	},
	func(ctx context.Context) error {
		for _, err := range db.Table("orders as o").LockOnly("orders").LazyByIDDesc[order](ctx, 5, "id") { // want `^LockOnly\("orders"\) makes`
			return err
		}
		return nil
	},
	func(ctx context.Context) error {
		for _, err := range db.Table("orders as o").LockOnly("orders").Cursor[order](ctx) { // want `^LockOnly\("orders"\) makes`
			return err
		}
		return nil
	},

	// LockOnly names what the query calls the table.
	func(ctx context.Context) error {
		return none(db.Table("orders as o").LockOnly("o").Get[order](ctx))
	},
	func(ctx context.Context) error {
		return none(db.Table("orders").LockOnly("orders").Get[order](ctx))
	},
	func(ctx context.Context) error {
		return none(db.Table("main.orders").LockOnly("orders").Get[order](ctx))
	},
	func(ctx context.Context) error {
		return none(db.Table("orders as orders").LockOnly("orders").Get[order](ctx))
	},
	// Another table has the name.
	func(ctx context.Context) error {
		return none(db.Table("orders as o").Join("orders", "orders.id", "=", "o.id").Select("o.*").LockOnly("orders").Get[order](ctx))
	},
	func(ctx context.Context) error {
		return none(db.Table("orders as o").LockOnly("orders").JoinOn("main.orders", again).Select("o.*").Get[order](ctx))
	},
	func(ctx context.Context) error {
		return none(db.Table("customers as c").CrossJoin("orders").Select("orders.*").LockOnly("orders").Get[order](ctx))
	},
	// A later LockOnly takes the place of the first.
	func(ctx context.Context) error {
		return none(db.Table("orders as o").LockOnly("orders").LockOnly("o").Get[order](ctx))
	},
	func(ctx context.Context) error {
		return none(db.Table("orders as o").LockOnly("orders").LockOnly().Get[order](ctx))
	},
	// The query has no lock.
	func(ctx context.Context) error {
		return none(db.Table("orders as o").LockOnly("orders").LimitPer("o.customer_id").Limit(1).Get[order](ctx))
	},
	func(ctx context.Context) error {
		return none(db.Table("orders as o").LockOnly("orders").Update(ctx, db.Values{"customer_id": 1}))
	},
	func(ctx context.Context) error {
		return none(db.Table("orders as o").Get[order](ctx))
	},
	func(ctx context.Context) error {
		return none(db.Table("orders as o").LockOnly("orders").When(true, rejoined).Select("o.*").Get[order](ctx))
	},
}

// Unsure are queries that aren't all written in one chain, or that hold what isn't
// constant. The oracle doesn't run them.
func Unsure(ctx context.Context, table string, given []string, sub func() (*db.Query, string, string, string, string)) {
	_, _ = db.Table(table).LockOnly("orders").Get[order](ctx)
	_, _ = db.Table("orders as o").LockOnly(table).Get[order](ctx)
	_, _ = db.Table("orders as o").LockOnly(given...).Get[order](ctx)
	_, _ = db.Table("orders as o").CrossJoin(table).LockOnly("orders").Get[order](ctx)
	_, _ = db.Table("orders as o").JoinSub(sub()).LockOnly("orders").Get[order](ctx)
	_, _ = o().LockOnly("orders").Get[order](ctx)
	_, _ = recent{db.Table("orders as o").LockOnly("orders")}.Get[order](ctx)
	_, _ = db.TableSub(db.Table("orders"), "o").LockOnly("orders").Get[order](ctx)
	_, _ = db.Table("orders as o").LockOnly("orders").Scope(same).Get[order](ctx)
	_, _ = db.Table("orders as o").LockOnly("orders").PaginateFunc[int64](ctx, pagination.Page{Number: 1, Size: 5}, ids)
	// The names differ by case alone, which some databases take for one.
	_, _ = db.Table("orders as Orders").LockOnly("orders").Get[order](ctx)
	q := db.Table("orders as o").LockOnly("orders")
	q = q.CrossJoin("orders")
	_, _ = q.Get[order](ctx)
	_, _ = db.Table("customers").WhereIn("id", db.Table("orders as o").LockOnly("orders").Select("o.customer_id")).Exists(ctx)
}
