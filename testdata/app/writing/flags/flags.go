// Package flags holds a flag of another package.
package flags

import (
	"context"

	"go.laravel.com"
	"go.laravel.com/feature"
)

// Search is a flag that every request shares.
var Search = feature.Define("search", func(context.Context, feature.Global) (bool, error) { return false, nil })

// App is an application that every package shares.
var App *laravel.App

// Name is the flag's. A selector here makes go/types expand the type of Search before the
// packages that import it are checked. Otherwise package writing and its test do so at once,
// a data race of Go 1.27 for which the test of sharedwrite fails with -race.
var Name = Search.Name()
