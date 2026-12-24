// Package loose registers services through a package that doesn't show their
// types.
package loose

import (
	"context"

	"go.laravel.com"

	"example.com/app/app/registered/loose/helper"
)

// Crate is registered both ways.
type Crate struct{ Size int }

// Register registers a value itself, and a pointer through package helper.
func Register(ctx context.Context, app *laravel.Registrar) {
	app.Services(Crate{})
	helper.All(app, &Crate{})
	laravel.ServicesOf[*Crate](ctx)
}
