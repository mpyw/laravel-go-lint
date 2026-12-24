// Package generic builds services of a type that depends on the caller.
package generic

import (
	"context"

	"go.laravel.com"
	"go.laravel.com/config"
)

// Tray is registered as a pointer to a pointer. What this package doesn't show may
// register the pointer that From asks for.
type Tray struct{ Size int }

// From asks for a pointer.
func From(ctx context.Context) *Tray { return laravel.ServicesOf[*Tray](ctx) }

var _ = laravel.BuildServices(func(*config.Env, *laravel.App) *Tray { return nil })

func boot[S any](build func(*config.Env, *laravel.App) S) laravel.Options {
	return laravel.Options{Services: laravel.BuildServices(build)}
}

// Options builds the value that the application keeps a pointer to.
func Options() laravel.Options {
	return boot(func(*config.Env, *laravel.App) Tray { return Tray{} })
}
