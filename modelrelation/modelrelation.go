// Package modelrelation defines an analyzer that reports relationship names
// that calls into go.laravel.com/model pass and the framework would panic
// on: a name the model has no relationship by, a path past a morph_to
// relationship, a kind the call can't take, a model type that isn't the
// relationship's, and an aggregate without the field it fills. It also
// reports a parent given to go.laravel.com/factory's For or Recycle that
// can't be a model that exists.
package modelrelation

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/model/check"
	"github.com/mpyw/laravel-go-lint/internal/model/tables"
)

// Analyzer reports relationship names that the framework would panic on.
var Analyzer = &analysis.Analyzer{
	Name:     "modelrelation",
	Doc:      "report relationship names passed to go.laravel.com/model that it would panic on",
	URL:      "https://mpyw.github.io/laravel-go-lint/latest/models/#modelrelation",
	Requires: []*analysis.Analyzer{inspect.Analyzer, tables.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		check.Run(pass, check.Relations)
		return nil, nil
	},
}
