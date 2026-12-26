// Package helper registers services of any type.
package helper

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

// All registers services whose types only its callers know.
func All(app *laravel.Registrar, services ...any) {
	for _, service := range services {
		app.Services(service)
	}
}
