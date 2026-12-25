// Package deep calls a PreferredLocale method for the package above it.
package deep

import (
	"context"

	"go.laravel.com/lang"

	"example.com/app/event/locale/users"
)

// Localize gives a context in the language of user.
func Localize(ctx context.Context, user users.Deep) context.Context {
	return lang.WithLocale(ctx, string(user.PreferredLocale()))
}
