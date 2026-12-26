// Package caller registers services through another package.
package caller

import (
	"context"

	"go.laravel.com"
	"go.laravel.com/config"

	"example.com/app/app/registered/loose/helper"
)

// Tray is registered as a pointer to a pointer. What this package doesn't show may
// register the pointer that From asks for.
type Tray struct{ Size int }

// From asks for a pointer.
func From(ctx context.Context) *Tray { return laravel.ServicesOf[*Tray](ctx) }

var _ = laravel.BuildServices(func(*config.Env, *laravel.App) **Tray { return nil })

// Register registers a pointer.
func Register(app *laravel.Registrar) { helper.All(app, &Tray{}) }
