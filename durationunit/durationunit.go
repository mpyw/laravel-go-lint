// Package durationunit defines an analyzer that reports a duration without a unit, such as
// the 60 of cache.Put(ctx, key, value, 60), which is 60 nanoseconds.
package durationunit

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/infra/duration"
)

// Analyzer reports the durations without a unit that the framework is given.
var Analyzer = &analysis.Analyzer{
	Name:     "durationunit",
	Doc:      "report a number without a unit that the framework takes as a time.Duration, such as cache.Put(ctx, key, value, 60), which is 60 nanoseconds",
	URL:      "https://mpyw.github.io/laravel-go-lint/latest/dates/#durationunit",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		duration.Run(pass)

		return nil, nil
	},
}
