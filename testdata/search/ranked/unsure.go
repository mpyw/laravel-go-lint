package ranked

import (
	"context"
	"net/http"
	"net/url"

	"go.laravel.com/search"
	"go.laravel.com/web"

	"example.com/app/search/models"
)

// first is the request's first terms.
func first(url.Values) string { return "go" }

// A Values has the methods of another.
type Values struct{ url.Values }

// normalize fills a filter.
func normalize(f *Filter) { f.Q = "go" }

// filled changes the filter that it is a method of.
func (f *Filter) filled() bool {
	f.Q = "go"
	return true
}

// checked refuses a request without terms.
func checked(*http.Request) bool { return true }

// A loader gives a filter with terms.
type loader struct{}

func (loader) load[T any]() (t T, err error) { return t, nil }

// Unsure are searches that have no report.
func Unsure(ctx context.Context, on, off bool, column, terms string, values url.Values) {
	type builder = search.Builder[models.Post]
	// A condition may not go with another.
	search.Query[models.Post]("go").When(on, (*builder).Semantic).When(off, func(q *builder) *builder { return q.MinSimilarity(0.5) }).Get(ctx)
	search.Query[models.Post]("go").When(on, (*builder).Semantic).When(off, func(q *builder) *builder { return q.Weights(1, 2) }).Get(ctx)
	search.Query[models.Post]("go").Semantic().When(on, (*builder).Hybrid).Weights(1, 2).Get(ctx)
	search.Query[models.Post]("go").Semantic().When(on, (*builder).Hybrid).Latest().Get(ctx)
	search.Query[models.Post]("").Semantic().When(on, (*builder).Hybrid).Get(ctx)
	q := search.Query[models.Post]("go")
	if on {
		q = q.Semantic()
	}
	q.MinSimilarity(0.5).Get(ctx)
	// The column isn't known, or Latest panics.
	search.Query[models.Post]("go").Semantic().OrderBy(column).Get(ctx)
	search.Query[models.Post]("go").Semantic().Latest("slug", "id").Get(ctx)
	// The boot fails on the model's tags, or no search finds it.
	search.Query[models.Draft]("go").Weights(1, 2).Get(ctx)
	search.Query[*models.Post]("go").Weights(1, 2).Get(ctx)
	// The terms aren't known.
	search.Query[models.Post](terms).Semantic().Get(ctx)
	search.Query[models.Post](values.Get("q")).Semantic().Get(ctx)
	search.Query[models.Post](first(values)).Semantic().Get(ctx)
	search.Query[models.Post](Values{values}.Get("q")).Semantic().Get(ctx)
	search.Query[models.Post]((url.Values).Get(values, "q")).Semantic().Get(ctx)
	search.Query[models.Post](Filter{Q: "go"}.Q).Semantic().Get(ctx)
	search.Query[models.Post]("go" + column).Semantic().Get(ctx)
}

// loads searches for terms that another method than web.Request's Query gives.
func loads(ctx context.Context, from loader) {
	loaded, _ := from.load[Filter]()
	search.Query[models.Post](loaded.Q).Semantic().Get(ctx)
}

var _ = loads

// generic searches a model that isn't known.
func generic[T any](ctx context.Context) ([]T, error) {
	return search.Query[T]("go").Weights(1, 2).Get(ctx)
}

var _ = generic[models.Post]

// Handlers read their terms in ways that have no report.
var Handlers = []func(r *web.Request, u *url.URL, all []*http.Request){
	func(r *web.Request, u *url.URL, all []*http.Request) {
		search.Query[models.Post](u.Query().Get("q")).Semantic().Get(r)
		search.Query[models.Post]((r.URL.Query)().Get("q")).Semantic().Get(r)
		search.Query[models.Post](all[0].URL.Query().Get("q")).Semantic().Get(r)
		search.Query[models.Post](first(r.URL.Query())).Semantic().Get(r)
	},
	func(r *web.Request, _ *url.URL, _ []*http.Request) {
		if checked(r.Request) {
			search.Query[models.Post](r.URL.Query().Get("q")).Semantic().Get(r)
		}
	},
	func(r *web.Request, _ *url.URL, _ []*http.Request) {
		params, _ := r.Query[Filter]()
		normalize(&params)
		search.Query[models.Post](params.Q).Semantic().Get(r)
	},
	func(r *web.Request, _ *url.URL, _ []*http.Request) {
		params, _ := r.Query[Filter]()
		if params.filled() {
			search.Query[models.Post](params.Q).Semantic().Get(r)
		}
	},
	func(r *web.Request, _ *url.URL, _ []*http.Request) {
		params := Filter{Q: "go"}
		r.QueryInto(&params)
		search.Query[models.Post](params.Q).Semantic().Get(r)
	},
	func(r *web.Request, _ *url.URL, _ []*http.Request) {
		read, _ := (r.Query[Filter])()
		search.Query[models.Post](read.Q).Semantic().Get(r)
		again, _ := (*web.Request).Query[Filter](r)
		search.Query[models.Post](again.Q).Semantic().Get(r)
		params, err := r.Query[Filter]()
		search.Query[models.Post](err.Error() + params.Tag).Semantic().Get(r)
		filters := []Filter{params}
		search.Query[models.Post](filters[0].Q).Semantic().Get(r)
	},
}
