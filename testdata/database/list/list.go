// Package list holds the cases of the lists that dbquery checks: the values
// of WhereIn, WhereNotIn, FindMany, and db.In. The oracle runs each case of
// Queries, Builders, Ins, and Panics.
package list

import (
	"context"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"maps"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"example.com/app/database/operator"
	. "example.com/app/model/models"
)

// A Built is a query whose SQL the oracle asks for.
type Built = operator.Built

// Use gives the cases the context to read with.
func Use(c context.Context) { ctx = c }

var ctx = context.Background()

// A read is the error of a query that the case has run.
type read struct{ err error }

func (r read) ToSQL(context.Context) (string, []any, error) { return "", nil, r.err }

func rows[T any](_ []T, err error) Built { return read{err} }

// row is a read of one row, which the table doesn't have.
func row[T any](_ T, err error) Built {
	if _, missing := errors.AsType[*db.NotFoundError](err); missing {
		err = nil
	}

	return read{err}
}

type (
	status string
	roles  []string
	pair   [2]int64
	list   = []int64
	// A code is a driver.Valuer, and a vector is one that is a slice.
	code   struct{ n int64 }
	vector []int64
	// A Query isn't db's.
	Query struct{}
	// A stored isn't a *db.Query to a type assertion.
	stored     *db.Query
	box[T any] struct{ V T }
	// recent and drafts embed a builder, whose methods they have.
	recent struct{ *db.Query }
	drafts struct{ *model.Builder[Post] }
	// Q keeps a case with a function on one line.
	Q = *db.Query
	// A filter has a method of the builder's name, for one value.
	filter struct{ q *db.Query }
)

func (c code) Value() (driver.Value, error) { return c.n, nil }

func (v vector) Value() (driver.Value, error) { return json.Marshal([]int64(v)) }

func (f filter) WhereIn(column string, value any) *db.Query { return f.q.WhereEq(column, value) }

// In makes a value that isn't db.In's.
func (filter) In(ids []int64) db.Expr { return db.In(ids) }

// In isn't db's.
func In(value any) any { return value }

const limit = 5

var (
	id     int64 = 1
	name         = "x"
	column       = "id"
	letter byte  = 'a'
	ids          = []int64{1, 2}
	set          = map[int64]bool{1: true}
	seen         = map[int64]struct{}{1: {}}
	post   Post
	conn   *db.DB
	value  any = ids
	expr       = db.In(ids)
)

func users() *db.Query { return db.Table("users") }

func posts() *db.Query { return db.Table("posts").Select("user_id") }

func condition() (string, any) { return column, ids }

// Queries are the cases of db.Query.
var Queries = []func() Built{
	func() Built { return users().WhereIn("id", id) },    // want `WhereIn needs a slice or a subquery, but it was given int64$`
	func() Built { return users().WhereNotIn("id", id) }, // want `WhereIn needs a slice or a subquery, but it was given int64(?<hint> \(WhereNotIn takes what WhereIn takes: for one value, use WhereNe\))$`

	// The types of values, as %T prints them.
	func() Built { return users().WhereIn("id", 1) },                             // want `WhereIn needs a slice or a subquery, but it was given int`
	func() Built { return users().WhereIn("id", (limit)) },                       // want `WhereIn needs a slice or a subquery, but it was given int`
	func() Built { return users().WhereIn("id", 'a') },                           // want `WhereIn needs a slice or a subquery, but it was given int32`
	func() Built { return users().WhereIn("id", 1.5) },                           // want `WhereIn needs a slice or a subquery, but it was given float64`
	func() Built { return users().WhereIn("name", "a,b") },                       // want `WhereIn needs a slice or a subquery, but it was given string`
	func() Built { return users().WhereIn("id", id == 1) },                       // want `WhereIn needs a slice or a subquery, but it was given bool`
	func() Built { return users().WhereIn("id", nil) },                           // want `WhereIn needs a slice or a subquery, but it was given <nil>`
	func() Built { return users().WhereIn("id", (nil)) },                         // want `WhereIn needs a slice or a subquery, but it was given <nil>`
	func() Built { return users().WhereIn("id", letter) },                        // want `WhereIn needs a slice or a subquery, but it was given uint8`
	func() Built { return users().WhereIn("id", &id) },                           // want `WhereIn needs a slice or a subquery, but it was given \*int64`
	func() Built { return users().WhereIn("id", status("new")) },                 // want `WhereIn needs a slice or a subquery, but it was given list\.status`
	func() Built { return users().WhereIn("id", time.Second) },                   // want `WhereIn needs a slice or a subquery, but it was given time\.Duration`
	func() Built { return users().WhereIn("id", code{1}) },                       // want `WhereIn needs a slice or a subquery, but it was given list\.code`
	func() Built { return users().WhereIn("id", post) },                          // want `WhereIn needs a slice or a subquery, but it was given models\.Post`
	func() Built { return users().WhereIn("id", set) },                           // want `WhereIn needs a slice or a subquery, but it was given map\[int64\]bool`
	func() Built { return users().WhereIn("id", seen) },                          // want `WhereIn needs a slice or a subquery, but it was given map\[int64\]struct \{\}`
	func() Built { return users().WhereIn("id", maps.Keys(set)) },                // want `WhereIn needs a slice or a subquery, but it was given iter\.Seq\[int64\]`
	func() Built { return users().WhereIn("id", posts) },                         // want `WhereIn needs a slice or a subquery, but it was given func\(\) \*db\.Query`
	func() Built { return users().WhereIn("id", box[status]{}) },                 // want `WhereIn needs a slice or a subquery, but it was given list\.box\[example\.com/app/database/list\.status\]`
	func() Built { return users().WhereIn("id", &ids) },                          // want `WhereIn needs a slice or a subquery, but it was given \*\[\]int64`
	func() Built { return users().WhereIn("id", &pair{1, 2}) },                   // want `WhereIn needs a slice or a subquery, but it was given \*list\.pair`
	func() Built { return users().WhereIn("id", stored(posts())) },               // want `WhereIn needs a slice or a subquery, but it was given list\.stored`
	func() Built { return users().WhereIn("id", &Query{}) },                      // want `WhereIn needs a slice or a subquery, but it was given \*list\.Query`
	func() Built { return users().WhereIn("id", conn) },                          // want `WhereIn needs a slice or a subquery, but it was given \*db\.DB`
	func() Built { return users().WhereIn("id", *posts()) },                      // want `WhereIn needs a slice or a subquery, but it was given db\.Query`
	func() Built { return users().WhereIn("id", model.Query[Post]()) },           // want `WhereIn needs a slice or a subquery, but it was given \*model\.Builder\[example\.com/app/model/models\.Post\](?<hint> \(end it with Select and one column, which makes a subquery\))$`
	func() Built { return users().WhereIn("id", db.Raw("select 1")) },            // want `WhereIn needs a slice or a subquery, but it was given db\.Expr`
	func() Built { return users().WhereIn("id", func() []int64 { return ids }) }, // want `WhereIn needs a slice or a subquery, but it was given func\(\) \[\]int64`
	// A type declared in a function is named as any other.
	func() Built {
		type row struct{ ID int64 }
		return users().WhereIn("id", row{1}) // want `WhereIn needs a slice or a subquery, but it was given list\.row`
	},
	func() Built {
		type row struct{ ID int64 }
		return users().WhereIn("id", &row{1}) // want `WhereIn needs a slice or a subquery, but it was given \*list\.row`
	},

	// WhereIn refuses what db.In returns, whatever In was given.
	func() Built { return users().WhereIn("id", db.In(ids)) },                  // want `WhereIn needs a slice or a subquery, but it was given db\.Expr(?<hint> \(remove db\.In: WhereIn takes the list itself\))$`
	func() Built { return users().WhereIn("id", db.In(id)) },                   // want `WhereIn needs a slice or a subquery, but it was given db\.Expr$`
	func() Built { return users().WhereNotIn("id", (db.In(ids))) },             // want `WhereIn needs a slice or a subquery, but it was given db\.Expr(?<hint> \(remove db\.In: WhereNotIn takes the list itself\))$`
	func() Built { return users().WhereIn("id", db.In(value)) },                // want `WhereIn needs a slice or a subquery, but it was given db\.Expr(?<hint> \(remove db\.In: WhereIn takes the list itself\))$`
	func() Built { return users().WhereIn("id", db.Rows([]Post{post}, "id")) }, // want `WhereIn needs a slice or a subquery, but it was given db\.Expr$`
	func() Built { return users().WhereIn("id", filter{}.In(ids)) },            // want `WhereIn needs a slice or a subquery, but it was given db\.Expr$`
	func() Built { return users().WhereIn("id", expr) },                        // want `WhereIn needs a slice or a subquery, but it was given db\.Expr$`
	func() Built { return users().WhereIn("id", db.In(posts())) },              // want `WhereIn needs a slice or a subquery, but it was given db\.Expr(?<hint> \(remove db\.In: WhereIn takes the subquery itself\))$`
	func() Built { return users().WhereNotIn("id", db.In(posts())) },           // want `WhereIn needs a slice or a subquery, but it was given db\.Expr(?<hint> \(remove db\.In: WhereNotIn takes the subquery itself\))$`
	func() Built { return users().WhereNotIn("id", db.In(&ids)) },              // want `WhereIn needs a slice or a subquery, but it was given db\.Expr$`
	func() Built { return users().WhereNotIn("id", db.In(db.In(ids))) },        // want `WhereIn needs a slice or a subquery, but it was given db\.Expr$`
	func() Built { return users().WhereNotIn("id", &ids) },                     // want `WhereIn needs a slice or a subquery, but it was given \*\[\]int64$`
	func() Built { return users().WhereNotIn("id", set) },                      // want `WhereIn needs a slice or a subquery, but it was given map\[int64\]bool$`
	func() Built { return users().WhereNotIn("id", *posts()) },                 // want `WhereIn needs a slice or a subquery, but it was given db\.Query$`
	func() Built { return users().WhereNotIn("id", db.Raw("select 1")) },       // want `WhereIn needs a slice or a subquery, but it was given db\.Expr$`
	func() Built { return users().WhereNotIn("id", nil) },                      // want `WhereIn needs a slice or a subquery, but it was given <nil>$`
	func() Built { return users().WhereNotIn("id", &id) },                      // want `WhereIn needs a slice or a subquery, but it was given \*int64(?<hint> \(WhereNotIn takes what WhereIn takes: for one value, use WhereNe\))$`
	func() Built { return users().WhereNotIn("id", (db.In(1))) },               // want `WhereIn needs a slice or a subquery, but it was given db\.Expr(?<hint> \(WhereNotIn takes what WhereIn takes: for one value, use WhereNe\))$`

	// WhereIn takes a subquery, and returns the error that it keeps.
	func() Built { return users().WhereIn("id", posts().WhereIn("id", id)) },         // want `WhereIn needs a slice or a subquery, but it was given int64`
	func() Built { return users().WhereIn("id", posts().WhereIn("id", db.In(ids))) }, // want `WhereIn needs a slice or a subquery, but it was given db\.Expr(?<hint> \(remove db\.In: WhereIn takes the list itself\))$`
	func() Built { return users().WhereIn("id", posts().WhereIn("id", ids)) },

	// A column that isn't a constant, since the builder checks it later.
	func() Built { return users().WhereIn(column, id) }, // want `WhereIn needs a slice or a subquery, but it was given int64`

	// Calls written in other ways.
	func() Built { return (users().WhereIn)("id", id) },                                    // want `WhereIn needs a slice or a subquery, but it was given int64`
	func() Built { return (*db.Query).WhereIn(users(), "id", id) },                         // want `WhereIn needs a slice or a subquery, but it was given int64`
	func() Built { return recent{users()}.WhereIn("id", id) },                              // want `WhereIn needs a slice or a subquery, but it was given int64`
	func() Built { return users().WhereGroup(func(q Q) Q { return q.WhereIn("id", id) }) }, // want `WhereIn needs a slice or a subquery, but it was given int64`

	// Each call of a chain is reported, and the query returns the first error.
	func() Built {
		return users().
			WhereIn("id", id). // want `WhereIn needs a slice or a subquery, but it was given int64`
			OrderBy("id").
			WhereNotIn("name", name) // want `WhereIn needs a slice or a subquery, but it was given string(?<hint> \(WhereNotIn takes what WhereIn takes: for one value, use WhereNe\))$`
	},

	func() Built { return users().WhereIn("id", ids) },
	func() Built { return users().WhereNotIn("id", ids) },
	func() Built { return users().WhereIn("id", []any{1, "x"}) },
	func() Built { return users().WhereIn("id", []int64{}) },
	func() Built { return users().WhereIn("id", []int64(nil)) },
	func() Built { return users().WhereIn("id", [2]int{1, 2}) },
	func() Built { return users().WhereIn("id", []byte("ab")) },
	func() Built { return users().WhereIn("id", json.RawMessage("ab")) },
	func() Built { return users().WhereIn("id", roles{"a"}) },
	func() Built { return users().WhereIn("id", pair{1, 2}) },
	func() Built { return users().WhereIn("id", list{1, 2}) },
	func() Built { return users().WhereIn("id", vector{1, 2}) },
	func() Built { return users().WhereIn("id", []code{{1}}) },
	func() Built { return users().WhereIn("id", posts()) },
	func() Built { return users().WhereNotIn("id", posts()) },
	func() Built { return users().WhereIn("id", Q(posts())) },
	func() Built { return users().WhereIn("id", model.Query[Post]().Select("user_id")) },
	func() Built { return users().WhereIn(condition()) },
	func() Built { return (*db.Query).WhereIn(users(), "id", ids) },
	func() Built { return filter{users()}.WhereIn("id", id) },
	func() Built { return users().WhereEq("id", id) },
}

// Builders are the cases of model.Builder, and of model.FindMany.
var Builders = []func() Built{
	func() Built { return model.Query[Post]().WhereIn("user_id", id) },                    // want `WhereIn needs a slice or a subquery, but it was given int64`
	func() Built { return model.Query[Post]().WhereNotIn("user_id", id) },                 // want `WhereIn needs a slice or a subquery, but it was given int64(?<hint> \(WhereNotIn takes what WhereIn takes: for one value, use WhereNe\))$`
	func() Built { return model.Query[Post]().WhereIn("user_id", model.Query[User]()) },   // want `WhereIn needs a slice or a subquery, but it was given \*model\.Builder\[example\.com/app/model/models\.User\](?<hint> \(end it with Select and one column, which makes a subquery\))$`
	func() Built { return model.Query[Post]().WhereIn("users.anything", id) },             // want `WhereIn needs a slice or a subquery, but it was given int64`
	func() Built { return drafts{model.Query[Post]()}.WhereIn("user_id", id) },            // want `WhereIn needs a slice or a subquery, but it was given int64`
	func() Built { return (*model.Builder[Post]).WhereIn(model.Query[Post](), "id", id) }, // want `WhereIn needs a slice or a subquery, but it was given int64`
	func() Built { return rows(model.Query[Post]().FindMany(ctx, id)) },                   // want `WhereIn needs a slice or a subquery, but it was given int64(?<hint> \(FindMany gives its keys to WhereIn: for one key, use Find\))$`
	func() Built { return rows(model.FindMany[Post](ctx, id)) },                           // want `WhereIn needs a slice or a subquery, but it was given int64(?<hint> \(FindMany gives its keys to WhereIn: for one key, use Find\))$`
	func() Built { return rows(model.FindMany[Post](ctx, db.In(id))) },                    // want `WhereIn needs a slice or a subquery, but it was given db\.Expr(?<hint> \(FindMany gives its keys to WhereIn: for one key, use Find\))$`

	func() Built { return rows(model.FindMany[Post](ctx, &ids)) },                // want `WhereIn needs a slice or a subquery, but it was given \*\[\]int64$`
	func() Built { return rows(model.FindMany[Post](ctx, (db.In(ids)))) },        // want `WhereIn needs a slice or a subquery, but it was given db\.Expr(?<hint> \(remove db\.In: FindMany takes the list itself\))$`
	func() Built { return rows(model.FindMany[Post](ctx, model.Query[Post]())) }, // want `WhereIn needs a slice or a subquery, but it was given \*model\.Builder\[example\.com/app/model/models\.Post\](?<hint> \(end it with Select and one column, which makes a subquery\))$`

	func() Built { return model.Query[Post]().WhereIn("user_id", ids) },
	func() Built { return model.Query[Post]().WhereNe("user_id", id) },
	func() Built { return row(model.Find[Post](ctx, id)) },
	func() Built { return row(model.Query[Post]().Find(ctx, id)) },
	func() Built { return model.Query[Post]().WhereNotIn("user_id", ids) },
	func() Built { return model.Query[Post]().WhereIn("user_id", users().Select("id")) },
	func() Built { return model.Query[Post]().WhereIn(condition()) },
	func() Built { return rows(model.Query[Post]().FindMany(ctx, ids)) },
	func() Built { return rows(model.FindMany[Post](ctx, ids)) },
	func() Built { return rows(model.FindMany[Post](ctx, users().Select("id"))) },
}

// Ins are the cases of db.In, whose error the query that binds its value
// returns.
var Ins = []func() Built{
	func() Built { return users().WhereRaw("id in (?)", db.In(id)) },                                     // want `In needs a slice, but it was given int64`
	func() Built { return users().WhereRaw("id in (?)", db.In(nil)) },                                    // want `In needs a slice, but it was given <nil>`
	func() Built { return users().WhereRaw("id in (?)", db.In(posts())) },                                // want `In needs a slice, but it was given \*db\.Query`
	func() Built { return users().WhereRaw("id in (?)", db.In(db.In(ids))) },                             // want `In needs a slice, but it was given db\.Expr$`
	func() Built { return users().WhereRaw("id in (?)", db.In(db.In(id))) },                              // want `In needs a slice, but it was given db\.Expr`
	func() Built { return users().WhereRaw("id in (?)", db.In(db.In(db.In(id)))) },                       // want `In needs a slice, but it was given db\.Expr`
	func() Built { return users().Where("id", "=", db.In(id)) },                                          // want `In needs a slice, but it was given int64`
	func() Built { return users().SelectRaw("id in (?) as known", db.In(id)) },                           // want `In needs a slice, but it was given int64`
	func() Built { return users().WhereEq("id", db.Raw("any (?)", db.In(id))) },                          // want `In needs a slice, but it was given int64`
	func() Built { return rows(db.Select[User](ctx, "select * from users where id in (?)", db.In(id))) }, // want `In needs a slice, but it was given int64`

	func() Built { return users().WhereRaw("id in (?)", db.In(ids)) },
	func() Built { return users().WhereRaw("id in (?)", db.In([2]int{1, 2})) },
	func() Built { return users().WhereRaw("id in (?)", db.In(roles{"a"})) },
	func() Built { return users().WhereRaw("id = ?", In(id)) },
	func() Built { return rows(db.Select[User](ctx, "select * from users where id in (?)", db.In(ids))) },
}

// Panics are calls with a value that isn't a list whose names or model the
// framework panics on first. modelcolumn reports each, and dbquery none.
var Panics = []func() Built{
	func() Built { return model.Query[Post]().WhereIn("usr_id", id) },
	func() Built { return model.Query[Post]().WhereNotIn("posts.usr_id", id) },
	func() Built { return model.Query[Post]().WhereIn("usr_id", db.In(id)) },
	func() Built { return model.Query[User]().WhereIn("address", id) },
	func() Built { return rows(model.FindMany[NoID](ctx, id)) },
	func() Built { return rows(model.FindMany[UserRole](ctx, id)) },
}
