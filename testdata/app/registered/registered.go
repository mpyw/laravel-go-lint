// Package registered holds the cases of the services that an application
// registers, whose types the servicetype analyzer compares with those that
// laravel.ServicesOf asks for. The wants are in the analyzer's own words, since
// the framework says only that there are no such services. The oracle builds an
// application with each case, and asks it for the services.
//
// Each case has types of its own, since the analyzer reads the whole package for
// what is asked for and registered.
package registered

import (
	"context"

	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/search"
	"go.laravel.com/workflow"

	"example.com/app/app/registered/billing"
)

type (
	Books  struct{ Count int }
	Desk   struct{ Count int }
	Shelf  struct{ Count int }
	Vase   struct{ Count int }
	Chair  struct{ Count int }
	Table  struct{ Count int }
	Folder struct{ Count int }
	// Binder is an alias.
	Binder = Folder
	// Box is generic.
	Box[T any] struct{ Value T }
)

func newBooks(*config.Env, *laravel.App) *Books     { return &Books{} }
func newDesk(*config.Env, *laravel.App) *Desk       { return &Desk{} }
func newBox(*config.Env, *laravel.App) *Box[int]    { return &Box[int]{} }
func newBytes(*config.Env, *laravel.App) *Box[byte] { return &Box[byte]{} }
func newFolder(*config.Env, *laravel.App) *Folder   { return &Folder{} }
func newShelf(*config.Env, *laravel.App) Shelf      { return Shelf{} }
func newVase(*config.Env, *laravel.App) *Vase       { return &Vase{} }

// Ask is how the last case asks for its services.
var Ask func(ctx context.Context)

// Built are the cases of laravel.Options.Services.
var Built = []func() func(env *config.Env, app *laravel.App) any{
	// The function returns a pointer, and the application keeps a pointer to that.
	func() func(env *config.Env, app *laravel.App) any {
		Ask = func(ctx context.Context) { laravel.ServicesOf[*Books](ctx) }

		return laravel.BuildServices(newBooks) // want `the application holds its services as \*\*registered\.Books, so laravel\.ServicesOf\[\*registered\.Books\] panics: laravel\.BuildServices keeps a pointer to what its function returns, so return registered\.Books$`
	},
	// The code that asks is in the package of the type.
	func() func(env *config.Env, app *laravel.App) any {
		Ask = func(ctx context.Context) { billing.From(ctx) }

		return laravel.BuildServices(billing.New) // want `the application holds its services as \*\*billing\.Client, so laravel\.ServicesOf\[\*billing\.Client\] panics: laravel\.BuildServices keeps a pointer to what its function returns, so return billing\.Client$`
	},
	func() func(env *config.Env, app *laravel.App) any {
		Ask = func(ctx context.Context) { laravel.ServicesOf[*Desk](ctx) }

		return laravel.BuildServices[*Desk](newDesk) // want `the application holds its services as \*\*registered\.Desk, so laravel\.ServicesOf\[\*registered\.Desk\] panics: laravel\.BuildServices keeps a pointer to what its function returns, so return registered\.Desk$`
	},
	func() func(env *config.Env, app *laravel.App) any {
		Ask = func(ctx context.Context) { laravel.ServicesOf[*Box[int]](ctx) }

		return laravel.BuildServices(newBox) // want `the application holds its services as \*\*registered\.Box\[int\], so laravel\.ServicesOf\[\*registered\.Box\[int\]\] panics: laravel\.BuildServices keeps a pointer to what its function returns, so return registered\.Box\[int\]$`
	},
	func() func(env *config.Env, app *laravel.App) any {
		Ask = func(ctx context.Context) { laravel.ServicesOf[*Box[uint8]](ctx) }

		return laravel.BuildServices(newBytes) // want `the application holds its services as \*\*registered\.Box\[uint8\], so laravel\.ServicesOf\[\*registered\.Box\[uint8\]\] panics: laravel\.BuildServices keeps a pointer to what its function returns, so return registered\.Box\[uint8\]$`
	},
	// The alias is another name of the type.
	func() func(env *config.Env, app *laravel.App) any {
		Ask = func(ctx context.Context) { laravel.ServicesOf[*Binder](ctx) }

		return laravel.BuildServices(newFolder) // want `the application holds its services as \*\*registered\.Folder, so laravel\.ServicesOf\[\*registered\.Folder\] panics: laravel\.BuildServices keeps a pointer to what its function returns, so return registered\.Folder$`
	},
	// This is right.
	func() func(env *config.Env, app *laravel.App) any {
		Ask = func(ctx context.Context) { laravel.ServicesOf[*Shelf](ctx) }

		return laravel.BuildServices(newShelf)
	},
	// Nobody writes this, but it is what the application holds.
	func() func(env *config.Env, app *laravel.App) any {
		Ask = func(ctx context.Context) { laravel.ServicesOf[**Vase](ctx) }

		return laravel.BuildServices(newVase)
	},
}

// Registered are the cases of a package, or of laravel.Options.Register. The
// analyzer reports none, but takes the application to hold what they ask for.
var Registered = []func(app *laravel.Registrar){
	func(app *laravel.Registrar) {
		Ask = func(ctx context.Context) { laravel.ServicesOf[*Chair](ctx) }
		app.Services(&Chair{})
	},
	func(app *laravel.Registrar) {
		Ask = func(ctx context.Context) { laravel.ServicesOf[*Table](ctx) }
		laravel.Builder[Table](app)
	},
	func(*laravel.Registrar) {
		Ask = func(ctx context.Context) {
			laravel.ServicesOf[*workflow.Workflows](ctx)
			laravel.ServicesOf[*search.Searcher](ctx)
		}
	},
}

// Assigned gives an application its services in an assignment.
func Assigned() laravel.Options {
	var options laravel.Options
	options.Services = laravel.BuildServices(newShelf)

	return options
}

// Listed gives an application its services in a literal.
func Listed() laravel.Options {
	return laravel.Options{Services: laravel.BuildServices(newShelf), Packages: nil}
}

// drawer has the names of the framework's, and is no application.
type drawer struct{ Services []string }

type cabinet struct{ drawer }

type shelves interface{ Services() []any }

type keeper struct{}

func (keeper) Services(any) {}

// Services registers nothing.
func Services(any) {}

// Unrelated registers nothing in any application.
func Unrelated(ctx context.Context, s shelves) []any {
	Services(cabinet{drawer{Services: nil}})
	keeper{}.Services(ctx.Value(drawer{}.Services))

	return s.Services()
}
