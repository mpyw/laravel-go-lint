package builder

import (
	"errors"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/pagination"
	"go.laravel.com/queue"
	"go.laravel.com/web"
)

// Queries are methods of a query of the table posts. Its first condition is on the
// column team_id.
var Queries = []Case[*db.Query]{
	{
		func(q *db.Query) { q.Where("status", "=", "live") }, // want "Where returns a new query and leaves the old one as it was, so this call has no effect: use the query it returns"
		func(q *db.Query) *db.Query { return q.Where("status", "=", "live") },
	},
	{
		func(q *db.Query) { q.Where("status", "=", "live").Limit(5) }, // want "Limit returns a new query and leaves the old one as it was, so this call has no effect: use the query it returns"
		func(q *db.Query) *db.Query { return q.Where("status", "=", "live").Limit(5) },
	},
	{
		func(q *db.Query) { q.WhereEqIf(true, "status", "live") }, // want "WhereEqIf returns a new query and leaves the old one as it was, so this call has no effect: use the query it returns"
		func(q *db.Query) *db.Query { return q.WhereEqIf(true, "status", "live") },
	},
	// The function of a group only adds to the query that it returns.
	{
		func(q *db.Query) {
			q.WhereGroup( // want "WhereGroup returns a new query and leaves the old one as it was, so this call has no effect: use the query it returns"
				func(q *db.Query) *db.Query {
					votes := int64(100)
					votes++
					q = q.Where("votes", ">", votes)

					return q.OrWhere("pinned", "=", true)
				},
			)
		},
		func(q *db.Query) *db.Query {
			return q.WhereGroup(func(q *db.Query) *db.Query {
				return q.Where("votes", ">", 100).OrWhere("pinned", "=", true)
			})
		},
	},
	{
		func(q *db.Query) {
			(*db.Query).WhereGroup(q, // want "WhereGroup returns a new query and leaves the old one as it was, so this call has no effect: use the query it returns"
				func(q *db.Query) *db.Query { return q.Where("votes", ">", 100) })
		},
		func(q *db.Query) *db.Query {
			return (*db.Query).WhereGroup(q, func(q *db.Query) *db.Query { return q.Where("votes", ">", 100) })
		},
	},
	// Only this function has the new query.
	{
		func(q *db.Query) {
			q = q.Where("status", "=", "live") // want "this call of Where has no effect, since nothing uses the new query that it gives q"
		},
		func(q *db.Query) *db.Query {
			q = q.Where("status", "=", "live")

			return q
		},
	},
	{
		func(q *db.Query) {
			if q := q.Latest("id"); true {
				q = q.OrderBy("title").Limit(3) // want "this call of Limit has no effect, since nothing uses the new query that it gives q"
			}
		},
		func(q *db.Query) *db.Query {
			q = q.Latest("id")

			return q.OrderBy("title").Limit(3)
		},
	},
}

// Post is a model with a table of its own.
type Post struct {
	ID     int64
	TeamID int64
	Status string
	Votes  int64
}

// Models are methods of a query of Post, which has the condition of Queries.
var Models = []Case[*model.Builder[Post]]{
	{
		func(q *model.Builder[Post]) { q.Where("status", "=", "live") }, // want "Where returns a new builder and leaves the old one as it was, so this call has no effect: use the builder it returns"
		func(q *model.Builder[Post]) *model.Builder[Post] { return q.Where("status", "=", "live") },
	},
	{
		func(q *model.Builder[Post]) { q.Latest("id") }, // want "Latest returns a new builder and leaves the old one as it was, so this call has no effect: use the builder it returns"
		func(q *model.Builder[Post]) *model.Builder[Post] { return q.Latest("id") },
	},
	{
		func(q *model.Builder[Post]) {
			q.When(true, // want "When returns a new builder and leaves the old one as it was, so this call has no effect: use the builder it returns"
				func(q *model.Builder[Post]) *model.Builder[Post] { return q.Where("votes", ">", 100) })
		},
		func(q *model.Builder[Post]) *model.Builder[Post] {
			return q.When(true, func(q *model.Builder[Post]) *model.Builder[Post] { return q.Where("votes", ">", 100) })
		},
	},
}

// Groups are functions that add to a group, which is given to a query of posts. A
// group without a condition is left out.
var Groups = []struct{ Drop, Keep func(*db.Query) *db.Query }{
	{
		func(q *db.Query) *db.Query {
			q.Where("votes", ">", 100)     // want "Where returns a new query and leaves the old one as it was, so this call has no effect: use the query it returns"
			q.OrWhere("pinned", "=", true) // want "OrWhere returns a new query and leaves the old one as it was, so this call has no effect: use the query it returns"

			return q
		},
		func(q *db.Query) *db.Query { return q.Where("votes", ">", 100).OrWhere("pinned", "=", true) },
	},
}

// Pages are methods of a page of posts.
var Pages = []Case[*pagination.Paginator[Post]]{
	{
		func(p *pagination.Paginator[Post]) { p.WithPath("/admin/posts") }, // want "WithPath returns a new paginator and leaves the old one as it was, so this call has no effect: use the paginator it returns"
		func(p *pagination.Paginator[Post]) *pagination.Paginator[Post] { return p.WithPath("/admin/posts") },
	},
	{
		func(p *pagination.Paginator[Post]) { p.Appends(map[string][]string{"sort": {"votes"}}) }, // want "Appends returns a new paginator and leaves the old one as it was, so this call has no effect: use the paginator it returns"
		func(p *pagination.Paginator[Post]) *pagination.Paginator[Post] {
			return p.Appends(map[string][]string{"sort": {"votes"}})
		},
	},
}

// Dates are methods of a date.
var Dates = []Case[date.Date]{
	{
		func(d date.Date) { d.AddDays(7) }, // want "AddDays returns a new date and leaves the old one as it was, so this call has no effect: use the date it returns"
		func(d date.Date) date.Date { return d.AddDays(7) },
	},
}

// Decimals are methods of a decimal number.
var Decimals = []Case[numeric.Decimal]{
	{
		func(n numeric.Decimal) { n.Add(numeric.FromInt(5)) }, // want "Add returns a new decimal and leaves the old one as it was, so this call has no effect: use the decimal it returns"
		func(n numeric.Decimal) numeric.Decimal { return n.Add(numeric.FromInt(5)) },
	},
	{
		func(n numeric.Decimal) { n.Round(0) }, // want "Round returns a new decimal and leaves the old one as it was, so this call has no effect: use the decimal it returns"
		func(n numeric.Decimal) numeric.Decimal { return n.Round(0) },
	},
}

var errSecret = errors.New("secret")

// Answers are handlers that make a response and go on, and the same ones when they
// return it. The refusals, such as web.Abort, are authresult's.
var Answers = []struct{ Drop, Keep web.Handler }{
	{
		func(*web.Request) *web.Response {
			web.JSON(map[string]bool{"closed": true}) // want "JSON only returns a response and doesn't send it, so this call has no effect, and the code after it runs: return the response"

			return web.Text("the secret")
		},
		func(*web.Request) *web.Response { return web.JSON(map[string]bool{"closed": true}) },
	},
	{
		func(*web.Request) *web.Response {
			web.NoContent() // want "NoContent only returns a response and doesn't send it, so this call has no effect, and the code after it runs: return the response"

			return web.Text("the secret")
		},
		func(*web.Request) *web.Response { return web.NoContent() },
	},
}

// Verdicts are functions that make an error and go on, and the same ones when they
// return it.
var Verdicts = []struct{ Drop, Keep func() error }{
	{
		func() error {
			queue.Delete() // want "Delete only returns an error, so this call has no effect, and the code after it runs: return the error"

			return nil
		},
		func() error { return queue.Delete() },
	},
	{
		func() error {
			queue.Release(60) // want "Release only returns an error, so this call has no effect, and the code after it runs: return the error"

			return nil
		},
		func() error { return queue.Release(60) },
	},
	{
		func() error {
			queue.Fail(errSecret) // want "Fail only returns an error, so this call has no effect, and the code after it runs: return the error"

			return nil
		},
		func() error { return queue.Fail(errSecret) },
	},
	// A deferred call runs once the function has gone on.
	{
		func() error {
			defer queue.Release(60) // want "Release only returns an error, so this call has no effect, and the code after it runs$"

			return nil
		},
		func() error { return queue.Release(60) },
	},
}

// Without are functions that can't return what they make.
var Without = []func(){
	func() {
		queue.Release(60) // want "Release only returns an error, so this call has no effect, and the code after it runs$"
	},
	func() {
		web.JSON("closed") // want "JSON only returns a response and doesn't send it, so this call has no effect, and the code after it runs$"
	},
}
