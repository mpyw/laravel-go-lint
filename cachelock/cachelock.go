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
	Doc:      "report a cache lock that keeps nobody out, since its lifetime has no unit or the result of Acquire is dropped, and a Release that never frees the lock",
	URL:      "https://mpyw.github.io/laravel-go-lint/infra/#cachelock",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		lock.Run(pass)

		return nil, nil
	},
}
