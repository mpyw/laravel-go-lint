// Package local has two types of one name, each of a function.
package local

import (
	"context"

	"go.laravel.com"
	"go.laravel.com/config"
)

// Build builds a pointer to a pointer to its own type.
func Build() any {
	type services struct{ Size int }

	return laravel.BuildServices(func(*config.Env, *laravel.App) **services { return nil })
}

// Ask asks for a pointer to another.
func Ask(ctx context.Context) {
	type services struct{ Name string }
	laravel.ServicesOf[*services](ctx)
}
