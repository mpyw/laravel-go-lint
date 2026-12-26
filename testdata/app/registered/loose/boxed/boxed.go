// Package boxed builds services of an instance of a type parameter.
package boxed

import (
	"context"

	"go.laravel.com"
	"go.laravel.com/config"
)

// Box is generic.
type Box[T any] struct{ Value T }

// Keep builds a pointer to a pointer, and asks for a pointer, of a type that depends on the
// caller.
func Keep[T any](ctx context.Context) any {
	laravel.ServicesOf[*Box[T]](ctx)

	return laravel.BuildServices(func(*config.Env, *laravel.App) **Box[T] { return nil })
}
