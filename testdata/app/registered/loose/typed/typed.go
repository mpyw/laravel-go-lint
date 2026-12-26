// Package typed registers services of an interface type.
package typed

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

// Sized is an interface.
type Sized interface{ Area() int }

// Area makes a *Tray a Sized.
func (t *Tray) Area() int { return t.Size * t.Size }

// Register registers what its caller gives, such as a *Tray.
func Register(app *laravel.Registrar, sized Sized) { app.Services(sized) }
