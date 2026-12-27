package builder

import (
	"errors"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"
)

var (
	seen   int
	filter *db.Query
	queue1 = make(chan int, 9)
)

func live(q *db.Query) *db.Query { return q.Where("status", "=", "live") }

func group() (string, func(*db.Query) *db.Query) { return "teams", live }

func logged(q *db.Query) *db.Query {
	seen++

	return q
}

type listing struct{ query *db.Query }

// UnsureQueries are statements that the analyzer leaves alone. The oracle doesn't run
// them.
var UnsureQueries = []func(q *db.Query) *db.Query{
	// The function of a group may do anything, when it isn't written in the call.
	func(q *db.Query) *db.Query { q.WhereGroup(live); return q },
	func(q *db.Query) *db.Query { q.JoinOn(group()); return q },
	func(q *db.Query) *db.Query { q.Scope(logged); return q },
	// These functions have an effect of their own.
	func(q *db.Query) *db.Query {
		q.WhereGroup(func(q *db.Query) *db.Query {
			seen++
			return q
		})
		q.WhereGroup(func(q *db.Query) *db.Query {
			filter = q
			return q
		})
		q.WhereGroup(func(q *db.Query) *db.Query { return logged(q) })
		q.WhereGroup(func(q *db.Query) *db.Query { return q.WhereGroup(logged) })
		q.WhereGroup(func(q *db.Query) *db.Query {
			queue1 <- 1
			return q
		})
		q.WhereGroup(func(q *db.Query) *db.Query {
			<-queue1
			return q
		})
		q.WhereGroup(func(q *db.Query) *db.Query {
			(&listing{}).query = q
			return q
		})
		q.When(true, func(q *db.Query) *db.Query {
			for range queue1 {
				return q
			}
			return q
		})

		return q
	},
	// The new query is used.
	func(q *db.Query) *db.Query {
		q = q.Where("status", "=", "live")

		return q
	},
	func(q *db.Query) *db.Query {
		p := &q
		q = q.Where("status", "=", "live")

		return *p
	},
	func(q *db.Query) (kept *db.Query) {
		kept = kept.Where("status", "=", "live")

		return
	},
	func(q *db.Query) *db.Query {
		other := q
		other = q.Where("status", "=", "live")

		return q.Union(other)
	},
	func(q *db.Query) *db.Query {
		filter = filter.Where("status", "=", "live")
		l := listing{q}
		l.query = l.query.Where("status", "=", "live")
		other := q
		other = l.query.Limit(3)
		other = db.Table("posts")
		logged(other)
		q, l.query = l.query, q

		return q
	},
	func(q *db.Query) *db.Query {
		var err error
		q, err = q.Limit(3), nil
		if err != nil {
			return nil
		}

		return logged(q)
	},
	// Nothing uses the query, but the function of the group does more.
	func(q *db.Query) *db.Query {
		other := q.Limit(3)
		other = other.WhereGroup(logged)
		other = logged(other)

		return q
	},
}

// UnsureParameters are functions that don't use the new query. One gives it to another
// variable, and one asks a function that may do anything for it.
var UnsureParameters = []func(q, other *db.Query){
	func(q, other *db.Query) { other = q.Where("status", "=", "live") },
	func(q, other *db.Query) { q = q.WhereGroup(logged) },
}

// UnsureModels are statements that say why they drop the result: a wrong column
// panics.
var UnsureModels = []func(q *model.Builder[Post]){
	func(q *model.Builder[Post]) { _ = q.Where("status", "=", "live") },
	func(q *model.Builder[Post]) { _ = q.With("author") },
	// The call that may panic isn't the last one.
	func(q *model.Builder[Post]) { _ = q.Where("status", "=", "live").Limit(1) },
	func(q *model.Builder[Post]) {
		_ = q.WhereGroup(func(q *model.Builder[Post]) *model.Builder[Post] { return q.Where("votes", ">", 1) })
	},
}

// UnsureRecovered are functions that turn the panic for a wrong name into an error.
var UnsureRecovered = []func(q *model.Builder[Post]) error{
	func(q *model.Builder[Post]) (err error) {
		defer func() {
			if refusal := recover(); refusal != nil {
				err = errors.New("no such relationship")
			}
		}()
		q.With("author")

		return nil
	},
	func(q *model.Builder[Post]) (err error) {
		defer turned(&err)
		if q != nil {
			q.Where("status", "=", "live").Limit(1)
		}

		return nil
	},
	func(q *model.Builder[Post]) (err error) {
		defer turned(&err)
		func() { q.With("author") }()

		return nil
	},
	func(q *model.Builder[Post]) (err error) {
		if q != nil {
			defer turned(&err)
			q = q.With("author")
		}

		return nil
	},
}

func turned(err *error) {
	if refusal := recover(); refusal != nil {
		*err = errors.New("the query is refused")
	}
}

// UnsureAnswers are handlers that use the response.
var UnsureAnswers = []web.Handler{
	// WithStatus changes the response that it is called on, so it is no builder.
	func(*web.Request) *web.Response {
		web.JSON("closed").WithStatus(422)

		return web.Text("ok")
	},
	func(*web.Request) *web.Response {
		response := web.Text("ok")
		response.WithHeader("X-Ran", "yes")

		return response
	},
}
