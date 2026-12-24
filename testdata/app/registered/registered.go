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

	"example.com/app/app/registered/billing"
)

type (
	Books   struct{ Count int }
	Desk    struct{ Count int }
	Catalog struct{ Count int }
	Lamp    struct{ Count int }
	Shelf   struct{ Count int }
	Vase    struct{ Count int }
	Radio   struct{ Count int }
	Stool   struct{ Count int }
	Clock   struct{ Count int }
	Phone   struct{ Count int }
	Chair   struct{ Count int }
	Table   struct{ Count int }
	// Box is generic.
	Box[T any] struct{ Value T }
)

func newBooks(*config.Env, *laravel.App) *Books    { return &Books{} }
func newDesk(*config.Env, *laravel.App) *Desk      { return &Desk{} }
func newBox(*config.Env, *laravel.App) *Box[int]   { return &Box[int]{} }
func newCatalog(*config.Env, *laravel.App) Catalog { return Catalog{} }
func newLamp(*config.Env, *laravel.App) Lamp       { return Lamp{} }
func newShelf(*config.Env, *laravel.App) Shelf     { return Shelf{} }
func newVase(*config.Env, *laravel.App) *Vase      { return &Vase{} }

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
	// The application keeps a pointer, and the code asks for the value.
	func() func(env *config.Env, app *laravel.App) any {
		Ask = func(ctx context.Context) { laravel.ServicesOf[Catalog](ctx) }

		return laravel.BuildServices(newCatalog) // want `the application holds its services as \*registered\.Catalog, so laravel\.ServicesOf\[registered\.Catalog\] panics: read them with laravel\.ServicesOf\[\*registered\.Catalog\]$`
	},
	func() func(env *config.Env, app *laravel.App) any {
		Ask = func(ctx context.Context) { laravel.ServicesOf[**Lamp](ctx) }

		return laravel.BuildServices(newLamp) // want `the application holds its services as \*registered\.Lamp, so laravel\.ServicesOf\[\*\*registered\.Lamp\] panics: read them with laravel\.ServicesOf\[\*registered\.Lamp\]$`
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

// Registered are the cases of a package, or of laravel.Options.Register.
var Registered = []func(app *laravel.Registrar){
	// A package registers a value, and asks for a pointer to it.
	func(app *laravel.Registrar) {
		Ask = func(ctx context.Context) { laravel.ServicesOf[*Radio](ctx) }
		app.Services(Radio{}) // want `the application holds its services as registered\.Radio, so laravel\.ServicesOf\[\*registered\.Radio\] panics: register \*registered\.Radio$`
	},
	func(app *laravel.Registrar) {
		Ask = func(ctx context.Context) { laravel.ServicesOf[*Stool](ctx) }
		(*laravel.Registrar).Services(app, Stool{}) // want `the application holds its services as registered\.Stool, so laravel\.ServicesOf\[\*registered\.Stool\] panics: register \*registered\.Stool$`
	},
	func(app *laravel.Registrar) {
		Ask = func(ctx context.Context) { laravel.ServicesOf[*Clock](ctx) }
		clock := &Clock{}
		app.Services(&clock) // want `the application holds its services as \*\*registered\.Clock, so laravel\.ServicesOf\[\*registered\.Clock\] panics: register \*registered\.Clock$`
	},
	func(app *laravel.Registrar) {
		Ask = func(ctx context.Context) { laravel.ServicesOf[Phone](ctx) }
		app.Services(&Phone{}) // want `the application holds its services as \*registered\.Phone, so laravel\.ServicesOf\[registered\.Phone\] panics: read them with laravel\.ServicesOf\[\*registered\.Phone\]$`
	},
	// This is right.
	func(app *laravel.Registrar) {
		Ask = func(ctx context.Context) { laravel.ServicesOf[*Chair](ctx) }
		app.Services(&Chair{})
	},
	func(app *laravel.Registrar) {
		Ask = func(ctx context.Context) { laravel.ServicesOf[Table](ctx) }
		app.Services(Table{})
	},
}
