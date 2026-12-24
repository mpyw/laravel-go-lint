// Package unsure holds services that the servicetype analyzer is silent on.
package unsure

import (
	"context"

	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/workflow"

	"example.com/app/app/registered/billing"
)

type (
	Pen     struct{ Color string }
	Pencil  struct{ Color string }
	Brush   struct{ Color string }
	Chalk   struct{ Color string }
	Ink     struct{ Color string }
	Paper   struct{ Color string }
	Catalog struct{ Color string }
	// Sheet is an alias.
	Sheet = Paper
	// Box is generic.
	Box[T any] struct{ Value T }
)

// Unsure builds services that aren't those that are asked for, or that nothing
// asks for. The code that asks may run in another application.
func Unsure(ctx context.Context, app *laravel.Registrar) []any {
	// Another registration is of what is asked for.
	app.Services(&Pen{})
	laravel.ServicesOf[*Pen](ctx)
	(*laravel.Registrar).Services(app, &Paper{})
	laravel.ServicesOf[*Sheet](ctx)
	laravel.Builder[Chalk](app)
	laravel.ServicesOf[*Chalk](ctx)

	// This asks for what the application holds.
	laravel.ServicesOf[**Ink](ctx)
	laravel.ServicesOf[*Ink](ctx)

	// Every application has these.
	laravel.ServicesOf[*workflow.Workflows](ctx)

	// This one asks for a value, where the application holds a pointer. A package
	// that registers a value may be asked for it.
	laravel.ServicesOf[Catalog](ctx)

	// These ask for nothing.
	ServicesOf[*Brush](ctx)

	return []any{
		laravel.BuildServices(func(*config.Env, *laravel.App) *Pen { return nil }),
		laravel.BuildServices(func(*config.Env, *laravel.App) *Sheet { return nil }),
		laravel.BuildServices(func(*config.Env, *laravel.App) *Chalk { return nil }),
		laravel.BuildServices(func(*config.Env, *laravel.App) *Ink { return nil }),
		laravel.BuildServices(func(*config.Env, *laravel.App) *Brush { return nil }),
		laravel.BuildServices(func(*config.Env, *laravel.App) *workflow.Workflows { return nil }),
		laravel.BuildServices(func(*config.Env, *laravel.App) Catalog { return Catalog{} }),
		// Package billing registers the *billing.Meter that it asks for.
		laravel.BuildServices(func(*config.Env, *laravel.App) *billing.Meter { return nil }),
		// The two boxes are two types.
		laravel.BuildServices(func(*config.Env, *laravel.App) *Box[byte] { return nil }),
		laravel.ServicesOf[*Box[int]](ctx),
		// This builds nothing.
		BuildServices(func() *Pencil { return nil }),
		laravel.ServicesOf[*Pencil](ctx),
	}
}

// ServicesOf has the name of the framework's function.
func ServicesOf[T any](context.Context) (none T) { return none }

// BuildServices has the name of the framework's function.
func BuildServices[T any](build func() T) func() T { return build }
