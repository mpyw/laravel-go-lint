package oracle_test

import (
	"context"
	"strings"

	"example.com/app/factory/column"
	"example.com/app/factory/faker"
	"example.com/app/factory/relation"
)

// factoryArea is the cases of go.laravel.com/factory's methods that pass
// a relationship name to model functions, or take a model that exists, and of
// a faker's methods.
var factoryArea = area{
	groups: map[string][]func(){
		"factory/relation.For":     relation.For,
		"factory/relation.Turned":  relation.Turned,
		"factory/relation.Unclear": relation.Unclear,
		"factory/relation.Has":     relation.Has,
		"factory/relation.HasWith": relation.HasWith,
		"factory/relation.Attach":  relation.Attach,
		"factory/relation.Stored":  relation.Stored,
		"factory/column.Models":    column.Models,
		"factory/faker.Calls":      faker.Calls,
		"factory/faker.Silent":     faker.Silent,
	},
	use: func(ctx context.Context) {
		relation.Use(ctx)
		column.Use(ctx)
	},
	// A factory method panics in its own words, or in the model's.
	outcome: func(run func()) (string, bool) {
		got, own := panicOutcome(run)
		if rest, ok := strings.CutPrefix(got, "factory: "); ok {
			return rest, true
		}

		return got, own
	},
}
