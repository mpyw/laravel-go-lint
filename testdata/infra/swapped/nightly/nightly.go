// Package nightly replaces a connection through another package.
package nightly

import (
	"context"

	"example.com/app/infra/swapped"
)

// Run swaps the connection called views.
func Run(ctx context.Context) { swapped.Swap(ctx) }
