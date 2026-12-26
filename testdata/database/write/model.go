package write

import (
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

type (
	// A Job is a model of the table that Use makes.
	Job struct {
		ID    int64
		Queue *string
		Tries *int64
		Meta  db.JSON[map[string]int]
		Size  Area `db:",embed"`
		// CreatedAt is what Latest and Oldest order by.
		CreatedAt *time.Time
	}
	// An Area is two columns of a Job.
	Area struct{ Width, Height int64 }
	// A Wrapped has a job with a row that joins it, which no query starts from.
	Wrapped struct {
		Job
		Join Rank `model:"join"`
	}
	Rank struct{ JobID, UserID int64 }
)

func (Job) TableName() string { return "write_jobs" }

func unordered(q *model.Builder[Job]) *model.Builder[Job] { return q.Reorder() }

// Models are the cases of the writes of a model's query, which give theirs to
// a db.Query.
var Models = []func() Built{
	func() Built {
		return ran(model.Query[Job]().OrderBy("id").Delete(ctx)) // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	},
	func() Built {
		return ran(model.Query[Job]().OrderByDesc("id").Limit(10).Delete(ctx)) // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	},
	func() Built {
		return ran(model.Query[Job]().Latest("id").Delete(ctx)) // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	},
	func() Built {
		return ran(model.Query[Job]().Oldest().Delete(ctx)) // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	},
	func() Built {
		return ran(model.Query[Job]().InRandomOrder().Delete(ctx)) // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	},
	func() Built {
		return ran(model.Query[Job]().InOrderOf("queue", "high", "low").Delete(ctx)) // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	},
	func() Built {
		return ran(model.Query[Job]().Limit(size).Delete(ctx)) // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	},
	func() Built {
		return ran(model.Query[Job]().ForPage(1, 10).Delete(ctx)) // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	},
	func() Built {
		return ran(model.Query[Job]().Offset(1).Delete(ctx)) // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	},
	func() Built {
		return ran(model.Query[Job]().Join("write_jobs as p", "p.id", "=", "id").Delete(ctx)) // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	},
	func() Built {
		return ran(model.Query[Job]().CrossJoin("write_jobs as p").Delete(ctx)) // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	},
	func() Built {
		return ran(model.Query[Job]().GroupBy("id", "queue").Delete(ctx)) // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	},
	func() Built {
		return ran(model.Query[Job]().HavingRaw("count(*) > 1").Delete(ctx)) // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	},
	func() Built {
		return ran(model.Query[Job]().On(conn).WhereEq("queue", "low").OrderBy("id").WhereNull("tries").Delete(ctx)) // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	},
	func() Built {
		return ran(model.Query[Job]().Limit(1).OrderBy("id").Reorder().Delete(ctx)) // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	},
	func() Built {
		return ran(model.Query[Job]().OrderBy("id").Update(ctx, db.Values{"tries": 1})) // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	},
	func() Built {
		return ran(model.Query[Job]().OrderBy("id").Update(ctx, db.Values{"tries": size, "queue": maybe{}})) // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	},
	func() Built {
		return ran(model.Query[Job]().OrderBy("meta->rank").Update(ctx, db.Values{"meta->rank": 1})) // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	},
	func() Built {
		return ran(model.Query[Job]().OrderBy("id").UpdateFrom(ctx, "write_jobs as p", paired, db.Values{"tries": db.Raw("p.tries")})) // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	},
	func() Built {
		return ran(model.Query[Job]().OrderBy("id").Increment(ctx, "tries", 1)) // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	},
	func() Built {
		return ran(model.Query[Job]().Limit(10).Decrement(ctx, "tries", 1)) // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	},
	func() Built {
		return ran((*model.Builder[Job]).Delete(model.Query[Job]().OrderBy("id"), ctx)) // want `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn\("id", subquery\)`
	},

	// What a db.Query can write.
	func() Built {
		return ran(model.Query[Job]().Delete(ctx))
	},
	func() Built {
		return ran(model.Query[Job]().WhereEq("id", 1).Update(ctx, db.Values{"tries": 1}))
	},
	func() Built {
		return ran(model.Query[Job]().UpdateFrom(ctx, "write_jobs as p", paired, db.Values{"tries": 1}))
	},
	func() Built {
		return ran(model.Query[Job]().WhereIn("id", model.Query[Job]().OrderBy("id").Limit(10).Select("id")).Delete(ctx))
	},
	func() Built {
		return ran(model.Query[Job]().OrderBy("id").Limit(1).Reorder().WithoutLimit().Delete(ctx))
	},
	func() Built {
		return ran(model.Query[Job]().Offset(0).Delete(ctx))
	},
	func() Built {
		return ran(model.Query[Job]().GroupBy().Delete(ctx))
	},
	func() Built {
		return ran(model.Query[Job]().OrderBy("id").Update(ctx, db.Values{}))
	},
	func() Built {
		return ran(model.Query[Job]().OrderBy("id").Update(ctx, db.Values{"queue": maybe{}}))
	},
	func() Built {
		return ran(model.Query[Job]().OrderBy("id").Scope(unordered).Delete(ctx))
	},
	func() Built {
		return ran(model.Query[Job]().OrderBy("id").Get(ctx))
	},
	func() Built {
		return ran(model.Query[Job]().OrderBy("id").Count(ctx))
	},
}

// Later are writes whose builder panics before it gets to the db.Query, for
// a column or a model that modelcolumn reports, and one that a function starts.
// The oracle doesn't run them.
var Later = []func() Built{
	func() Built {
		return ran(model.Query[Job]().OrderBy("rank").Delete(ctx))
	},
	func() Built {
		return ran(model.Query[Job]().OrderBy("id").Where("rank", "=", 1).Delete(ctx))
	},
	func() Built {
		return ran(model.Query[Job]().GroupBy("id", "rank").Delete(ctx))
	},
	func() Built {
		return ran(model.Query[Job]().GroupBy("id", column).Delete(ctx))
	},
	func() Built {
		return ran(model.Query[Job]().Latest("id", "queue").Delete(ctx))
	},
	func() Built {
		return ran(model.Query[Job]().OrderBy("id").Update(ctx, db.Values{"rank": 1}))
	},
	func() Built {
		return ran(model.Query[Job]().OrderBy("id").Update(ctx, db.Values{"tries": 1, column: 1}))
	},
	func() Built {
		return ran(model.Query[Job]().OrderBy("id").Update(ctx, db.Values{"write_jobs.tries": 1}))
	},
	func() Built {
		return ran(model.Query[Job]().OrderBy("id").Update(ctx, db.Values{"size": Area{}}))
	},
	func() Built {
		return ran(model.Query[Job]().OrderBy("id").Increment(ctx, "rank", 1))
	},
	func() Built {
		return ran(model.Query[Job]().OrderBy("id").Union(model.Query[Job]()).Select("id").Delete(ctx))
	},
	func() Built {
		return ran(model.Query[Job]().OrderBy("id").Has("rank").Delete(ctx))
	},
	func() Built {
		return ran(model.Query[Wrapped]().OrderBy("id").Delete(ctx))
	},
	func() Built {
		return ran(model.Related[Job](&Job{}).OrderBy("id").Delete(ctx))
	},
}
