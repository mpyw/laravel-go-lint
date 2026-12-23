package write

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	. "example.com/app/model/models"
)

var (
	alias   = "j"
	changes = db.Values{"tries": 1}
	oldest  = db.Table("write_jobs").Oldest("id")
	// remove is a method that a variable holds, which may be any function.
	remove = (*db.Query).Delete
)

// A deleter is any type with a Delete of the builder's shape.
type deleter interface {
	Delete(ctx context.Context) (int64, error)
}

func ordered() *db.Query { return oldest }

func both() (*db.Query, context.Context) { return oldest, ctx }

func update() (context.Context, db.Values) { return ctx, changes }

func moved() (*db.Query, int) { return oldest, 1 }

func derived() (*db.Query, string) { return posts, "j" }

// Unsure are writes that the analyzer leaves alone, and that the framework
// refuses. The oracle doesn't run them.
var Unsure = []func() Built{
	// The start of the chain isn't written in the call.
	func() Built { return ran(oldest.Delete(ctx)) },
	func() Built { return ran(oldest.Limit(1).Delete(ctx)) },
	func() Built { return ran(ordered().Delete(ctx)) },
	func() Built { return ran(recent{oldest}.Delete(ctx)) },
	func() Built { return ran(recent{oldest}.Limit(1).Delete(ctx)) },
	func() Built { return ran(remove(oldest, ctx)) },
	func() Built { return ran(deleter(db.Table("write_jobs").OrderBy("id")).Delete(ctx)) },
	func() Built { return ran((*db.Query).Delete(both())) },
	func() Built { return ran((*db.Query).Offset(moved()).Delete(ctx)) },

	// A function of the caller's makes the query.
	func() Built { return ran(db.Table("write_jobs").OrderBy("id").When(yes, same).Delete(ctx)) },
	func() Built { return ran(db.Table("write_jobs").Scope(same).OrderBy("id").Delete(ctx)) },

	// The clause depends on a value.
	func() Built { return ran(db.Table("write_jobs").Offset(size).Delete(ctx)) },
	func() Built { return ran(db.Table("write_jobs").ForPage(3, 10).WithoutLimit().Delete(ctx)) },
	func() Built { return ran(db.Table("write_jobs").GroupBy(columns...).Delete(ctx)) },
	func() Built { return ran(db.Table("write_jobs").InOrderOf("queue", ranks...).Delete(ctx)) },

	// The values aren't written in the call.
	func() Built { return ran(oldest.Update(ctx, changes)) },
	func() Built { return ran(db.Table("write_jobs").OrderBy("id").Update(ctx, changes)) },
	func() Built { return ran(db.Table("write_jobs").OrderBy("id").Update(update())) },

	// The words hold the alias.
	func() Built { return ran(db.TableSub(posts, alias).Delete(ctx)) },
	func() Built { return ran(db.TableSub(posts, alias).OrderBy("id").Delete(ctx)) },
	func() Built { return ran(db.TableSub(derived()).Delete(ctx)) },

	// Other writes to a subquery.
	func() Built { return done{db.TableSub(posts, "j").Insert(ctx, db.Values{"tries": 1})} },
	func() Built { return done{db.TableSub(posts, "j").Truncate(ctx)} },

	// A model's builder gives its writes to a db.Query.
	func() Built { return ran(model.Query[Post]().OrderBy("id").Delete(ctx)) },
}
