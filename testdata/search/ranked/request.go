package ranked

import (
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
	func(r *web.Request) error {
		_, err := search.Query[models.Post](r.URL.Query().Get("q")).Semantic().Get(r) // want "a semantic search of `models.Post` compares the meaning of its terms, so it needs terms; run a text search when the terms are empty(?<hint> \\(a request may leave out r\\.URL\\.Query\\(\\)\\.Get\\(\"q\"\\): call Semantic only when it isn't blank\\))$"
		return err
	},

	// These are right.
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
