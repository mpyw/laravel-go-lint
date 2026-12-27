// Package write holds the cases of the updates and deletes that dbquery
// checks. The oracle runs each case of Clauses, Kept, Values, Subqueries,
// Calls, and Models.
package write

import (
	"context"

	"go.laravel.com/db"

	"example.com/app/database/operator"
)

// A Built is a query whose SQL the oracle asks for. A case here has run its
// write already, and gives the error of that.
type Built = operator.Built

type done struct{ err error }

func (d done) ToSQL(context.Context) (string, []any, error) { return "", nil, d.err }

// ran takes what a write returns.
func ran[T any](_ T, err error) Built { return done{err} }

// Use gives the cases the context to write with, and makes the table that they
// write to, which has no rows.
func Use(c context.Context) {
	ctx, conn = c, db.From(c)
	if _, err := conn.Exec(ctx, "create table write_jobs (id integer primary key, queue text, tries integer, meta text, width integer, height integer, created_at datetime)"); err != nil {
		panic(err)
	}
}

type (
	job struct {
		ID    int64
		Queue *string
		Tries *int64
	}
	// A maybe is a value that an update leaves out when it is absent, as
	// validation.Sometimes is.
	maybe struct {
		value   any
		present bool
	}
	// An almost has a method of maybe's name, which gives no bool.
	almost struct{}
	// recent embeds the builder, whose methods it has.
	recent struct{ *db.Query }
	// A shelf has methods of the builder's names, which write nothing.
	shelf struct{}
)

func (m maybe) OptionalValue() (any, bool) { return m.value, m.present }

func (almost) OptionalValue() any { return nil }

func (almost) String() string { return "" }

func (s shelf) OrderBy(string) shelf { return s }

func (shelf) Delete(context.Context) (int64, error) { return 0, nil }

const (
	name  = "j"
	third = 3
)

var (
	ctx     = context.Background()
	conn    *db.DB
	yes     = true
	size    = 5
	table   = "write_jobs"
	into    []job
	column      = "queue"
	columns     = []string{"id"}
	ranks       = []any{"high", "low"}
	absent  any = maybe{}
	posts       = db.Table("write_jobs").Select("id")
	matches     = db.FullText{Columns: []string{"queue"}, Terms: "x"}
)

func on(q *db.Query) *db.Query { return q.WhereColumn("p.id", "=", "write_jobs.id") }

func same(q *db.Query) *db.Query { return q }

func first(q *db.Query) *db.Query { return q.WhereEq("id", 1) }

func plain(q *db.Query) *db.Query { return q.Reorder() }

// Clauses are the cases of a query with something that an update or delete
// can't have.
var Clauses = []func() Built{
	// Joins.
	func() Built {
		return ran(db.Table("write_jobs").Join("write_jobs as p", "p.id", "=", "write_jobs.id").Delete(ctx)) // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	},
	func() Built {
		return ran(db.Table("write_jobs").LeftJoin("write_jobs as p", "p.id", "=", "write_jobs.id").Delete(ctx)) // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	},
	func() Built {
		return ran(db.Table("write_jobs").RightJoin("write_jobs as p", "p.id", "=", "write_jobs.id").Delete(ctx)) // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	},
	func() Built { return ran(db.Table("write_jobs").CrossJoin("write_jobs as p").Delete(ctx)) },       // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	func() Built { return ran(db.Table("write_jobs").JoinOn("write_jobs as p", on).Delete(ctx)) },      // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	func() Built { return ran(db.Table("write_jobs").LeftJoinOn("write_jobs as p", on).Delete(ctx)) },  // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	func() Built { return ran(db.Table("write_jobs").RightJoinOn("write_jobs as p", on).Delete(ctx)) }, // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	func() Built {
		return ran(db.Table("write_jobs").JoinSub(posts, "p", "p.id", "=", "write_jobs.id").Delete(ctx)) // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	},
	func() Built { return ran(db.Table("write_jobs").JoinSubOn(posts, "p", on).Delete(ctx)) }, // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	func() Built {
		return ran(db.Table("write_jobs").LeftJoinSub(posts, "p", "p.id", "=", "write_jobs.id").Delete(ctx)) // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	},

	// Groups, and conditions on them.
	func() Built { return ran(db.Table("write_jobs").GroupBy("queue").Delete(ctx)) },             // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	func() Built { return ran(db.Table("write_jobs").GroupBy("queue", "id").Delete(ctx)) },       // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	func() Built { return ran(db.Table("write_jobs").GroupBy(column).Delete(ctx)) },              // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	func() Built { return ran(db.Table("write_jobs").Having("count(*)", ">", 1).Delete(ctx)) },   // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	func() Built { return ran(db.Table("write_jobs").OrHaving("count(*)", ">", 1).Delete(ctx)) }, // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	func() Built { return ran(db.Table("write_jobs").HavingRaw("count(*) > 1").Delete(ctx)) },    // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`

	// Orders.
	func() Built { return ran(db.Table("write_jobs").OrderBy("id").Delete(ctx)) },                      // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	func() Built { return ran(db.Table("write_jobs").OrderByDesc("id").Delete(ctx)) },                  // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	func() Built { return ran(db.Table("write_jobs").OrderByDirection("id", db.Desc).Delete(ctx)) },    // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	func() Built { return ran(db.Table("write_jobs").OrderBySub(posts).Delete(ctx)) },                  // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	func() Built { return ran(db.Table("write_jobs").OrderBySubDesc(posts).Delete(ctx)) },              // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	func() Built { return ran(db.Table("write_jobs").OrderByRaw("id").Delete(ctx)) },                   // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	func() Built { return ran(db.Table("write_jobs").OrderByRaw("id + ?", ranks[:1]...).Delete(ctx)) }, // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	func() Built { return ran(db.Table("write_jobs").OrderByRelevance(matches).Delete(ctx)) },          // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	func() Built {
		return ran(db.Table("write_jobs").OrderByVectorDistance("embedding", db.Vector{1}).Delete(ctx)) // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	},
	func() Built {
		return ran(db.Table("write_jobs").WhereVectorSimilarTo("embedding", db.Vector{1}, 0.5).Delete(ctx)) // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	},
	func() Built { return ran(db.Table("write_jobs").Latest().Delete(ctx)) },                          // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	func() Built { return ran(db.Table("write_jobs").Latest("id").Delete(ctx)) },                      // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	func() Built { return ran(db.Table("write_jobs").Latest(columns...).Delete(ctx)) },                // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	func() Built { return ran(db.Table("write_jobs").Oldest().Delete(ctx)) },                          // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	func() Built { return ran(db.Table("write_jobs").InRandomOrder().Delete(ctx)) },                   // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	func() Built { return ran(db.Table("write_jobs").InOrderOf("queue", "high", "low").Delete(ctx)) }, // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	func() Built { return ran(db.Table("write_jobs").InOrderOf("queue", nil).Delete(ctx)) },           // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`

	// Limits, whatever the number is, and offsets.
	func() Built { return ran(db.Table("write_jobs").Limit(10).Delete(ctx)) },           // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	func() Built { return ran(db.Table("write_jobs").Limit(0).Delete(ctx)) },            // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	func() Built { return ran(db.Table("write_jobs").Limit(-1).Delete(ctx)) },           // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	func() Built { return ran(db.Table("write_jobs").Limit(size).Delete(ctx)) },         // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	func() Built { return ran(db.Table("write_jobs").ForPage(1, 10).Delete(ctx)) },      // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	func() Built { return ran(db.Table("write_jobs").ForPage(size, size).Delete(ctx)) }, // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	func() Built { return ran(db.Table("write_jobs").Offset(1).Delete(ctx)) },           // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	func() Built { return ran(db.Table("write_jobs").Offset(third).Delete(ctx)) },       // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	func() Built { return ran(db.Table("write_jobs").Offset(third - 1).Delete(ctx)) },   // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`

	// A clause that a later call takes away, and one that stays.
	func() Built { return ran(db.Table("write_jobs").Reorder().OrderBy("id").Delete(ctx)) },               // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	func() Built { return ran(db.Table("write_jobs").OrderBy("id").Limit(1).Reorder().Delete(ctx)) },      // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	func() Built { return ran(db.Table("write_jobs").OrderBy("id").Limit(1).WithoutLimit().Delete(ctx)) }, // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	func() Built { return ran(db.Table("write_jobs").OrderBy("id").Offset(1).Offset(0).Delete(ctx)) },     // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	func() Built { return ran(db.Table("write_jobs").Limit(1).Offset(0).Delete(ctx)) },                    // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	func() Built { return ran(db.Table("write_jobs").Offset(1).WithoutLimit().Delete(ctx)) },              // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	func() Built { return ran(db.Table("write_jobs").GroupBy("id").Reorder().Delete(ctx)) },               // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	func() Built { return ran(db.Table("write_jobs").OrderBy("id").InOrderOf("queue").Delete(ctx)) },      // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	func() Built { return ran(db.Table("write_jobs").Limit(10).ForPage(1, 10).Delete(ctx)) },              // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	func() Built { return ran(db.Table("write_jobs").WithoutLimit().Limit(1).Delete(ctx)) },               // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	func() Built { return ran(db.Table("write_jobs").Offset(0).Offset(1).Delete(ctx)) },                   // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`

	// A method that adds none of them leaves them.
	func() Built { return ran(db.Table("write_jobs").OrderBy("id").On(conn).Delete(ctx)) },                // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	func() Built { return ran(db.Table("write_jobs").OrderBy("id").WhereEq("id", 1).Delete(ctx)) },        // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	func() Built { return ran(db.Table("write_jobs").OrderBy("id").WhereGroup(first).Delete(ctx)) },       // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	func() Built { return ran(db.Table("write_jobs").OrderBy("id").Select("id").Distinct().Delete(ctx)) }, // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	func() Built {
		return ran(db.Table("write_jobs").OrderBy("id").LockForUpdate().LockForNoKeyUpdate().LockOnly("write_jobs").SkipLocked().Delete(ctx)) // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	},
	func() Built { return ran(db.Table("write_jobs").OrderBy("id").Union(posts).Delete(ctx)) },      // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	func() Built { return ran(db.Table("write_jobs").OrderBy("id").LimitPer("queue").Delete(ctx)) }, // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
}

// Kept are the cases of a query that the framework writes with, and of one
// whose clauses aren't known.
var Kept = []func() Built{
	func() Built { return ran(db.Table("write_jobs").Delete(ctx)) },
	func() Built { return ran(db.Table("write_jobs").WhereEq("id", 1).Delete(ctx)) },
	func() Built {
		return ran(db.Table("write_jobs").On(conn).WhereIn("id", []int64{1}).OrWhereEq("queue", nil).Delete(ctx))
	},
	func() Built {
		return ran(db.Table("write_jobs").WhereIn("id", db.Table("write_jobs").Select("id").OrderBy("id").Limit(10)).Delete(ctx))
	},
	func() Built {
		return ran(db.Table("write_jobs").WhereExists(db.Table("write_jobs as p").Join("write_jobs as r", "r.id", "=", "p.id")).Delete(ctx))
	},
	func() Built {
		return ran(db.Table("write_jobs").WhereGroup(func(q *db.Query) *db.Query { return q.WhereEq("id", 1).OrderBy("id") }).Delete(ctx))
	},
	func() Built { return ran(db.Table("write_jobs").WhereEqIf(yes, "id", 1).Delete(ctx)) },
	func() Built { return ran(db.Table("write_jobs").Select("id").Distinct().Delete(ctx)) },
	func() Built { return ran(db.Table("write_jobs").LockForUpdate().Delete(ctx)) },
	func() Built {
		return ran(db.Table("write_jobs").LockForNoKeyUpdate().LockOnly("write_jobs").Delete(ctx))
	},
	func() Built { return ran(db.Table("write_jobs").Union(posts).Delete(ctx)) },
	func() Built { return ran(db.Table("write_jobs").LimitPer("queue").Delete(ctx)) },

	// Calls that take a clause away.
	func() Built { return ran(db.Table("write_jobs").OrderBy("id").Reorder().Delete(ctx)) },
	func() Built { return ran(db.Table("write_jobs").Latest().InRandomOrder().Reorder().Delete(ctx)) },
	func() Built { return ran(db.Table("write_jobs").Limit(1).WithoutLimit().Delete(ctx)) },
	func() Built { return ran(db.Table("write_jobs").Offset(1).Offset(0).Delete(ctx)) },
	func() Built { return ran(db.Table("write_jobs").Offset(1).Offset(-1).Delete(ctx)) },
	func() Built { return ran(db.Table("write_jobs").ForPage(1, 10).WithoutLimit().Delete(ctx)) },
	func() Built {
		return ran(db.Table("write_jobs").ForPage(3, 10).WithoutLimit().Offset(0).Delete(ctx))
	},
	func() Built { return ran(db.Table("write_jobs").Offset(size).Offset(0).Delete(ctx)) },
	func() Built {
		return ran(db.Table("write_jobs").Offset(5).ForPage(1, 10).WithoutLimit().Delete(ctx))
	},

	// Calls that add nothing.
	func() Built { return ran(db.Table("write_jobs").Reorder().Delete(ctx)) },
	func() Built { return ran(db.Table("write_jobs").WithoutLimit().Delete(ctx)) },
	func() Built { return ran(db.Table("write_jobs").Offset(0).Delete(ctx)) },
	func() Built { return ran(db.Table("write_jobs").Offset(-1).Delete(ctx)) },
	func() Built { return ran(db.Table("write_jobs").GroupBy().Delete(ctx)) },
	func() Built { return ran(db.Table("write_jobs").GroupBy(columns[:0]...).Delete(ctx)) },
	func() Built { return ran(db.Table("write_jobs").InOrderOf("queue").Delete(ctx)) },
	func() Built { return ran(db.Table("write_jobs").InOrderOf("queue", ranks[:0]...).Delete(ctx)) },

	// A function of the caller's makes the query, and may take a clause away.
	func() Built { return ran(db.Table("write_jobs").OrderBy("id").When(yes, plain).Delete(ctx)) },
	func() Built { return ran(db.Table("write_jobs").OrderBy("id").Scope(plain).Delete(ctx)) },
}

func paired(q *db.Query) *db.Query { return q.WhereColumn("p.id", "=", "write_jobs.id") }

// Values are the cases of the methods that write, and of their values.
var Values = []func() Built{
	// Each method that writes.
	func() Built { return ran(db.Table("write_jobs").OrderBy("id").Update(ctx, db.Values{"tries": 1})) }, // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	func() Built { return ran(db.Table("write_jobs").OrderBy("id").Increment(ctx, "tries", 1)) },         // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	func() Built { return ran(db.Table("write_jobs").OrderBy("id").Decrement(ctx, "tries", 1.5)) },       // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	func() Built { return ran(db.Table("write_jobs").OrderBy("id").Increment[int64](ctx, "tries", 1)) },  // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	func() Built { return ran(db.Table("write_jobs").OrderBy("id").Delete(ctx)) },                        // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	func() Built {
		return ran(db.Table("write_jobs").OrderBy("id").UpdateReturning[job](ctx, db.Values{"tries": 1})) // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	},
	func() Built {
		return ran(db.Table("write_jobs").OrderBy("id").UpdateReturning[[]job](ctx, db.Values{"tries": 1})) // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	},
	func() Built { return ran(db.Table("write_jobs").OrderBy("id").DeleteReturning[job](ctx)) },   // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	func() Built { return ran(db.Table("write_jobs").OrderBy("id").DeleteReturning[[]job](ctx)) }, // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	func() Built {
		return done{db.Table("write_jobs").OrderBy("id").UpdateReturningInto(ctx, &into, db.Values{"tries": 1})} // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	},
	func() Built { return done{db.Table("write_jobs").OrderBy("id").DeleteReturningInto(ctx, &into)} }, // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`

	func() Built {
		return ran(db.Table("write_jobs").OrderBy("id").UpdateFrom(ctx, posts.On(conn), paired, db.Values{"tries": 1})) // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	},
	func() Built {
		return ran(db.Table("write_jobs").Join("write_jobs as r", "r.id", "=", "write_jobs.id").UpdateFrom(ctx, "write_jobs as p", paired, db.Values{"tries": db.Raw("p.tries")})) // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	},
	func() Built {
		return ran(db.Table("write_jobs").UpdateFrom(ctx, "write_jobs as p", paired, db.Values{"tries": 1}))
	},
	func() Built {
		return ran(db.Table("write_jobs").OrderBy("id").UpdateFrom(ctx, "write_jobs as p", paired, db.Values{}))
	},

	// Values that the update keeps.
	func() Built { return ran(db.Table("write_jobs").OrderBy("id").Update(ctx, db.Values{column: 1})) },    // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	func() Built { return ran(db.Table("write_jobs").OrderBy("id").Update(ctx, db.Values{"queue": nil})) }, // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	func() Built {
		return ran(db.Table("write_jobs").OrderBy("id").Update(ctx, db.Values{"queue": &column})) // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	},
	func() Built {
		return ran(db.Table("write_jobs").OrderBy("id").Update(ctx, db.Values{"tries": db.Raw("tries + 1")})) // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	},
	func() Built { return ran(db.Table("write_jobs").OrderBy("id").Update(ctx, (db.Values{"tries": 1}))) }, // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	func() Built {
		return ran(db.Table("write_jobs").OrderBy("id").Update(ctx, map[string]any{"tries": 1})) // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	},
	func() Built {
		return ran(db.Table("write_jobs").OrderBy("id").Update(ctx, db.Values{"tries": size, "queue": maybe{}})) // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	},
	func() Built {
		return ran(db.Table("write_jobs").OrderBy("id").Update(ctx, db.Values{"queue": absent, "tries": 1})) // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	},
	func() Built {
		return ran(db.Table("write_jobs").OrderBy("id").Update(ctx, db.Values{"queue": almost{}})) // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	},

	// An update without values does nothing, and one that returns rows fails
	// in other words.
	func() Built { return ran(db.Table("write_jobs").OrderBy("id").Update(ctx, nil)) },
	func() Built { return ran(db.Table("write_jobs").OrderBy("id").Update(ctx, db.Values{})) },
	func() Built {
		return ran(db.Table("write_jobs").OrderBy("id").Update(ctx, db.Values{"queue": maybe{}}))
	},
	func() Built {
		return ran(db.Table("write_jobs").OrderBy("id").Update(ctx, db.Values{"queue": &maybe{}}))
	},
	func() Built {
		return ran(db.Table("write_jobs").OrderBy("id").Update(ctx, db.Values{"queue": (*maybe)(nil)}))
	},
	func() Built {
		return ran(db.Table("write_jobs").OrderBy("id").Update(ctx, db.Values{"queue": absent}))
	},
	func() Built {
		return ran(db.Table("write_jobs").OrderBy("id").UpdateReturning[job](ctx, db.Values{}))
	},
	func() Built {
		return done{db.Table("write_jobs").OrderBy("id").UpdateReturningInto(ctx, &into, nil)}
	},

	// Writes and reads that take a clause.
	func() Built { return done{db.Table("write_jobs").OrderBy("id").Insert(ctx, db.Values{"tries": 1})} },
	func() Built { return done{db.Table("write_jobs").OrderBy("id").Truncate(ctx)} },
	func() Built { return ran(db.Table("write_jobs").OrderBy("id").Get[job](ctx)) },
	func() Built { return ran(db.Table("write_jobs").OrderBy("id").Count(ctx)) },
}

// Subqueries are the cases of a query that reads a subquery.
var Subqueries = []func() Built{
	func() Built { return ran(db.TableSub(posts, "j").Delete(ctx)) },                        // want `the query reads the subquery j, so it can't insert, update, or delete rows(?<hint> \(write to a table with db\.Table, and filter it by a subquery\))$`
	func() Built { return ran(db.TableSub(posts, "j").WhereEq("id", 1).Delete(ctx)) },       // want `the query reads the subquery j, so it can't insert, update, or delete rows(?<hint> \(write to a table with db\.Table, and filter it by a subquery\))$`
	func() Built { return ran(db.TableSub(posts, "j").Update(ctx, db.Values{"tries": 1})) }, // want `the query reads the subquery j, so it can't insert, update, or delete rows(?<hint> \(write to a table with db\.Table, and filter it by a subquery\))$`
	func() Built {
		return ran(db.TableSub(posts, "j").UpdateFrom(ctx, "write_jobs as p", paired, db.Values{"tries": 1})) // want `the query reads the subquery j, so it can't insert, update, or delete rows(?<hint> \(write to a table with db\.Table, and filter it by a subquery\))$`
	},
	func() Built { return ran(db.TableSub(posts, "j").Increment(ctx, "tries", 1)) }, // want `the query reads the subquery j, so it can't insert, update, or delete rows(?<hint> \(write to a table with db\.Table, and filter it by a subquery\))$`
	func() Built { return ran(db.TableSub(posts, "j").DeleteReturning[job](ctx)) },  // want `the query reads the subquery j, so it can't insert, update, or delete rows(?<hint> \(write to a table with db\.Table, and filter it by a subquery\))$`
	func() Built { return ran(db.TableSub(posts, name+"s").Delete(ctx)) },           // want `the query reads the subquery js, so it can't insert, update, or delete rows(?<hint> \(write to a table with db\.Table, and filter it by a subquery\))$`
	func() Built { return ran(db.TableSub(posts, "").Delete(ctx)) },                 // want `the query reads the subquery , so it can't insert, update, or delete rows(?<hint> \(write to a table with db\.Table, and filter it by a subquery\))$`
	// The framework looks for a subquery first.
	func() Built { return ran(db.TableSub(posts, "j").OrderBy("id").Delete(ctx)) }, // want `the query reads the subquery j, so it can't insert, update, or delete rows(?<hint> \(write to a table with db\.Table, and filter it by a subquery\))$`

	func() Built {
		return ran(db.Table("write_jobs").WhereIn("id", db.TableSub(posts, "j").Select("j.id")).Delete(ctx))
	},
	func() Built { return ran(db.TableSub(posts, "j").Update(ctx, db.Values{})) },
	func() Built { return ran(db.TableSub(posts, "j").Count(ctx)) },
}

// Calls are the cases of how a write and its chain are written.
var Calls = []func() Built{
	// Calls written in other ways.
	func() Built { return ran((db.Table("write_jobs").OrderBy)("id").Delete(ctx)) },            // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	func() Built { return ran((db.Table("write_jobs").OrderBy("id")).Delete(ctx)) },            // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	func() Built { return ran((db.Table("write_jobs").OrderBy("id").Delete)(ctx)) },            // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	func() Built { return ran((*db.Query).Delete(db.Table("write_jobs").OrderBy("id"), ctx)) }, // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	func() Built { return ran((*db.Query).OrderBy(db.Table("write_jobs"), "id").Delete(ctx)) }, // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	func() Built {
		return ran((*db.Query).Update(db.Table("write_jobs").OrderBy("id"), ctx, db.Values{"tries": 1})) // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	},
	func() Built { return ran(db.Table(table).OrderBy("id").Delete(ctx)) },               // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	func() Built { return ran(db.Table("write_jobs as j").OrderBy("j.id").Delete(ctx)) }, // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	func() Built {
		return ran((db.Table("write_jobs").OrderBy("id").UpdateReturning[job])(ctx, db.Values{"tries": 1})) // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	},

	// The report is at the method that writes.
	func() Built {
		return ran(db.Table("write_jobs").
			OrderBy("id").
			Limit(10).
			Delete(ctx)) // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	},
	// A call of the chain fails first, in words of its own.
	func() Built {
		return ran(db.Table("write_jobs").
			WhereIn("id", 1). // want `WhereIn needs a slice or a subquery, but it was given int`
			OrderBy("id").
			Delete(ctx)) // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	},
	func() Built {
		return ran(db.Table("write_jobs").
			Join("write_jobs as p", "p.id", "==", "write_jobs.id"). // want `"==" isn't an operator: use one of =, <>, !=, <, <=, >, >=, like, not like`
			Delete(ctx))                                            // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	},

	func() Built { return ran(shelf{}.OrderBy("id").Delete(ctx)) },
	func() Built { return ran(recent{posts}.Delete(ctx)) },
}
