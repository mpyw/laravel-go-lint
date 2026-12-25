// Package pages has a lang directory with a file that the framework refuses.
package pages

import (
	"context"

	"go.laravel.com/lang"
)

// Greet writes a text whose translations can't be read.
func Greet(ctx context.Context) string {
	return lang.Get(ctx, "Welcome, :name!", "user", "Ann")
}
