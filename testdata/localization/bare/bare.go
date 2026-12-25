// Package bare has no lang directory, so its translations can't be read.
package bare

import (
	"context"

	"go.laravel.com/lang"
)

// Greet writes a text whose translations may read user.
func Greet(ctx context.Context) string {
	return lang.Get(ctx, "Welcome, :name!", "user", "Ann")
}
