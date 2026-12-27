// Package tested has a From that only its test calls. So the program testedapp never asks
// for services.
package tested

import (
	"context"

	"go.laravel.com"
	"go.laravel.com/config"
)

// Services are those of the application.
type Services struct{ Currency string }

// From asks for a pointer.
func From(ctx context.Context) *Services { return laravel.ServicesOf[*Services](ctx) }

// Options are those of the application.
func Options() laravel.Options {
	return laravel.Options{Services: func(*config.Env, *laravel.App) any { return Services{Currency: "EUR"} }}
}
