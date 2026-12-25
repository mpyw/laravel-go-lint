package limited

import (
	"context"

	"go.laravel.com/pagination"
	"go.laravel.com/search"

	"example.com/app/search/models"
)

// builder has the methods of the framework's.
type builder struct {
	*search.Builder[models.Post]
}

// all is a search that another file may change.
var all = search.Query[models.Post]("go").Limit(10)

// give returns the arguments of a method.
func give() (bool, func(*search.Builder[models.Post]) *search.Builder[models.Post]) {
	return true, nil
}

// page returns the arguments of Paginate.
func page() (context.Context, pagination.Page) { return context.Background(), pagination.Page{} }

// both returns a search, and whether it is one.
func both() (*search.Builder[models.Post], bool) {
	return search.Query[models.Post]("go").Limit(10), true
}

// Unsure are searches that have no report.
func Unsure(ctx context.Context, given *search.Builder[models.Post], on bool, apply func(*search.Builder[models.Post]) *search.Builder[models.Post]) {
	first := pagination.Page{Number: 1, Size: 15}
	// The framework refuses the limit.
	search.Query[models.Post]("go").Limit(0).Paginate(ctx, first)
	// The search isn't known.
	given.Limit(10).Paginate(ctx, first)
	all.Paginate(ctx, first)
	builder{given}.Limit(10).Paginate(ctx, first)
	q := search.Query[models.Post]("go").Limit(10)
	q = q.WhereEq("user_id", 1)
	q.Paginate(ctx, first)
	var none *search.Builder[models.Post]
	none.Limit(10).Paginate(ctx, first)
	a, _ := both()
	a.Paginate(page())
	// What When adds isn't known.
	other := search.Query[models.Post]("go")
	for _, fn := range []func(*search.Builder[models.Post]) *search.Builder[models.Post]{
		func(*search.Builder[models.Post]) *search.Builder[models.Post] { return other.Limit(10) },
		func(q *search.Builder[models.Post]) *search.Builder[models.Post] { return q },
	} {
		search.Query[models.Post]("go").Limit(10).When(on, fn).Paginate(ctx, first)
	}
	search.Query[models.Post]("go").Limit(10).When(on, apply).Paginate(ctx, first)
	search.Query[models.Post]("go").Limit(10).When(on, func(_ *search.Builder[models.Post]) *search.Builder[models.Post] {
		return search.Query[models.Post]("laravel")
	}).Paginate(ctx, first)
	search.Query[models.Post]("go").Limit(10).When(give()).Paginate(ctx, first)
	search.Query[models.Post]("go").Limit(10).When(true, (*search.Builder[models.Post]).Semantic).Paginate(ctx, first)
	search.Query[models.Post]("go").Limit(10).When(on, pick{}.with).Paginate(ctx, first)
	search.Query[models.Post]("go").Limit(10).When(on, func(*search.Builder[models.Post]) *search.Builder[models.Post] {
		return other
	}).Paginate(ctx, first)
	search.Query[models.Post]("go").Limit(10).When(on, func(q *search.Builder[models.Post]) *search.Builder[models.Post] {
		q = q.Latest()
		return q
	}).Paginate(ctx, first)
	search.Query[models.Post]("go").Limit(10).When(on, func(q *search.Builder[models.Post]) *search.Builder[models.Post] {
		panic(q)
	}).Paginate(ctx, first)
	search.Query[models.Post]("go").Limit(10).When(on, func(q *search.Builder[models.Post]) (r *search.Builder[models.Post]) {
		return
	}).Paginate(ctx, first)
	search.Query[models.Post]("go").Limit(10).When(on, func(q *search.Builder[models.Post]) *search.Builder[models.Post] {
		return q.When(on, apply)
	}).Paginate(ctx, first)
}

type pick struct{}

func (pick) with(q *search.Builder[models.Post]) *search.Builder[models.Post] { return q }
