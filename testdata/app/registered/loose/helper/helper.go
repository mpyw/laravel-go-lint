// Package helper registers services whose types it doesn't show.
package helper

import (
	"context"

	"go.laravel.com"
)

// Tray may be registered by a caller of All as a pointer.
type Tray struct{ Size int }

// All registers services of any type.
func All(app *laravel.Registrar, services ...any) {
	for _, service := range services {
		app.Services(service)
	}
}

// Register registers a value.
func Register(ctx context.Context, app *laravel.Registrar) {
	app.Services(Tray{})
	laravel.ServicesOf[*Tray](ctx)
}
