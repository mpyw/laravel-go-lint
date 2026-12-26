// Package cachelock defines an analyzer that reports the locks of go.laravel.com/cache
// that keep nobody out, or that are never released.
package cachelock

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/infra/lock"
)

// Analyzer reports the locks that don't lock, and those that stay locked.
var Analyzer = &analysis.Analyzer{
	Name:     "cachelock",
	Doc:      "report work that runs without its cache lock, since the result of Acquire is dropped, and a Release that never frees the lock",
	URL:      "https://mpyw.github.io/laravel-go-lint/latest/cache/#cachelock",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		lock.Run(pass)

		return nil, nil
	},
}
