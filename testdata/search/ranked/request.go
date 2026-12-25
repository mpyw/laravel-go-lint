package ranked

import (
	"context"
	"errors"

	"go.laravel.com/search"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"example.com/app/search/models"
)

// A Filter is what a request asks for.
type Filter struct {
	Q    string `json:"q"`
	Tag  string `json:"tag"`
	Page int    `json:"page"`
}

// A Strict has to have its terms.
type Strict struct {
	Q string `json:"q"`
}

// Rules asks for the terms.
func (s *Strict) Rules() validation.Rules {
	return validation.For(s, rule.Field(&s.Q, rule.Required))
}

// A Guarded refuses a request without its terms.
type Guarded struct {
	Q string `json:"q"`
}

// Authorize asks for the terms.
func (Guarded) Authorize(r *web.Request) error { return requireTerms(r) }

func requireTerms(r *web.Request) error {
	if r.URL.Query().Get("q") == "" {
		return errors.New("no terms")
	}
	return nil
}

// Requests are the searches of a request without a query string. Each fails that has
// a report.
var Requests = []func(r *web.Request) error{
	func(r *web.Request) error {
		params, err := r.Query[Filter]()
		if err != nil {
			return err
		}
		_ = params.Page
		_, err = search.Query[models.Post](params.Q).Semantic().Get(r) // want "a semantic search of `models.Post` compares the meaning of its terms, so it needs terms; run a text search when the terms are empty(?<hint> \\(a request may leave out params\\.Q: call Semantic only when it isn't blank\\))$"
		return err
	},
	func(r *web.Request) error {
		params, err := r.Query[Filter]()
		if err != nil {
			return err
		}
		terms := params.Q
		q := search.Query[models.Post](terms).Weights(1, 2).Hybrid().MinSimilarity(0.5) // want "a hybrid search of `models.Post` compares the meaning of its terms, so it needs terms; run a text search when the terms are empty(?<hint> \\(a request may leave out terms: call Weights, Hybrid and MinSimilarity only when it isn't blank\\))$"
		if params.Page > 0 {
			_, err = q.Paginate(r, r.Page(params.Page))
			return err
		}
		_, err = q.Get(r)
		return err
	},
	// The look after the search comes too late, in a function too.
	func(r *web.Request) error {
		params, err := r.Query[Filter]()
		if err != nil {
			return err
		}
		return func() error {
			_, err := search.Query[models.Post](params.Q).Semantic().Get(r) // want "a semantic search of `models.Post` compares the meaning of its terms, so it needs terms; run a text search when the terms are empty(?<hint> \\(a request may leave out params\\.Q: call Semantic only when it isn't blank\\))$"
			if params.Q == "" {
				return err
			}
			return err
		}()
	},
	func(r *web.Request) error {
		_, err := search.Query[models.Post](r.URL.Query().Get("q")).Semantic().Get(r) // want "a semantic search of `models.Post` compares the meaning of its terms, so it needs terms; run a text search when the terms are empty(?<hint> \\(a request may leave out r\\.URL\\.Query\\(\\)\\.Get\\(\"q\"\\): call Semantic only when it isn't blank\\))$"
		return err
	},

	// These are right. One looks at the terms after search.Query, before the search runs.
	func(r *web.Request) error {
		params, err := r.Query[Filter]()
		if err != nil {
			return err
		}
		q := search.Query[models.Post](params.Q).Semantic()
		if params.Q == "" {
			return nil
		}
		_, err = q.Get(r)
		return err
	},
	func(r *web.Request) error {
		params, err := r.Query[Filter]()
		if err != nil {
			return err
		}
		ranked := search.Query[models.Post](params.Q).Hybrid().Weights(1, 2)
		latest := search.Query[models.Post]("").OrderBy("slug")
		if params.Q != "" {
			_, err = ranked.Get(r)
			return err
		}
		_, err = latest.Get(r)
		return err
	},
	func(r *web.Request) error {
		terms := r.URL.Query().Get("q")
		q := search.Query[models.Post](terms).Semantic()
		if terms == "" {
			return nil
		}
		_, err := q.Get(r)
		return err
	},
	// The function runs after the look.
	func(r *web.Request) error {
		params, err := r.Query[Filter]()
		if err != nil {
			return err
		}
		find := func(ctx context.Context) error {
			_, err := search.Query[models.Post](params.Q).Semantic().Get(ctx)
			return err
		}
		if params.Q == "" {
			return nil
		}
		return find(r)
	},
	// Another field may say that there are terms.
	func(r *web.Request) error {
		params, err := r.Query[Filter]()
		if err != nil {
			return err
		}
		_, err = search.Query[models.Post](params.Q).When(params.Tag == "terms", (*search.Builder[models.Post]).Semantic).Get(r)
		return err
	},
	// The request has been looked at, and a copy of it gives the terms.
	func(r *web.Request) error {
		if !r.URL.Query().Has("q") {
			return nil
		}
		req := r
		_, err := search.Query[models.Post](req.URL.Query().Get("q")).Semantic().Get(r)
		return err
	},
	func(r *web.Request) error {
		if !r.URL.Query().Has("q") {
			return nil
		}
		req := r
		params, err := req.Query[Filter]()
		if err != nil {
			return err
		}
		_, err = search.Query[models.Post](params.Q).Semantic().Get(r)
		return err
	},
	// The request has been looked at.
	func(r *web.Request) error {
		if !r.URL.Query().Has("q") {
			return nil
		}
		params, err := r.Query[Filter]()
		if err != nil {
			return err
		}
		_, err = search.Query[models.Post](params.Q).Semantic().Get(r)
		return err
	},
	func(r *web.Request) error {
		if requireTerms(r) != nil {
			return nil
		}
		params, err := r.Query[Filter]()
		if err != nil {
			return err
		}
		_, err = search.Query[models.Post](params.Q).Semantic().Get(r)
		return err
	},
	func(r *web.Request) error {
		params, err := r.Query[Guarded]()
		if err != nil {
			return nil
		}
		_, err = search.Query[models.Post](params.Q).Semantic().Get(r)
		return err
	},
	func(r *web.Request) error {
		params, err := r.Query[Filter]()
		if err != nil {
			return err
		}
		_, err = search.Query[models.Post](params.Q).When(params.Q != "", (*search.Builder[models.Post]).Semantic).Get(r)
		return err
	},
	func(r *web.Request) error {
		params, err := r.Query[Filter]()
		if err != nil {
			return err
		}
		if params.Q == "" {
			return nil
		}
		_, err = search.Query[models.Post](params.Q).Semantic().Get(r)
		return err
	},
	func(r *web.Request) error {
		terms := r.URL.Query().Get("q")
		if terms == "" {
			return nil
		}
		_, err := search.Query[models.Post](terms).Semantic().Get(r)
		return err
	},
	func(r *web.Request) error {
		terms := r.URL.Query().Get("q")
		if terms == "" {
			terms = "go"
		}
		_, err := search.Query[models.Post](terms).Semantic().Get(r)
		return err
	},
	func(r *web.Request) error {
		if !r.URL.Query().Has("q") {
			return nil
		}
		_, err := search.Query[models.Post](r.URL.Query().Get("q")).Semantic().Get(r)
		return err
	},
	func(r *web.Request) error {
		params, err := r.Query[Filter]()
		if err != nil {
			return err
		}
		_, err = search.Query[models.Post](params.Q).Get(r)
		return err
	},
	func(r *web.Request) error {
		params, err := r.Query[Strict]()
		if err != nil {
			return nil
		}
		_, err = search.Query[models.Post](params.Q).Semantic().Get(r)
		return err
	},
}
