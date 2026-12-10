package oracle_test

import (
	"context"

	"example.com/app/model/column"
	fixcolumn "example.com/app/model/fix/column"
	fixrelation "example.com/app/model/fix/relation"
	"example.com/app/model/relation"
)

// modelArea is the cases of go.laravel.com/model's calls. Its tags have a
// test of their own, in model_tag_test.go.
var modelArea = area{
	groups: map[string][]func(){
		"relation.Names":      relation.Names,
		"relation.Related":    relation.Related,
		"relation.Kinds":      relation.Kinds,
		"relation.Aggregates": relation.Aggregates,
		"column.Columns":      column.Columns,
		"column.Writes":       column.Writes,
		"column.Rules":        column.Rules,
		"column.Models":       column.Models,
		"fix/relation.Names":  fixrelation.Names,
		"fix/column.Columns":  fixcolumn.Columns,
	},
	use: func(ctx context.Context) {
		relation.Use(ctx)
		column.Use(ctx)
	},
	outcome: panicOutcome,
}
