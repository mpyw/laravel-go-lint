// Package operator holds the cases of the operators that dbquery checks.
// The oracle runs each case of Queries, Builders, and Panics.
package operator

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	. "example.com/app/model/models"
)

// A Built is a query whose SQL the oracle asks for, which gives the error
// that the builder kept without running a statement.
type Built interface {
	ToSQL(ctx context.Context) (string, []any, error)
}

type comparison string

const (
	in                 = "in"
	typed   comparison = "=="
	negated            = "not "
)

// equals and column are strings that the analyzer can't read, which the
// framework takes.
var (
	equals = "="
	column = "id"
	ids    = []int64{1, 2}
)

func users() *db.Query { return db.Table("users") }

func posts() *db.Query { return db.Table("posts").Select("user_id") }

func authors() *model.Builder[User] { return model.Query[User]() }

func condition() (string, string, any) { return column, equals, 1 }

// Q and B keep a case with a function on one line, where its want is found.
type (
	Q = *db.Query
	B = *model.Builder[Post]
)

// recent and drafts embed a builder, whose methods they have.
type (
	recent struct{ *db.Query }
	drafts struct{ *model.Builder[Post] }
)

// A filter has a method of the builder's name, with an operator of its own.
type filter struct{ q *db.Query }

func (f filter) Where(column, operator string, value any) *db.Query {
	return f.q.WhereIn(column, value)
}

// Tenant's table is known only at run time.
type Tenant struct {
	ID   int64
	Name string
}

var tenants = "tenants"

func (Tenant) TableName() string { return tenants }

// Shop's owner is a model that the framework can't read, since it has no ID.
type (
	Nokey struct{ Name string }
	Shop  struct {
		ID      int64
		OwnerID int64
		Owner   *Nokey `model:"belongs_to"`
	}
)

// Bill has a column that its embed's name is too.
type Bill struct {
	ID    int64
	Sum   int64 `db:"total"`
	Total Money `db:",embed"`
}

// Queries are the cases of db.Query.
var Queries = []func() Built{
	func() Built { return users().Where("id", "in", ids) },                                   // want `"in" isn't an operator: use one of =, <>, !=, <, <=, >, >=, like, not like(?<hint> \(use WhereIn, which takes no operator\))$`
	func() Built { return users().OrWhere("id", "in", ids) },                                 // want `"in" isn't an operator: use one of =, <>, !=, <, <=, >, >=, like, not like$`
	func() Built { return users().WhereColumn("name", "in", "email") },                       // want `"in" isn't an operator: use one of =, <>, !=, <, <=, >, >=, like, not like`
	func() Built { return users().WhereSub(posts(), "in", 1) },                               // want `"in" isn't an operator: use one of =, <>, !=, <, <=, >, >=, like, not like`
	func() Built { return users().WhereDate("created_at", "in", "2026-10-31") },              // want `"in" isn't an operator: use one of =, <>, !=, <, <=, >, >=, like, not like`
	func() Built { return users().WhereTime("created_at", "in", "17:00:00") },                // want `"in" isn't an operator: use one of =, <>, !=, <, <=, >, >=, like, not like`
	func() Built { return users().WhereYear("created_at", "in", 2026) },                      // want `"in" isn't an operator: use one of =, <>, !=, <, <=, >, >=, like, not like`
	func() Built { return users().WhereMonth("created_at", "in", 10) },                       // want `"in" isn't an operator: use one of =, <>, !=, <, <=, >, >=, like, not like`
	func() Built { return users().WhereDay("created_at", "in", 31) },                         // want `"in" isn't an operator: use one of =, <>, !=, <, <=, >, >=, like, not like`
	func() Built { return users().WhereJSONLength("options->tags", "in", 1) },                // want `"in" isn't an operator: use one of =, <>, !=, <, <=, >, >=, like, not like`
	func() Built { return users().Having("count(*)", "in", 1) },                              // want `"in" isn't an operator: use one of =, <>, !=, <, <=, >, >=, like, not like$`
	func() Built { return users().OrHaving("count(*)", "in", 1) },                            // want `"in" isn't an operator: use one of =, <>, !=, <, <=, >, >=, like, not like`
	func() Built { return users().Join("posts", "posts.user_id", "in", "users.id") },         // want `"in" isn't an operator: use one of =, <>, !=, <, <=, >, >=, like, not like`
	func() Built { return users().LeftJoin("posts", "posts.user_id", "in", "users.id") },     // want `"in" isn't an operator: use one of =, <>, !=, <, <=, >, >=, like, not like`
	func() Built { return users().RightJoin("posts", "posts.user_id", "in", "users.id") },    // want `"in" isn't an operator: use one of =, <>, !=, <, <=, >, >=, like, not like`
	func() Built { return users().JoinSub(posts(), "p", "p.user_id", "in", "users.id") },     // want `"in" isn't an operator: use one of =, <>, !=, <, <=, >, >=, like, not like`
	func() Built { return users().LeftJoinSub(posts(), "p", "p.user_id", "in", "users.id") }, // want `"in" isn't an operator: use one of =, <>, !=, <, <=, >, >=, like, not like`

	// The builder ignores case and the spaces around an operator, and nothing else.
	func() Built { return users().Where("id", "==", 1) },        // want `"==" isn't an operator: use one of =, <>, !=, <, <=, >, >=, like, not like`
	func() Built { return users().Where("id", "", 1) },          // want `"" isn't an operator: use one of =, <>, !=, <, <=, >, >=, like, not like`
	func() Built { return users().Where("id", "ILIKE", 1) },     // want `"ILIKE" isn't an operator: use one of =, <>, !=, <, <=, >, >=, like, not like$`
	func() Built { return users().Where("id", "not  like", 1) }, // want `"not  like" isn't an operator: use one of =, <>, !=, <, <=, >, >=, like, not like`
	func() Built { return users().Where("id", "is", 1) },        // want `"is" isn't an operator: use one of =, <>, !=, <, <=, >, >=, like, not like$`
	func() Built { return users().Where("id", "is not", 1) },    // want `"is not" isn't an operator: use one of =, <>, !=, <, <=, >, >=, like, not like`
	func() Built { return users().Where("id", "not in", 1) },    // want `"not in" isn't an operator: use one of =, <>, !=, <, <=, >, >=, like, not like`
	func() Built { return users().Where("id", "<=>", 1) },       // want `"<=>" isn't an operator: use one of =, <>, !=, <, <=, >, >=, like, not like`
	func() Built { return users().Where("id", "!", 1) },         // want `"!" isn't an operator: use one of =, <>, !=, <, <=, >, >=, like, not like`

	// A method of the builder does what these mean. It takes a list or a subquery that
	// isn't bytes, or a string.
	func() Built { return users().Where("id", " IN ", posts()) },             // want `" IN " isn't an operator: use one of =, <>, !=, <, <=, >, >=, like, not like(?<hint> \(use WhereIn, which takes no operator\))$`
	func() Built { return users().Where("id", "in", [2]int{1, 2}) },          // want `"in" isn't an operator: use one of =, <>, !=, <, <=, >, >=, like, not like(?<hint> \(use WhereIn, which takes no operator\))$`
	func() Built { return users().Where("id", "in", authors()) },             // want `"in" isn't an operator: use one of =, <>, !=, <, <=, >, >=, like, not like$`
	func() Built { return users().Where("id", "in", "1,2") },                 // want `"in" isn't an operator: use one of =, <>, !=, <, <=, >, >=, like, not like$`
	func() Built { return users().Where("id", "in", []byte("ab")) },          // want `"in" isn't an operator: use one of =, <>, !=, <, <=, >, >=, like, not like$`
	func() Built { return users().Where("id", "in", [2]byte{1, 2}) },         // want `"in" isn't an operator: use one of =, <>, !=, <, <=, >, >=, like, not like$`
	func() Built { return users().Where("name", "ilike", "a%") },             // want `"ilike" isn't an operator: use one of =, <>, !=, <, <=, >, >=, like, not like(?<hint> \(use WhereLike, with false to ignore case\))$`
	func() Built { return users().Where("name", "Not ILike", "a%") },         // want `"Not ILike" isn't an operator: use one of =, <>, !=, <, <=, >, >=, like, not like(?<hint> \(use WhereNotLike, with false to ignore case\))$`
	func() Built { return users().OrWhere("name", "ILIKE", "a%") },           // want `"ILIKE" isn't an operator: use one of =, <>, !=, <, <=, >, >=, like, not like(?<hint> \(use OrWhereLike, with false to ignore case\))$`
	func() Built { return users().OrWhere("name", "NOT ILIKE", "a%") },       // want `"NOT ILIKE" isn't an operator: use one of =, <>, !=, <, <=, >, >=, like, not like(?<hint> \(use OrWhereNotLike, with false to ignore case\))$`
	func() Built { return users().Where("name", "ilike", comparison("a%")) }, // want `"ilike" isn't an operator: use one of =, <>, !=, <, <=, >, >=, like, not like$`
	func() Built { return users().WhereColumn("name", "ilike", "email") },    // want `"ilike" isn't an operator: use one of =, <>, !=, <, <=, >, >=, like, not like$`
	func() Built { return users().WhereIn("id", posts()) },
	func() Built { return users().WhereNotIn("id", ids) },
	func() Built { return users().WhereLike("name", "a%", false) },
	func() Built { return users().WhereNotLike("name", "a%", false) },
	func() Built { return users().OrWhereLike("name", "a%", false) },
	func() Built { return users().OrWhereNotLike("name", "a%", false) },

	// Constants written in other ways.
	func() Built { return users().Where("id", in, ids) },          // want `"in" isn't an operator: use one of =, <>, !=, <, <=, >, >=, like, not like(?<hint> \(use WhereIn, which takes no operator\))$`
	func() Built { return users().Where("id", (in), ids) },        // want `"in" isn't an operator: use one of =, <>, !=, <, <=, >, >=, like, not like(?<hint> \(use WhereIn, which takes no operator\))$`
	func() Built { return users().Where("id", string(typed), 1) }, // want `"==" isn't an operator: use one of =, <>, !=, <, <=, >, >=, like, not like`
	func() Built { return users().Where("id", negated+in, ids) },  // want `"not in" isn't an operator: use one of =, <>, !=, <, <=, >, >=, like, not like(?<hint> \(use WhereNotIn, which takes no operator\))$`

	// A column that isn't a constant, since the operator comes first.
	func() Built { return users().Where(column, "in", ids) }, // want `"in" isn't an operator: use one of =, <>, !=, <, <=, >, >=, like, not like(?<hint> \(use WhereIn, which takes no operator\))$`

	// Calls written in other ways.
	func() Built { return (users().Where)("id", "in", ids) },                                              // want `"in" isn't an operator: use one of =, <>, !=, <, <=, >, >=, like, not like(?<hint> \(use WhereIn, which takes no operator\))$`
	func() Built { return (*db.Query).Where(users(), "id", "in", ids) },                                   // want `"in" isn't an operator: use one of =, <>, !=, <, <=, >, >=, like, not like(?<hint> \(use WhereIn, which takes no operator\))$`
	func() Built { return recent{users()}.Where("id", "in", ids) },                                        // want `"in" isn't an operator: use one of =, <>, !=, <, <=, >, >=, like, not like(?<hint> \(use WhereIn, which takes no operator\))$`
	func() Built { return db.TableSub(posts(), "p").Where("user_id", "in", ids) },                         // want `"in" isn't an operator: use one of =, <>, !=, <, <=, >, >=, like, not like(?<hint> \(use WhereIn, which takes no operator\))$`
	func() Built { return users().WhereGroup(func(q Q) Q { return q.Where("id", "in", ids) }) },           // want `"in" isn't an operator: use one of =, <>, !=, <, <=, >, >=, like, not like(?<hint> \(use WhereIn, which takes no operator\))$`
	func() Built { return users().JoinOn("p", func(q Q) Q { return q.WhereColumn("p.id", "in", "id") }) }, // want `"in" isn't an operator: use one of =, <>, !=, <, <=, >, >=, like, not like`
	func() Built { return users().WhereExists(posts().Where("id", "in", ids)) },                           // want `"in" isn't an operator: use one of =, <>, !=, <, <=, >, >=, like, not like(?<hint> \(use WhereIn, which takes no operator\))$`
	func() Built { return model.Query[User]().Select("id").Where("nme", "in", ids) },                      // want `"in" isn't an operator: use one of =, <>, !=, <, <=, >, >=, like, not like(?<hint> \(use WhereIn, which takes no operator\))$`

	// Each call of a chain is reported, and the query returns the first error.
	func() Built {
		return users().
			Where("id", "in", ids). // want `"in" isn't an operator: use one of =, <>, !=, <, <=, >, >=, like, not like(?<hint> \(use WhereIn, which takes no operator\))$`
			OrderBy("id").
			OrWhere("id", "==", 1) // want `"==" isn't an operator: use one of =, <>, !=, <, <=, >, >=, like, not like`
	},

	func() Built { return users().Where("id", "=", 1) },
	func() Built { return users().Where("id", "<>", 1) },
	func() Built { return users().Where("id", "!=", 1) },
	func() Built { return users().Where("id", "<", 1) },
	func() Built { return users().Where("id", "<=", 1) },
	func() Built { return users().Where("id", ">", 1) },
	func() Built { return users().Where("id", ">=", 1) },
	func() Built { return users().Where("id", "like", 1) },
	func() Built { return users().Where("id", "not like", 1) },
	func() Built { return users().Where("id", "LIKE", 1) },
	func() Built { return users().Where("id", "Not Like", 1) },
	func() Built { return users().Where("id", " = ", 1) },
	func() Built { return users().Where("id", "\tlike\n", 1) },
	func() Built { return users().OrWhere("id", "=", ids) },
	func() Built { return users().WhereColumn("name", "=", "email") },
	func() Built { return users().WhereSub(posts(), "=", 1) },
	func() Built { return users().WhereDate("created_at", "=", "2026-10-31") },
	func() Built { return users().WhereTime("created_at", "=", "17:00:00") },
	func() Built { return users().WhereYear("created_at", "=", 2026) },
	func() Built { return users().WhereMonth("created_at", "=", 10) },
	func() Built { return users().WhereDay("created_at", "=", 31) },
	func() Built { return users().WhereJSONLength("options->tags", "=", 1) },
	func() Built { return users().Having("count(*)", "=", 1) },
	func() Built { return users().OrHaving("count(*)", "=", 1) },
	func() Built { return users().Join("posts", "posts.user_id", "=", "users.id") },
	func() Built { return users().LeftJoin("posts", "posts.user_id", "=", "users.id") },
	func() Built { return users().RightJoin("posts", "posts.user_id", "=", "users.id") },
	func() Built { return users().JoinSub(posts(), "p", "p.user_id", "=", "users.id") },
	func() Built { return users().LeftJoinSub(posts(), "p", "p.user_id", "=", "users.id") },
	func() Built { return users().Where("id", equals, 1) },
	func() Built { return users().Where(condition()) },
	func() Built { return (*db.Query).Where(users(), "id", "=", 1) },
	func() Built { return filter{users()}.Where("id", "in", ids) },
	func() Built { return users().WhereIn("id", ids) },
}

// Builders are the cases of model.Builder.
var Builders = []func() Built{
	func() Built { return model.Query[Post]().Where("votes", "in", ids) },                                // want `"in" isn't an operator: use one of =, <>, !=, <, <=, >, >=, like, not like(?<hint> \(use WhereIn, which takes no operator\))$`
	func() Built { return model.Query[Post]().OrWhere("votes", "in", ids) },                              // want `"in" isn't an operator: use one of =, <>, !=, <, <=, >, >=, like, not like`
	func() Built { return model.Query[Post]().WhereColumn("votes", "in", "user_id") },                    // want `"in" isn't an operator: use one of =, <>, !=, <, <=, >, >=, like, not like`
	func() Built { return model.Query[Post]().WhereSub(posts(), "in", 1) },                               // want `"in" isn't an operator: use one of =, <>, !=, <, <=, >, >=, like, not like`
	func() Built { return model.Query[Post]().WhereDate("title", "in", "2026-10-31") },                   // want `"in" isn't an operator: use one of =, <>, !=, <, <=, >, >=, like, not like`
	func() Built { return model.Query[Post]().WhereTime("title", "in", "17:00:00") },                     // want `"in" isn't an operator: use one of =, <>, !=, <, <=, >, >=, like, not like`
	func() Built { return model.Query[Post]().WhereYear("title", "in", 2026) },                           // want `"in" isn't an operator: use one of =, <>, !=, <, <=, >, >=, like, not like`
	func() Built { return model.Query[Post]().WhereMonth("title", "in", 10) },                            // want `"in" isn't an operator: use one of =, <>, !=, <, <=, >, >=, like, not like`
	func() Built { return model.Query[Post]().WhereDay("title", "in", 31) },                              // want `"in" isn't an operator: use one of =, <>, !=, <, <=, >, >=, like, not like`
	func() Built { return model.Query[Post]().WhereJSONLength("options->tags", "in", 1) },                // want `"in" isn't an operator: use one of =, <>, !=, <, <=, >, >=, like, not like`
	func() Built { return model.Query[Post]().Having("count(*)", "in", 1) },                              // want `"in" isn't an operator: use one of =, <>, !=, <, <=, >, >=, like, not like`
	func() Built { return model.Query[Post]().OrHaving("count(*)", "in", 1) },                            // want `"in" isn't an operator: use one of =, <>, !=, <, <=, >, >=, like, not like`
	func() Built { return model.Query[Post]().Join("users", "users.id", "in", "user_id") },               // want `"in" isn't an operator: use one of =, <>, !=, <, <=, >, >=, like, not like`
	func() Built { return model.Query[Post]().LeftJoin("users", "users.id", "in", "user_id") },           // want `"in" isn't an operator: use one of =, <>, !=, <, <=, >, >=, like, not like`
	func() Built { return model.Query[Post]().RightJoin("users", "users.id", "in", "user_id") },          // want `"in" isn't an operator: use one of =, <>, !=, <, <=, >, >=, like, not like`
	func() Built { return model.Query[Post]().WhereRelation("comments", "body", "in", "x") },             // want `"in" isn't an operator: use one of =, <>, !=, <, <=, >, >=, like, not like`
	func() Built { return model.Query[Post]().OrWhereRelation("comments", "body", "in", "x") },           // want `"in" isn't an operator: use one of =, <>, !=, <, <=, >, >=, like, not like`
	func() Built { return model.Query[Post]().WhereDoesntHaveRelation("comments", "body", "in", "x") },   // want `"in" isn't an operator: use one of =, <>, !=, <, <=, >, >=, like, not like`
	func() Built { return model.Query[Post]().OrWhereDoesntHaveRelation("comments", "body", "in", "x") }, // want `"in" isn't an operator: use one of =, <>, !=, <, <=, >, >=, like, not like`

	// Columns the framework finds, or leaves to the database.
	func() Built { return model.Query[Post]().Where("posts.votes", "==", 1) },                      // want `"==" isn't an operator: use one of =, <>, !=, <, <=, >, >=, like, not like`
	func() Built { return model.Query[Post]().Where("users.anything", "==", 1) },                   // want `"==" isn't an operator: use one of =, <>, !=, <, <=, >, >=, like, not like`
	func() Built { return model.Query[User]().Where("address_city", "==", "x") },                   // want `"==" isn't an operator: use one of =, <>, !=, <, <=, >, >=, like, not like`
	func() Built { return model.Query[User]().WhereRelation("posts.comments", "body", "==", "x") }, // want `"==" isn't an operator: use one of =, <>, !=, <, <=, >, >=, like, not like`
	func() Built { return model.Query[Tenant]().Where("name", "==", "x") },                         // want `"==" isn't an operator: use one of =, <>, !=, <, <=, >, >=, like, not like`

	// Calls written in other ways.
	func() Built { return (*model.Builder[Post]).Where(model.Query[Post](), "votes", "in", ids) },        // want `"in" isn't an operator: use one of =, <>, !=, <, <=, >, >=, like, not like(?<hint> \(use WhereIn, which takes no operator\))$`
	func() Built { return drafts{model.Query[Post]()}.Where("votes", "in", ids) },                        // want `"in" isn't an operator: use one of =, <>, !=, <, <=, >, >=, like, not like(?<hint> \(use WhereIn, which takes no operator\))$`
	func() Built { return authors().HasWhere("posts", func(q B) B { return q.Where("id", "in", ids) }) }, // want `"in" isn't an operator: use one of =, <>, !=, <, <=, >, >=, like, not like(?<hint> \(use WhereIn, which takes no operator\))$`

	func() Built { return model.Query[Post]().Where("votes", "=", ids) },
	func() Built { return model.Query[Post]().OrWhere("votes", "=", ids) },
	func() Built { return model.Query[Post]().WhereColumn("votes", "=", "user_id") },
	func() Built { return model.Query[Post]().WhereSub(posts(), "=", 1) },
	func() Built { return model.Query[Post]().WhereDate("title", "=", "2026-10-31") },
	func() Built { return model.Query[Post]().WhereTime("title", "=", "17:00:00") },
	func() Built { return model.Query[Post]().WhereYear("title", "=", 2026) },
	func() Built { return model.Query[Post]().WhereMonth("title", "=", 10) },
	func() Built { return model.Query[Post]().WhereDay("title", "=", 31) },
	func() Built { return model.Query[Post]().WhereJSONLength("options->tags", "=", 1) },
	func() Built { return model.Query[Post]().Having("count(*)", "=", 1) },
	func() Built { return model.Query[Post]().OrHaving("count(*)", "=", 1) },
	func() Built { return model.Query[Post]().Join("users", "users.id", "=", "user_id") },
	func() Built { return model.Query[Post]().LeftJoin("users", "users.id", "=", "user_id") },
	func() Built { return model.Query[Post]().RightJoin("users", "users.id", "=", "user_id") },
	func() Built { return model.Query[Post]().WhereRelation("comments", "body", "=", "x") },
	func() Built { return model.Query[Post]().OrWhereRelation("comments", "body", "=", "x") },
	func() Built { return model.Query[Post]().WhereDoesntHaveRelation("comments", "body", "=", "x") },
	func() Built { return model.Query[Post]().OrWhereDoesntHaveRelation("comments", "body", "=", "x") },
	func() Built { return model.Query[Post]().Where(condition()) },
	func() Built { return model.Query[Post]().WhereIn("id", ids) },

	func() Built { return model.Query[Post]().Where("title", "ILIKE", "a%") }, // want `"ILIKE" isn't an operator: use one of =, <>, !=, <, <=, >, >=, like, not like(?<hint> \(use WhereLike, with false to ignore case\))$`
	func() Built { return model.Query[Post]().WhereLike("title", "a%", false) },
}

// Panics are calls of model.Builder with a wrong operator whose names the
// framework panics on first, in words of its own. modelcolumn or
// modelrelation reports each, and dbquery none.
var Panics = []func() Built{
	func() Built { return model.Query[Post]().Where("vots", "in", ids) },
	func() Built { return model.Query[Post]().Where("posts.vots", "in", ids) },
	func() Built { return model.Query[Post]().WhereColumn("votes", "in", "usr_id") },
	func() Built { return model.Query[Post]().Join("users", "usr_id", "in", "users.id") },
	func() Built { return model.Query[User]().Where("address", "in", Address{}) },
	func() Built { return model.Query[Post]().WhereRelation("user", "address", "in", Address{}) },
	func() Built { return model.Query[Post]().WhereRelation("coments", "body", "in", "x") },
	func() Built { return model.Query[Post]().WhereRelation("comments", "bdy", "in", "x") },
	func() Built { return model.Query[Image]().WhereRelation("imageable", "id", "in", ids) },
	func() Built { return model.Query[Bill]().Where("total", "in", Money{}) },
	func() Built { return model.Query[Image]().WhereRelation("imageable", "posts.votes", "in", ids) },
	func() Built { return model.Query[NoID]().Where("name", "in", ids) },
	// Shop's owner has no ID, which no analyzer reports at the call.
	func() Built { return model.Query[Shop]().WhereRelation("owner", "name", "in", ids) },
}
