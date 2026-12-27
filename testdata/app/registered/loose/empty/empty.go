// Package empty builds services of any type.
package empty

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

// Anything is an interface without methods.
type Anything interface{}

// Options builds what an interface holds.
func Options() laravel.Options {
	return laravel.Options{Services: laravel.BuildServices(func(*config.Env, *laravel.App) Anything { return &Tray{} })}
}
