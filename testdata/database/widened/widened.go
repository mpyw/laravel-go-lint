// Package widened holds the cases of the conditions joined with or that dbquery
// checks. The oracle runs each case of Cases on the posts of two users, and each
// with a want must reach those of the other one. Each case of Grouped must not.
package widened

import (
	"context"
	"strings"

	"go.laravel.com/model"

	. "example.com/app/model/models"
)

// A Case runs a query for the posts of user.
type Case func(ctx context.Context, user *User) ([]Post, error)

// titled is a condition that a function adds.
func titled(q *model.Builder[Post]) *model.Builder[Post] { return q.WhereEq("title", "Hello") }

type holder struct{ user User }

func same(user *User) *User { return user }

// Cases are the queries whose or is beside the relationship's key.
var Cases = []Case{
	func(ctx context.Context, user *User) ([]Post, error) {
		return model.Related[Post](user).WhereGt("votes", 100).OrWhereEq("title", "Hello").Get(ctx) // want `OrWhereEq can match rows of other parents, since it joins with or beside the key that model\.Related adds: put the conditions after model\.Related in a WhereGroup`
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		return model.Related[Post](user).WhereEq("votes", 1).OrWhere("title", "=", "Hello").Get(ctx) // want `OrWhere can match rows of other parents, since it joins with or beside the key that model\.Related adds: put the conditions after model\.Related in a WhereGroup`
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		return model.Related[Post](user).WhereEq("votes", 1).OrWhereNe("title", "Mine").Get(ctx) // want `OrWhereNe can match rows of other parents, since it joins with or beside the key that model\.Related adds: put the conditions after model\.Related in a WhereGroup`
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		return model.Related[Post](user).WhereEq("title", "Mine").OrWhereGt("votes", 100).Get(ctx) // want `OrWhereGt can match rows of other parents, since it joins with or beside the key that model\.Related adds: put the conditions after model\.Related in a WhereGroup`
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		return model.Related[Post](user).WhereEq("title", "Mine").OrWhereGe("votes", 100).Get(ctx) // want `OrWhereGe can match rows of other parents, since it joins with or beside the key that model\.Related adds: put the conditions after model\.Related in a WhereGroup`
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		return model.Related[Post](user).WhereEq("title", "Mine").OrWhereLt("votes", 1000).Get(ctx) // want `OrWhereLt can match rows of other parents, since it joins with or beside the key that model\.Related adds: put the conditions after model\.Related in a WhereGroup`
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		return model.Related[Post](user).WhereEq("title", "Mine").OrWhereLe("votes", 1000).Get(ctx) // want `OrWhereLe can match rows of other parents, since it joins with or beside the key that model\.Related adds: put the conditions after model\.Related in a WhereGroup`
	},
	// The search of a title or a body, the usual shape of this.
	func(ctx context.Context, user *User) ([]Post, error) {
		return model.Related[Post](user).WhereLike("title", "%ell%", false).OrWhereLike("options", "%ell%", false).Get(ctx) // want `OrWhereLike can match rows of other parents, since it joins with or beside the key that model\.Related adds: put the conditions after model\.Related in a WhereGroup`
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		return model.Related[Post](user).WhereNull("options").OrWhereNotLike("title", "%ine%", false).Get(ctx) // want `OrWhereNotLike can match rows of other parents, since it joins with or beside the key that model\.Related adds: put the conditions after model\.Related in a WhereGroup`
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		return model.Related[Post](user).WhereGt("votes", 100).OrWhereRaw("title = ?", "Hello").Get(ctx) // want `OrWhereRaw can match rows of other parents, since it joins with or beside the key that model\.Related adds: put the conditions after model\.Related in a WhereGroup`
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		return model.Related[Post](user).WhereGt("votes", 100).OrHas("comments").Get(ctx) // want `OrHas can match rows of other parents, since it joins with or beside the key that model\.Related adds: put the conditions after model\.Related in a WhereGroup`
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		return model.Related[Post](user).WhereGt("votes", 100).OrDoesntHave("comments").Get(ctx) // want `OrDoesntHave can match rows of other parents, since it joins with or beside the key that model\.Related adds: put the conditions after model\.Related in a WhereGroup`
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		return model.Related[Post](user).Has("comments").OrHasWhere("comments", func(q *model.Builder[Comment]) *model.Builder[Comment] { // want `OrHasWhere can match rows of other parents, since it joins with or beside the key that model\.Related adds: put the conditions after model\.Related in a WhereGroup`
			return q.WhereEq("body", "Hello")
		}).Get(ctx)
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		return model.Related[Post](user).WhereGt("votes", 100).OrDoesntHaveWhere("comments", func(q *model.Builder[Comment]) *model.Builder[Comment] { // want `OrDoesntHaveWhere can match rows of other parents, since it joins with or beside the key that model\.Related adds: put the conditions after model\.Related in a WhereGroup`
			return q.WhereEq("body", "Nobody")
		}).Get(ctx)
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		return model.Related[Post](user).WhereGt("votes", 100).OrWhereRelation("comments", "body", "=", "Hello").Get(ctx) // want `OrWhereRelation can match rows of other parents, since it joins with or beside the key that model\.Related adds: put the conditions after model\.Related in a WhereGroup`
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		return model.Related[Post](user).WhereGt("votes", 100).OrWhereRelationEq("comments", "body", "Hello").Get(ctx) // want `OrWhereRelationEq can match rows of other parents, since it joins with or beside the key that model\.Related adds: put the conditions after model\.Related in a WhereGroup`
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		return model.Related[Post](user).WhereGt("votes", 100).OrWhereDoesntHaveRelation("comments", "body", "=", "Nobody").Get(ctx) // want `OrWhereDoesntHaveRelation can match rows of other parents, since it joins with or beside the key that model\.Related adds: put the conditions after model\.Related in a WhereGroup`
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		return model.Related[Post](user).WhereGt("votes", 100).OrWhereDoesntHaveRelationEq("comments", "body", "Nobody").Get(ctx) // want `OrWhereDoesntHaveRelationEq can match rows of other parents, since it joins with or beside the key that model\.Related adds: put the conditions after model\.Related in a WhereGroup`
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		return model.Related[Post](user).WhereGt("votes", 100).OrWhereGroup(func(q *model.Builder[Post]) *model.Builder[Post] { // want `OrWhereGroup can match rows of other parents, since it joins with or beside the key that model\.Related adds: put the conditions after model\.Related in a WhereGroup`
			return q.WhereEq("title", "Hello")
		}).Get(ctx)
	},
	// A function that gives no query adds no condition.
	func(ctx context.Context, user *User) ([]Post, error) {
		return model.Related[Post](user).WhereGt("votes", 100).OrWhereGroup(func(q *model.Builder[Post]) *model.Builder[Post] { // want `OrWhereGroup can match rows of other parents, since it joins with or beside the key that model\.Related adds: put the conditions after model\.Related in a WhereGroup`
			return q.WhereEq("title", strings.TrimSpace("Hello "))
		}).Get(ctx)
	},
	// The parent is a field, or what a function gives.
	func(ctx context.Context, user *User) ([]Post, error) {
		owned := holder{*user}

		return model.Related[Post](&owned.user).WhereGt("votes", 100).OrWhereEq("title", "Hello").Get(ctx) // want `OrWhereEq can match rows of other parents, since it joins with or beside the key that model\.Related adds: put the conditions after model\.Related in a WhereGroup`
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		return model.Related[Post](same(user)).WhereGt("votes", 100).OrWhereEq("title", "Hello").Get(ctx) // want `OrWhereEq can match rows of other parents, since it joins with or beside the key that model\.Related adds: put the conditions after model\.Related in a WhereGroup`
	},
	// A value in a variable that the parent has nothing to do with.
	func(ctx context.Context, user *User) ([]Post, error) {
		var none string
		term := "Hello"
		term = term + none

		return model.Related[Post](user).WhereGt("votes", 100).OrWhereEq("title", term).Get(ctx) // want `OrWhereEq can match rows of other parents, since it joins with or beside the key that model\.Related adds: put the conditions after model\.Related in a WhereGroup`
	},
	// What comes between, and after, changes nothing. The first Or has the report.
	func(ctx context.Context, user *User) ([]Post, error) {
		return model.Related[Post](user).
			WhereIn("votes", []int64{1, 2}).
			Latest("id").
			Limit(10).
			OrWhereEq("title", "Hello"). // want `OrWhereEq can match rows of other parents, since it joins with or beside the key that model\.Related adds: put the conditions after model\.Related in a WhereGroup`
			OrWhereEq("title", "Other").
			WhereNotNull("title").
			Get(ctx)
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		return (*model.Builder[Post]).OrWhereEq(model.Related[Post](user).WhereGt("votes", 100), "title", "Hello").Get(ctx) // want `OrWhereEq can match rows of other parents, since it joins with or beside the key that model\.Related adds: put the conditions after model\.Related in a WhereGroup`
	},
}

// Grouped are the fixes: the or is inside a group, beside which the key stands.
var Grouped = []Case{
	func(ctx context.Context, user *User) ([]Post, error) {
		return model.Related[Post](user).WhereGroup(func(q *model.Builder[Post]) *model.Builder[Post] {
			return q.WhereGt("votes", 100).OrWhereEq("title", "Hello")
		}).Get(ctx)
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		return model.Related[Post](user).Scope(func(q *model.Builder[Post]) *model.Builder[Post] {
			return q.WhereGt("votes", 100).OrWhereEq("title", "Hello")
		}).Get(ctx)
	},
}

// column is a column that a variable holds.
var column = "title"

// Unsure are queries that the analyzer leaves alone. Most widen on purpose, and the
// others aren't known to widen. The oracle doesn't run them.
var Unsure = []Case{
	// Nothing but the key comes before: the posts of the user, or those called Hello.
	func(ctx context.Context, user *User) ([]Post, error) {
		return model.Related[Post](user).OrWhereEq("title", "Hello").Get(ctx)
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		return model.Related[Post](user).Latest("id").OrWhereEq("title", "Hello").OrWhereEq("title", "Other").Get(ctx)
	},
	// A condition that may add nothing.
	func(ctx context.Context, user *User) ([]Post, error) {
		return model.Related[Post](user).WhereEqIf(column == "", "votes", 1).OrWhereEq("title", "Hello").Get(ctx)
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		return model.Related[Post](user).WhereContainsIf(false, "title", "x").OrWhereEq("title", "Hello").Get(ctx)
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		return model.Related[Post](user).WhereGroup(titled).OrWhereEq("title", "Hello").Get(ctx)
	},
	// The or names a key, or the parent.
	func(ctx context.Context, user *User) ([]Post, error) {
		return model.Related[Post](user).WhereGt("votes", 100).OrWhereEq("user_id", 2).Get(ctx)
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		return model.Related[Post](user).WhereGt("votes", 100).OrWhereEq("posts.id", 1).Get(ctx)
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		return model.Related[Post](user).WhereGt("votes", 100).OrWhereEq("title", user.Name).Get(ctx)
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		return model.Related[Post](&*user).WhereGt("votes", 100).OrWhereRaw("options = ?", user.Email).Get(ctx)
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		return model.Related[Post](user).WhereGt("votes", 100).OrWhereRaw("title = ? and user_id = 2", "Hello").Get(ctx)
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		return model.Related[Post](user).WhereGt("votes", 100).OrWhereBelongsTo(user).Get(ctx)
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		return model.Related[Post](user).WhereGt("votes", 100).OrWhereGroup(func(q *model.Builder[Post]) *model.Builder[Post] {
			return q.WhereBelongsTo(user)
		}).Get(ctx)
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		return model.Related[Post](user).WhereGt("votes", 100).OrHasWhere("comments", func(q *model.Builder[Comment]) *model.Builder[Comment] {
			return q.WhereEq("post_id", 1)
		}).Get(ctx)
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		author := &User{ID: 2}

		return model.Related[Post](user).WhereGt("votes", 100).OrWhereGroup(func(q *model.Builder[Post]) *model.Builder[Post] {
			return q.WhereBelongsTo(author)
		}).Get(ctx)
	},
	// The value comes from the parent by way of variables, or the parent is another's copy.
	func(ctx context.Context, user *User) ([]Post, error) {
		var name string
		name = user.Name
		title := "%" + name + "%"

		return model.Related[Post](user).WhereGt("votes", 100).OrWhereLike("title", title, false).Get(ctx)
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		owner := user

		return model.Related[Post](owner).WhereGt("votes", 100).OrWhereEq("title", user.Name).Get(ctx)
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		names := make(chan string, 1)
		names <- user.Name
		titles := map[string]string{}
		for title := range names {
			titles["mine"] = title

			break
		}
		mine, ok := titles["mine"]
		var first, second = mine, ok

		return model.Related[Post](user).WhereGt("votes", 100).OrWhereRaw("title = ? and ?", first, second).Get(ctx)
	},
	// A part of a variable, or of what a function gives, is set.
	func(ctx context.Context, user *User) ([]Post, error) {
		var mine holder
		mine.user.Name = user.Name
		same(user).Name = mine.user.Name
		title := new(string)
		*title = user.Name

		return model.Related[Post](user).WhereGt("votes", 100).OrWhereEq("title", *title).Get(ctx)
	},
	// The parent comes through a map, so only its type tells that the value is its own.
	func(ctx context.Context, user *User) ([]Post, error) {
		parents := map[int]*User{0: user}
		owner := parents[0]

		return model.Related[Post](owner).WhereGt("votes", 100).OrWhereRaw("title = ?", user.Name).Get(ctx)
	},
	// What the or adds isn't written here.
	func(ctx context.Context, user *User) ([]Post, error) {
		return model.Related[Post](user).WhereGt("votes", 100).OrWhereEq(column, "Hello").Get(ctx)
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		return model.Related[Post](user).WhereGt("votes", 100).OrWhereGroup(titled).Get(ctx)
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		return model.Related[Post](user).WhereGt("votes", 100).OrWhereGroup(func(q *model.Builder[Post]) *model.Builder[Post] {
			return titled(q)
		}).Get(ctx)
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		return model.Related[Post](user).WhereGt("votes", 100).OrWhereGroup(func(q *model.Builder[Post]) *model.Builder[Post] {
			return q.WhereEq(column, "Hello")
		}).Get(ctx)
	},
	// An or of a having adds no where.
	func(ctx context.Context, user *User) ([]Post, error) {
		return model.Related[Post](user).WhereGt("votes", 100).OrHaving("votes", ">", 1).Get(ctx)
	},
	// The query isn't one of model.Related, or not written as a chain from it.
	func(ctx context.Context, _ *User) ([]Post, error) {
		return model.Query[Post]().WhereGt("votes", 100).OrWhereEq("title", "Hello").Get(ctx)
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		q := model.Related[Post](user).WhereGt("votes", 100)

		return q.OrWhereEq("title", "Hello").Get(ctx)
	},
}
