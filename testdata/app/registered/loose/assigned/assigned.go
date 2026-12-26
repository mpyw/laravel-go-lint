// Package assigned assigns laravel.Options a function of its own.
package assigned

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

var _ = laravel.BuildServices(func(*config.Env, *laravel.App) **Tray { return nil })

// Options builds the pointer.
func Options() (name string, options laravel.Options) {
	name, options.Services = build()

	return name, options
}

func build() (string, func(*config.Env, *laravel.App) any) {
	return "tray", func(*config.Env, *laravel.App) any { return &Tray{} }
}
