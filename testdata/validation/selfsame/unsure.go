package selfsame

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type upload struct {
	Photo *web.Upload                       `json:"photo"`
	Shots []*web.Upload                     `json:"shots"`
	Pair  [2]*web.Upload                    `json:"pair"`
	Late  validation.Sometimes[*web.Upload] `json:"late"`
	Extra any                               `json:"extra"`
	Text  string                            `json:"text"`
}

// Unsure are the comparisons of a field with itself that the analyzer won't
// report: two readings of an upload may differ, a rule of sizes on an interface
// or a bool may fail, and the rules of dates that take an equal one read text.
func Unsure(r *web.Request) {
	var f upload
	r.ValidateInto(&f,
		rule.Field(&f.Shots, rule.Same(&f.Shots)),
		rule.Field(&f.Pair, rule.Same(&f.Pair)),
		rule.Field(&f.Late, rule.Different(&f.Late)),
		rule.Field(&f.Photo, rule.Same(&f.Photo), rule.Different(&f.Photo)),
		rule.Field(&f.Extra, rule.GTE(&f.Extra)),
		rule.Field(&f.Text, rule.DateEquals(&f.Text), rule.AfterOrEqual(&f.Text)))
}
