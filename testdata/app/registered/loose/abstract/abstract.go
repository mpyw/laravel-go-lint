// Package abstract registers services through an interface.
package abstract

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

type registry interface{ Services(services any) }

// Register registers a pointer.
func Register(app *laravel.Registrar) { register(app) }

func register(app registry) { app.Services(&Tray{}) }
