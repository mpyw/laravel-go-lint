// Package sharedwrite defines an analyzer that reports writes, made while a request is
// served, to what every request shares: the Config of config.From, and a feature flag
// that a package variable holds, through Before and ForGuests. The write
// changes what the other requests see. It reports too a value of the cache that is made
// of who the visitor is, and stored under a key that is a constant, so that every visitor
// gets the first one's. The framework says nothing, so the reports are in words of ours.
package sharedwrite

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/app/shared"
)

// Analyzer reports writes of a request to what every request shares.
var Analyzer = &analysis.Analyzer{
	Name:     "sharedwrite",
	Doc:      "report writes that a request makes to what every request shares: an assignment into config.From(r), such as config.From(r).App.Debug = true, a feature flag's Before or ForGuests, and a cache.Remember or cache.Flexible under a constant key whose function returns what it reads of the user or the session",
	URL:      "https://mpyw.github.io/laravel-go-lint/latest/config/#sharedwrite",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		shared.Run(pass)
		shared.Cached(pass)

		return nil, nil
	},
}
