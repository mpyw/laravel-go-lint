// Package unsure holds services that the servicetype analyzer is silent on.
package unsure

import (
	"context"

	"go.laravel.com"
	"go.laravel.com/config"

	"example.com/app/app/registered/billing"
)

// Printer is an interface.
type Printer interface{ Print(text string) }

func newPrinter(*config.Env, *laravel.App) Printer { return nil }

type (
	Pen    struct{ Color string }
	Pencil struct{ Color string }
	Brush  struct{ Color string }
	Chalk  struct{ Color string }
	// Box is generic.
	Box[T any] struct{ Value T }
)

// Unsure registers services that may not be those that are asked for.
func Unsure(ctx context.Context, app *laravel.Registrar) []any {
	// The application holds a *Printer, which is no Printer. But another of its
	// services may be one.
	built := laravel.BuildServices(newPrinter)
	laravel.ServicesOf[Printer](ctx)

	// One of the two is what is asked for.
	app.Services(Pen{})
	app.Services(&Pen{})
	laravel.ServicesOf[*Pen](ctx)

	// Package billing registers the *billing.Meter that it asks for.
	app.Services(billing.Meter{})

	// These register nothing, and ask for nothing.
	drawer{}.Services(Pencil{})
	laravel.ServicesOf[*Pencil](ctx)
	app.Services(Brush{})
	ServicesOf[*Brush](ctx)

	// The types are too far apart to be one mistake.
	app.Services(&Chalk{})
	laravel.ServicesOf[***Chalk](ctx)

	return []any{built, BuildServices(func() *Brush { return nil })}
}

// keep registers a type that depends on its caller.
func keep[T any](ctx context.Context, app *laravel.Registrar) {
	app.Services(Box[T]{})
	laravel.ServicesOf[*Box[T]](ctx)
}

var _ = keep[int]

// drawer has a method like the Registrar's.
type drawer struct{}

func (drawer) Services(any) {}

// ServicesOf has the name of the framework's function.
func ServicesOf[T any](context.Context) (none T) { return none }

// BuildServices has the name of the framework's function.
func BuildServices[T any](build func() T) func() T { return build }
