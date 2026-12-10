package oracle_test

import (
	"context"

	"example.com/app/factory/column"
	"example.com/app/factory/relation"
)

// factoryArea is the cases of go.laravel.com/factory's methods that pass
// a relationship name to model functions.
var factoryArea = area{
	groups: map[string][]func(){
		"factory/relation.For":     relation.For,
		"factory/relation.Has":     relation.Has,
		"factory/relation.HasWith": relation.HasWith,
		"factory/relation.Attach":  relation.Attach,
		"factory/column.Models":    column.Models,
	},
	use: func(ctx context.Context) {
		relation.Use(ctx)
		column.Use(ctx)
	},
	outcome: panicOutcome,
}
