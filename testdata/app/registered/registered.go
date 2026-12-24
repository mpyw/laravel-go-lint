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
	Crate  struct{ Count int }
	Chest  struct{ Count int }
	Jar    struct{ Count int }
	Jug    struct{ Count int }
	Lid    struct{ Count int }
	Pot    struct{ Count int }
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
func newChest(*config.Env, *laravel.App) *Chest     { return &Chest{} }
func newVase(*config.Env, *laravel.App) *Vase       { return &Vase{} }

func newOf[T any](*config.Env, *laravel.App) *T { return new(T) }

func newWith[T, U any](*config.Env, *laravel.App) *T { return new(T) }

type kitchen struct{}

func (kitchen) newPot(*config.Env, *laravel.App) *Pot { return &Pot{} }

// Ask is how the last case asks for its services.
var Ask func(ctx context.Context)

// Built are the cases of laravel.Options.Services.
var Built = []func() func(env *config.Env, app *laravel.App) any{
	// The function returns a pointer, and the application keeps a pointer to that.
	func() func(env *config.Env, app *laravel.App) any {
		Ask = func(ctx context.Context) { laravel.ServicesOf[*Books](ctx) }

		return laravel.BuildServices(newBooks) // want `laravel\.ServicesOf\[\*registered\.Books\] panics, since newBooks returns a pointer and laravel\.BuildServices adds another, which makes a \*\*registered\.Books: declare newBooks to return registered\.Books, not \*registered\.Books$`
	},
	// The code that asks is in the package of the type.
	func() func(env *config.Env, app *laravel.App) any {
		Ask = func(ctx context.Context) { billing.From(ctx) }

		return laravel.BuildServices(billing.New) // want `laravel\.ServicesOf\[\*billing\.Client\] panics, since billing\.New returns a pointer and laravel\.BuildServices adds another, which makes a \*\*billing\.Client: declare billing\.New to return billing\.Client, not \*billing\.Client$`
	},
	func() func(env *config.Env, app *laravel.App) any {
		Ask = func(ctx context.Context) { laravel.ServicesOf[*Desk](ctx) }

		return laravel.BuildServices[*Desk](newDesk) // want `laravel\.ServicesOf\[\*registered\.Desk\] panics, since newDesk returns a pointer and laravel\.BuildServices adds another, which makes a \*\*registered\.Desk: declare newDesk to return registered\.Desk, not \*registered\.Desk$`
	},
	func() func(env *config.Env, app *laravel.App) any {
		Ask = func(ctx context.Context) { laravel.ServicesOf[*Box[int]](ctx) }

		return laravel.BuildServices(newBox) // want `laravel\.ServicesOf\[\*registered\.Box\[int\]\] panics, since newBox returns a pointer and laravel\.BuildServices adds another, which makes a \*\*registered\.Box\[int\]: declare newBox to return registered\.Box\[int\], not \*registered\.Box\[int\]$`
	},
	func() func(env *config.Env, app *laravel.App) any {
		Ask = func(ctx context.Context) { laravel.ServicesOf[*Box[uint8]](ctx) }

		return laravel.BuildServices(newBytes) // want `laravel\.ServicesOf\[\*registered\.Box\[uint8\]\] panics, since newBytes returns a pointer and laravel\.BuildServices adds another, which makes a \*\*registered\.Box\[uint8\]: declare newBytes to return registered\.Box\[uint8\], not \*registered\.Box\[uint8\]$`
	},
	// The alias is another name of the type.
	func() func(env *config.Env, app *laravel.App) any {
		Ask = func(ctx context.Context) { laravel.ServicesOf[*Binder](ctx) }

		return laravel.BuildServices(newFolder) // want `laravel\.ServicesOf\[\*registered\.Folder\] panics, since newFolder returns a pointer and laravel\.BuildServices adds another, which makes a \*\*registered\.Folder: declare newFolder to return registered\.Folder, not \*registered\.Folder$`
	},
	// The function has no name.
	func() func(env *config.Env, app *laravel.App) any {
		Ask = func(ctx context.Context) { laravel.ServicesOf[*Crate](ctx) }

		return laravel.BuildServices( // want `laravel\.ServicesOf\[\*registered\.Crate\] panics, since the function returns a pointer and laravel\.BuildServices adds another, which makes a \*\*registered\.Crate: declare the function to return registered\.Crate, not \*registered\.Crate$`
			func(*config.Env, *laravel.App) *Crate { return &Crate{} },
		)
	},
	// BuildServices isn't given its function where it is named.
	func() func(env *config.Env, app *laravel.App) any {
		Ask = func(ctx context.Context) { laravel.ServicesOf[*Chest](ctx) }
		keep := laravel.BuildServices[*Chest] // want `laravel\.ServicesOf\[\*registered\.Chest\] panics, since the function returns a pointer and laravel\.BuildServices adds another, which makes a \*\*registered\.Chest: declare the function to return registered\.Chest, not \*registered\.Chest$`

		return keep(newChest)
	},
	// The function is generic.
	func() func(env *config.Env, app *laravel.App) any {
		Ask = func(ctx context.Context) { laravel.ServicesOf[*Jar](ctx) }

		return laravel.BuildServices(newOf[Jar]) // want `laravel\.ServicesOf\[\*registered\.Jar\] panics, since newOf returns a pointer and laravel\.BuildServices adds another, which makes a \*\*registered\.Jar: declare newOf to return registered\.Jar, not \*registered\.Jar$`
	},
	// It has several type parameters.
	func() func(env *config.Env, app *laravel.App) any {
		Ask = func(ctx context.Context) { laravel.ServicesOf[*Jug](ctx) }

		return laravel.BuildServices(newWith[Jug, int]) // want `laravel\.ServicesOf\[\*registered\.Jug\] panics, since newWith returns a pointer and laravel\.BuildServices adds another, which makes a \*\*registered\.Jug: declare newWith to return registered\.Jug, not \*registered\.Jug$`
	},
	// An element of a slice has no name.
	func() func(env *config.Env, app *laravel.App) any {
		Ask = func(ctx context.Context) { laravel.ServicesOf[*Lid](ctx) }
		lids := []func(*config.Env, *laravel.App) *Lid{newOf[Lid]}

		return laravel.BuildServices(lids[0]) // want `laravel\.ServicesOf\[\*registered\.Lid\] panics, since the function returns a pointer and laravel\.BuildServices adds another, which makes a \*\*registered\.Lid: declare the function to return registered\.Lid, not \*registered\.Lid$`
	},
	// Nor has a method of a value without one.
	func() func(env *config.Env, app *laravel.App) any {
		Ask = func(ctx context.Context) { laravel.ServicesOf[*Pot](ctx) }

		return laravel.BuildServices(kitchen{}.newPot) // want `laravel\.ServicesOf\[\*registered\.Pot\] panics, since the function returns a pointer and laravel\.BuildServices adds another, which makes a \*\*registered\.Pot: declare the function to return registered\.Pot, not \*registered\.Pot$`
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
