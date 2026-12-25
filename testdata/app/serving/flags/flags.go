// Package flags holds a flag of another package.
package flags

import (
	"context"

	"go.laravel.com/feature"
)

// Search is a flag that every request shares.
var Search = feature.Define("search", func(context.Context, feature.Global) (bool, error) { return false, nil })
