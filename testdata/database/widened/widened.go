// Package widened holds the cases of the conditions joined with or that dbquery
// checks. The oracle runs each case of Cases on the posts of two users, and each
// with a want must reach those of the other one. Each case of Grouped and Filtered must not.
package widened

import (
	"context"
	"encoding/json"
	"fmt"
	"iter"
	"slices"
	"sort"
	"strings"
	"sync"

	"go.laravel.com/db"
	"go.laravel.com/model"

	. "example.com/app/model/models"
)

// A Case runs a query for the posts of user.
type Case func(ctx context.Context, user *User) ([]Post, error)

// titled is a condition that a function adds.
func titled(q *model.Builder[Post]) *model.Builder[Post] { return q.WhereEq("title", "Hello") }

type holder struct{ user User }

func same(user *User) *User { return user }

// fill sets a title to the name of the user.
func fill(title *string, user *User) { *title = user.Name }

// fillAny does so for a pointer that it isn't told of.
func fillAny(title any, user *User) { *(title.(*string)) = user.Name }

func each(user *User, f func(string)) { f(user.Name) }

func names(user *User) iter.Seq[string] { return func(yield func(string) bool) { yield(user.Name) } }

// A box holds a title by a pointer.
type box struct{ title *string }

func (b box) set(user *User) { *b.title = user.Name }

// kept holds a value.
type kept[T any] struct{ value T }

func (k *kept[T]) set(value T) { k.value = value }

func (k kept[T]) get() T { return k.value }

func titledBy(ctx context.Context, user *User, title *string) ([]Post, error) {
	return model.Related[Post](user).WhereGt("votes", 100).OrWhereEq("title", *title).Get(ctx)
}

func named(titles map[string]string, user *User) { titles["mine"] = user.Name }

func greeting() string { return "Hello" }

// words are texts.
type words []string

func (w words) first() string { return w[0] }

func (w *words) add(user *User) { (*w)[0] = user.Name }

func current(ctx context.Context) string {
	user, _ := model.Find[User](ctx, 1)

	return user.Name
}

func titledAs(ctx context.Context, user *User, title string) ([]Post, error) {
	return model.Related[Post](user).WhereGt("votes", 100).OrWhereEq("title", title).Get(ctx)
}

func namesOf(ctx context.Context, user *User) (context.Context, *User, string) {
	return ctx, user, user.Name
}

// A search is for a title.
type search struct{ title string }

func (s search) run(ctx context.Context, user *User) ([]Post, error) {
	return model.Related[Post](user).WhereGt("votes", 100).OrWhereEq("title", s.title).Get(ctx)
}

func (s *search) load(user *User) { s.title = user.Name }

// Cases are the queries whose or is beside the relationship's key.
var Cases = []Case{
	func(ctx context.Context, user *User) ([]Post, error) {
		return model.Related[Post](user).WhereGt("votes", 100).OrWhereEq("title", "Hello").Get(ctx) // want `OrWhereEq can match rows of other parents, since it joins with or beside the key that model\.Related adds: put only the alternatives, with every Or method, in a WhereGroup, and leave the conditions that every row must meet outside it`
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		return model.Related[Post](user).WhereEq("votes", 1).OrWhere("title", "=", "Hello").Get(ctx) // want `OrWhere can match rows of other parents, since it joins with or beside the key that model\.Related adds: put only the alternatives, with every Or method, in a WhereGroup, and leave the conditions that every row must meet outside it`
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		return model.Related[Post](user).WhereEq("votes", 1).OrWhereNe("title", "Mine").Get(ctx) // want `OrWhereNe can match rows of other parents, since it joins with or beside the key that model\.Related adds: put only the alternatives, with every Or method, in a WhereGroup, and leave the conditions that every row must meet outside it`
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		return model.Related[Post](user).WhereEq("title", "Mine").OrWhereGt("votes", 100).Get(ctx) // want `OrWhereGt can match rows of other parents, since it joins with or beside the key that model\.Related adds: put only the alternatives, with every Or method, in a WhereGroup, and leave the conditions that every row must meet outside it`
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		return model.Related[Post](user).WhereEq("title", "Mine").OrWhereGe("votes", 100).Get(ctx) // want `OrWhereGe can match rows of other parents, since it joins with or beside the key that model\.Related adds: put only the alternatives, with every Or method, in a WhereGroup, and leave the conditions that every row must meet outside it`
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		return model.Related[Post](user).WhereEq("title", "Mine").OrWhereLt("votes", 1000).Get(ctx) // want `OrWhereLt can match rows of other parents, since it joins with or beside the key that model\.Related adds: put only the alternatives, with every Or method, in a WhereGroup, and leave the conditions that every row must meet outside it`
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		return model.Related[Post](user).WhereEq("title", "Mine").OrWhereLe("votes", 1000).Get(ctx) // want `OrWhereLe can match rows of other parents, since it joins with or beside the key that model\.Related adds: put only the alternatives, with every Or method, in a WhereGroup, and leave the conditions that every row must meet outside it`
	},
	// The search of a title or a body, the usual shape of this.
	func(ctx context.Context, user *User) ([]Post, error) {
		return model.Related[Post](user).WhereLike("title", "%ell%", false).OrWhereLike("options", "%ell%", false).Get(ctx) // want `OrWhereLike can match rows of other parents, since it joins with or beside the key that model\.Related adds: put only the alternatives, with every Or method, in a WhereGroup, and leave the conditions that every row must meet outside it`
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		return model.Related[Post](user).WhereNull("options").OrWhereNotLike("title", "%ine%", false).Get(ctx) // want `OrWhereNotLike can match rows of other parents, since it joins with or beside the key that model\.Related adds: put only the alternatives, with every Or method, in a WhereGroup, and leave the conditions that every row must meet outside it`
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		return model.Related[Post](user).WhereGt("votes", 100).OrWhereRaw("title = ?", "Hello").Get(ctx) // want `OrWhereRaw can match rows of other parents, since it joins with or beside the key that model\.Related adds: put only the alternatives, with every Or method, in a WhereGroup, and leave the conditions that every row must meet outside it`
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		return model.Related[Post](user).WhereGt("votes", 100).OrHas("comments").Get(ctx) // want `OrHas can match rows of other parents, since it joins with or beside the key that model\.Related adds: put only the alternatives, with every Or method, in a WhereGroup, and leave the conditions that every row must meet outside it`
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		return model.Related[Post](user).WhereGt("votes", 100).OrDoesntHave("comments").Get(ctx) // want `OrDoesntHave can match rows of other parents, since it joins with or beside the key that model\.Related adds: put only the alternatives, with every Or method, in a WhereGroup, and leave the conditions that every row must meet outside it`
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		return model.Related[Post](user).Has("comments").OrHasWhere("comments", func(q *model.Builder[Comment]) *model.Builder[Comment] { // want `OrHasWhere can match rows of other parents, since it joins with or beside the key that model\.Related adds: put only the alternatives, with every Or method, in a WhereGroup, and leave the conditions that every row must meet outside it`
			return q.WhereEq("body", "Hello")
		}).Get(ctx)
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		return model.Related[Post](user).WhereGt("votes", 100).OrDoesntHaveWhere("comments", func(q *model.Builder[Comment]) *model.Builder[Comment] { // want `OrDoesntHaveWhere can match rows of other parents, since it joins with or beside the key that model\.Related adds: put only the alternatives, with every Or method, in a WhereGroup, and leave the conditions that every row must meet outside it`
			return q.WhereEq("body", "Nobody")
		}).Get(ctx)
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		return model.Related[Post](user).WhereGt("votes", 100).OrWhereRelation("comments", "body", "=", "Hello").Get(ctx) // want `OrWhereRelation can match rows of other parents, since it joins with or beside the key that model\.Related adds: put only the alternatives, with every Or method, in a WhereGroup, and leave the conditions that every row must meet outside it`
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		return model.Related[Post](user).WhereGt("votes", 100).OrWhereRelationEq("comments", "body", "Hello").Get(ctx) // want `OrWhereRelationEq can match rows of other parents, since it joins with or beside the key that model\.Related adds: put only the alternatives, with every Or method, in a WhereGroup, and leave the conditions that every row must meet outside it`
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		return model.Related[Post](user).WhereGt("votes", 100).OrWhereDoesntHaveRelation("comments", "body", "=", "Nobody").Get(ctx) // want `OrWhereDoesntHaveRelation can match rows of other parents, since it joins with or beside the key that model\.Related adds: put only the alternatives, with every Or method, in a WhereGroup, and leave the conditions that every row must meet outside it`
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		return model.Related[Post](user).WhereGt("votes", 100).OrWhereDoesntHaveRelationEq("comments", "body", "Nobody").Get(ctx) // want `OrWhereDoesntHaveRelationEq can match rows of other parents, since it joins with or beside the key that model\.Related adds: put only the alternatives, with every Or method, in a WhereGroup, and leave the conditions that every row must meet outside it`
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		return model.Related[Post](user).WhereGt("votes", 100).OrWhereGroup(func(q *model.Builder[Post]) *model.Builder[Post] { // want `OrWhereGroup can match rows of other parents, since it joins with or beside the key that model\.Related adds: put only the alternatives, with every Or method, in a WhereGroup, and leave the conditions that every row must meet outside it`
			return q.WhereEq("title", "Hello")
		}).Get(ctx)
	},
	// The parent is a field, or what a function gives.
	func(ctx context.Context, user *User) ([]Post, error) {
		owned := holder{*user}

		return model.Related[Post](&owned.user).WhereGt("votes", 100).OrWhereEq("title", "Hello").Get(ctx) // want `OrWhereEq can match rows of other parents, since it joins with or beside the key that model\.Related adds: put only the alternatives, with every Or method, in a WhereGroup, and leave the conditions that every row must meet outside it`
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		return model.Related[Post](same(user)).WhereGt("votes", 100).OrWhereEq("title", "Hello").Get(ctx) // want `OrWhereEq can match rows of other parents, since it joins with or beside the key that model\.Related adds: put only the alternatives, with every Or method, in a WhereGroup, and leave the conditions that every row must meet outside it`
	},
	// What comes between, and after, changes nothing. The first Or has the report.
	func(ctx context.Context, user *User) ([]Post, error) {
		return model.Related[Post](user).
			WhereIn("votes", []int64{1, 2}).
			Latest("id").
			Limit(10).
			OrWhereEq("title", "Hello"). // want `OrWhereEq can match rows of other parents, since it joins with or beside the key that model\.Related adds: put only the alternatives, with every Or method, in a WhereGroup, and leave the conditions that every row must meet outside it`
			OrWhereEq("title", "Other").
			WhereNotNull("title").
			Get(ctx)
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		return (*model.Builder[Post]).OrWhereEq(model.Related[Post](user).WhereGt("votes", 100), "title", "Hello").Get(ctx) // want `OrWhereEq can match rows of other parents, since it joins with or beside the key that model\.Related adds: put only the alternatives, with every Or method, in a WhereGroup, and leave the conditions that every row must meet outside it`
	},
	// A condition that the or passes over too: a post with few votes comes back.
	func(ctx context.Context, user *User) ([]Post, error) {
		return model.Related[Post](user).WhereGt("votes", 100).WhereEq("title", "Mine").OrWhereEq("title", "Hello").Get(ctx) // want `OrWhereEq can match rows of other parents, since it joins with or beside the key that model\.Related adds: put only the alternatives, with every Or method, in a WhereGroup, and leave the conditions that every row must meet outside it`
	},
	// What is chained after the or is about no key.
	func(ctx context.Context, user *User) ([]Post, error) {
		return model.Related[Post](user).
			WhereEq("title", "Mine").
			OrWhereEq("title", "Hello"). // want `OrWhereEq can match rows of other parents, since it joins with or beside the key that model\.Related adds: put only the alternatives, with every Or method, in a WhereGroup, and leave the conditions that every row must meet outside it`
			Has("comments").
			Join("users", "users.id", "=", "posts.user_id").
			OrderBy("user_id").
			Limit(5).
			Get(ctx)
	},
}

// Filtered are the fixes of a query for the posts with more than 100 votes: the filter
// stays outside the group.
var Filtered = []Case{
	func(ctx context.Context, user *User) ([]Post, error) {
		return model.Related[Post](user).
			WhereGt("votes", 100).
			WhereGroup(func(q *model.Builder[Post]) *model.Builder[Post] {
				return q.WhereEq("title", "Mine").OrWhereEq("title", "Hello")
			}).
			Get(ctx)
	},
}

// Overgrouped is no fix: with the filter in the group, the or passes over it.
var Overgrouped = []Case{
	func(ctx context.Context, user *User) ([]Post, error) {
		return model.Related[Post](user).
			WhereGroup(func(q *model.Builder[Post]) *model.Builder[Post] {
				return q.WhereGt("votes", 100).WhereEq("title", "Mine").OrWhereEq("title", "Hello")
			}).
			Get(ctx)
	},
}

// Grouped are the queries that are right: the or is inside a group, beside which the key
// stands, or the key is added again after it.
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
	// "key and a or b and key".
	func(ctx context.Context, user *User) ([]Post, error) {
		return model.Related[Post](user).WhereEq("title", "Mine").OrWhereEq("title", "Hello").WhereEq("user_id", user.ID).Get(ctx)
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		return model.Related[Post](user).WhereEq("title", "Mine").OrWhereEq("title", "Hello").WhereBelongsTo(user).Get(ctx)
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		return model.Related[Post](user).WhereEq("title", "Mine").OrWhereEq("title", "Hello").Scope(func(q *model.Builder[Post]) *model.Builder[Post] {
			return q.WhereEq("user_id", 1)
		}).Get(ctx)
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		return model.Related[Post](user).WhereEq("title", "Mine").OrWhereEq("title", "Hello").When(true, func(q *model.Builder[Post]) *model.Builder[Post] {
			return q.WhereEq("user_id", 1)
		}).Get(ctx)
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		return model.Related[Post](user).WhereEq("title", "Mine").OrWhereEq("title", "Hello").WhereRaw("user_id = ?", 1).Get(ctx)
	},
	// The join leaves only the user's rows.
	func(ctx context.Context, user *User) ([]Post, error) {
		return model.Related[Post](user).
			JoinOn("users", func(q *db.Query) *db.Query {
				return q.WhereColumn("users.id", "=", "posts.user_id").WhereEq("users.id", user.ID)
			}).
			WhereEq("title", "Mine").
			OrWhereEq("title", "Hello").
			Get(ctx)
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
	// These do reach other parents, in ways that the analyzer can't be certain of: it takes
	// no value but a constant, as a variable or a function may give the parent's.
	func(ctx context.Context, user *User) ([]Post, error) {
		return model.Related[Post](user).WhereGt("votes", 100).OrWhereGroup(func(q *model.Builder[Post]) *model.Builder[Post] {
			return q.WhereEq("title", strings.TrimSpace("Hello "))
		}).Get(ctx)
	},
	// A value in a variable that the parent has nothing to do with.
	func(ctx context.Context, user *User) ([]Post, error) {
		var none string
		term := "Hello"
		term = term + none

		return model.Related[Post](user).WhereGt("votes", 100).OrWhereEq("title", term).Get(ctx)
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		var title string
		if err := json.Unmarshal([]byte("\"Hello\""), &title); err != nil {
			return nil, err
		}

		return model.Related[Post](user).WhereGt("votes", 100).OrWhereEq("title", title).Get(ctx)
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		var titles []string
		if err := json.Unmarshal([]byte("[\"Hello\"]"), (&titles)); err != nil {
			return nil, err
		}
		sort.Strings(titles)

		return model.Related[Post](user).WhereGt("votes", 100).OrWhereEq("title", titles[0]).Get(ctx)
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		var title strings.Builder
		title.WriteString("Hel")
		fmt.Fprint(&title, "lo")

		return model.Related[Post](user).WhereGt("votes", 100).OrWhereEq("title", title.String()).Get(ctx)
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		title := new(string)
		*title = greeting()
		if title == nil {
			return nil, nil
		}

		return model.Related[Post](user).WhereGt("votes", 100).OrWhereEq("title", *title).Get(ctx)
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		titles := make([]string, 1)
		copy(titles, []string{"Hello"})
		closed := make(chan string, 1)
		closed <- titles[0]

		return model.Related[Post](user).WhereGt("votes", 100).OrWhereEq("title", <-closed).Get(ctx)
	},
	// The value comes from the parent by way of a struct, or an interface, that holds a pointer.
	func(ctx context.Context, user *User) ([]Post, error) {
		b := box{new(string)}
		b.set(user)

		return model.Related[Post](user).WhereGt("votes", 100).OrWhereEq("title", *b.title).Get(ctx)
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		b := box{new(string)}
		title := b.title
		*title = user.Name

		return model.Related[Post](user).WhereGt("votes", 100).OrWhereEq("title", *b.title).Get(ctx)
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		var title any = new(string)
		fillAny(title, user)

		return model.Related[Post](user).WhereGt("votes", 100).OrWhereEq("title", *title.(*string)).Get(ctx)
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		held := struct{ titles map[string]string }{map[string]string{}}
		same := held
		same.titles["mine"] = user.Name

		return model.Related[Post](user).WhereGt("votes", 100).OrWhereEq("title", held.titles["mine"]).Get(ctx)
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		var titles sync.Map
		titles.Store("mine", user.Name)
		title, _ := titles.Load("mine")

		return model.Related[Post](user).WhereGt("votes", 100).OrWhereEq("title", title).Get(ctx)
	},
	// Or of the elements of a slice or a map, which another variable shares.
	func(ctx context.Context, user *User) ([]Post, error) {
		titles := [][]string{{""}}
		for _, some := range titles {
			some[0] = user.Name
		}

		return model.Related[Post](user).WhereGt("votes", 100).OrWhereEq("title", titles[0][0]).Get(ctx)
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		posts := []*Post{{}}
		for _, post := range posts {
			post.Title = user.Name
		}

		return model.Related[Post](user).WhereGt("votes", 100).OrWhereEq("title", posts[0].Title).Get(ctx)
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		titles := map[string][]string{"mine": {""}}
		some := titles["mine"]
		some[0] = user.Name

		return model.Related[Post](user).WhereGt("votes", 100).OrWhereEq("title", titles["mine"][0]).Get(ctx)
	},
	// Or of the parameter of a function literal, with the query in it or not.
	func(ctx context.Context, user *User) ([]Post, error) {
		title := ""
		set := func(s string) { title = s }
		set(user.Name)

		return model.Related[Post](user).WhereGt("votes", 100).OrWhereEq("title", title).Get(ctx)
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		title := ""
		each(user, func(s string) { title = s })

		return model.Related[Post](user).WhereGt("votes", 100).OrWhereEq("title", title).Get(ctx)
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		title := ""
		_ = slices.ContainsFunc(strings.Fields(user.Name), func(s string) bool {
			title = s

			return true
		})

		return model.Related[Post](user).WhereGt("votes", 100).OrWhereEq("title", title).Get(ctx)
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		title := ""
		func(s string) { title = s }(user.Name)

		return model.Related[Post](user).WhereGt("votes", 100).OrWhereEq("title", title).Get(ctx)
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		return func(s string) ([]Post, error) {
			return model.Related[Post](user).WhereGt("votes", 100).OrWhereEq("title", s).Get(ctx)
		}(user.Name)
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		find := func(s string) ([]Post, error) {
			return model.Related[Post](user).WhereGt("votes", 100).OrWhereEq("title", s).Get(ctx)
		}

		return find(user.Name)
	},
	// Or of a type switch, an iterator, or a method expression.
	func(ctx context.Context, user *User) ([]Post, error) {
		var name any = user.Name
		switch title := name.(type) {
		case string:
			return model.Related[Post](user).WhereGt("votes", 100).OrWhereEq("title", title).Get(ctx)
		}

		return nil, nil
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		title := ""
		for title = range names(user) {
			break
		}

		return model.Related[Post](user).WhereGt("votes", 100).OrWhereEq("title", title).Get(ctx)
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		var title kept[string]
		(*kept[string]).set(&title, user.Name)

		return model.Related[Post](user).WhereGt("votes", 100).OrWhereEq("title", kept[string].get(title)).Get(ctx)
	},
	// Or of a parameter that a caller gives it, by a pointer or a field that another method sets.
	func(ctx context.Context, user *User) ([]Post, error) {
		return titledBy(ctx, user, &user.Name)
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		var s search
		s.load(user)

		return s.run(ctx, user)
	},
	// A group that adds nothing, or that isn't one chain on its query.
	func(ctx context.Context, user *User) ([]Post, error) {
		return model.Related[Post](user).WhereGt("votes", 100).OrWhereGroup(func(q *model.Builder[Post]) *model.Builder[Post] { return q }).Get(ctx)
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		return model.Related[Post](user).WhereGt("votes", 100).OrWhereGroup(func(q *model.Builder[Post]) *model.Builder[Post] {
			q = titled(q)

			return q.WhereEq("title", "Hello")
		}).Get(ctx)
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		return model.Related[Post](user).WhereGt("votes", 100).OrWhereGroup(func(q *model.Builder[Post]) *model.Builder[Post] { panic("no posts") }).Get(ctx)
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		return model.Related[Post](user).WhereGt("votes", 100).OrWhereGroup(func(q *model.Builder[Post]) (same *model.Builder[Post]) { return }).Get(ctx)
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		other := model.Query[Post]()

		return model.Related[Post](user).WhereGt("votes", 100).OrWhereGroup(func(*model.Builder[Post]) *model.Builder[Post] { return other.WhereEq("title", "Hello") }).Get(ctx)
	},
	// A constant whose name says that it is an ID.
	func(ctx context.Context, user *User) ([]Post, error) {
		const leadID = 2

		return model.Related[Post](user).WhereGt("votes", 100).OrWhereEq("lead", leadID).Get(ctx)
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
	// The value comes from the parent by way of a pointer to it.
	func(ctx context.Context, user *User) ([]Post, error) {
		var pattern string
		name, p := user.Name, &pattern
		*p = "%" + name + "%"

		return model.Related[Post](user).WhereGt("votes", 100).OrWhereLike("title", pattern, false).Get(ctx)
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		var title string
		fill(&title, user)

		return model.Related[Post](user).WhereGt("votes", 100).OrWhereEq("title", title).Get(ctx)
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		title := new(string)
		fill(title, user)

		return model.Related[Post](user).WhereGt("votes", 100).OrWhereEq("title", *title).Get(ctx)
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		title := new(string)
		same := title
		*same = user.Name

		return model.Related[Post](user).WhereGt("votes", 100).OrWhereEq("title", *title).Get(ctx)
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		var post Post
		title := &post.Title
		*title = user.Name

		return model.Related[Post](user).WhereGt("votes", 100).OrWhereEq("title", post.Title).Get(ctx)
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		var title string
		set := func(to *string) { *to = user.Name }
		set(&title)

		return model.Related[Post](user).WhereGt("votes", 100).OrWhereEq("title", title).Get(ctx)
	},
	// Or of a slice, a map, or an array that it is in.
	func(ctx context.Context, user *User) ([]Post, error) {
		titles := []string{""}
		others := titles[:]
		others[0] = user.Name

		return model.Related[Post](user).WhereGt("votes", 100).OrWhereEq("title", titles[0]).Get(ctx)
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		titles := map[string]string{}
		named(titles, user)

		return model.Related[Post](user).WhereGt("votes", 100).OrWhereEq("title", titles["mine"]).Get(ctx)
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		var titles [1]string
		others := titles[:]
		others[0] = user.Name

		return model.Related[Post](user).WhereGt("votes", 100).OrWhereEq("title", titles[0]).Get(ctx)
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		titles := []string{""}
		copy(titles, []string{user.Name})

		return model.Related[Post](user).WhereGt("votes", 100).OrWhereEq("title", titles[0]).Get(ctx)
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		titles := make(chan string, 1)
		others := titles
		others <- user.Name

		return model.Related[Post](user).WhereGt("votes", 100).OrWhereEq("title", <-titles).Get(ctx)
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		titles := []string{""}
		others := words(titles)
		others.add(user)

		return model.Related[Post](user).WhereGt("votes", 100).OrWhereEq("title", titles[0]).Get(ctx)
	},
	// Or of a method, or a function of another package, that is given it.
	func(ctx context.Context, user *User) ([]Post, error) {
		var words words = make([]string, 1)
		words.add(user)

		return model.Related[Post](user).WhereGt("votes", 100).OrWhereEq("title", words[0]).Get(ctx)
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		var title strings.Builder
		title.WriteString(user.Name)

		return model.Related[Post](user).WhereGt("votes", 100).OrWhereEq("title", title.String()).Get(ctx)
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		title := &strings.Builder{}
		fmt.Fprintf(title, "%s", user.Name)

		return model.Related[Post](user).WhereGt("votes", 100).OrWhereEq("title", title.String()).Get(ctx)
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		var title string
		if _, err := fmt.Sscan(user.Name, &title); err != nil {
			return nil, err
		}

		return model.Related[Post](user).WhereGt("votes", 100).OrWhereEq("title", title).Get(ctx)
	},
	// A method of the slice's own type may change it.
	func(ctx context.Context, user *User) ([]Post, error) {
		words := words{"Hello"}

		return model.Related[Post](user).WhereGt("votes", 100).OrWhereEq("title", words.first()).Get(ctx)
	},
	// A function of the package gives it, or is given it.
	func(ctx context.Context, user *User) ([]Post, error) {
		return model.Related[Post](user).WhereGt("votes", 100).OrWhereEq("title", current(ctx)).Get(ctx)
	},
	func(ctx context.Context, user *User) ([]Post, error) { return titledAs(ctx, user, user.Name) },
	func(ctx context.Context, user *User) ([]Post, error) { return search{user.Name}.run(ctx, user) },
	func(ctx context.Context, user *User) ([]Post, error) { return titledAs(namesOf(ctx, user)) },
	// The parent comes through a map, so only its type tells that the value is its own.
	func(ctx context.Context, user *User) ([]Post, error) {
		parents := map[int]*User{0: user}
		owner := parents[0]

		return model.Related[Post](owner).WhereGt("votes", 100).OrWhereRaw("title = ?", user.Name).Get(ctx)
	},
	// A user under another name than an _id's.
	func(ctx context.Context, user *User) ([]Post, error) {
		return model.Related[Post](user).WhereEq("votes", 1).OrWhereEq("assigned_to", 7).Get(ctx)
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		return model.Related[Post](user).WhereEq("votes", 1).OrWhereEq("created_by", 7).Get(ctx)
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		return model.Related[Post](user).WhereEq("votes", 1).OrWhereEq("owner", 7).Get(ctx)
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		return model.Related[Post](user).WhereEq("votes", 1).OrWhereEq("reviewerId", 7).Get(ctx)
	},
	// The value is an ID, whatever its column is called.
	func(ctx context.Context, user *User) ([]Post, error) {
		teamIDs := []int{1, 2}

		return model.Related[Post](user).WhereEq("votes", 1).OrWhereRaw("lead in (?)", db.In(teamIDs)).Get(ctx)
	},
	// A later condition of the chain names a key, or isn't written here.
	func(ctx context.Context, user *User) ([]Post, error) {
		return model.Related[Post](user).WhereEq("votes", 1).OrWhereEq("title", "Hello").OrWhereEq("team_id", 7).Get(ctx)
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		return model.Related[Post](user).WhereEq("votes", 1).OrWhereEq("title", "Hello").Scope(titled).Get(ctx)
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		return model.Related[Post](user).WhereEq("votes", 1).OrWhereEq("title", "Hello").WhereEq(column, "Hello").Get(ctx)
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		return model.Related[Post](user).GroupBy("posts.id").HavingRaw("max(user_id) = 1").WhereEq("votes", 1).OrWhereEq("title", "Hello").Get(ctx)
	},
	// The query is given to code that may add a condition.
	func(ctx context.Context, user *User) ([]Post, error) {
		q := model.Related[Post](user).WhereEq("votes", 1).OrWhereEq("title", "Hello")

		return q.WhereEq("user_id", user.ID).Get(ctx)
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		return titled(model.Related[Post](user).WhereEq("votes", 1).OrWhereEq("title", "Hello")).Get(ctx)
	},
	func(ctx context.Context, user *User) ([]Post, error) {
		_, err := model.Related[Post](user).WhereEq("votes", 1).OrWhereEq("title", "Hello").Select("id").WhereEq("user_id", user.ID).Count(ctx)

		return nil, err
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
