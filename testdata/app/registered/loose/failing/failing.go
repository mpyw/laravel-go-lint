// Package failing builds an error, whose type no package declares.
package failing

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

// Options builds what an interface holds.
func Options() laravel.Options {
	return laravel.Options{Services: laravel.BuildServices(func(*config.Env, *laravel.App) error { return nil })}
}
