// Package registered holds the cases of the services that an application
// registers, whose types the servicetype analyzer compares with those that
// laravel.ServicesOf asks for. The oracle builds an application with each case, and asks
// it for the services.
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
	Cup    struct{ Count int }
	Mug    struct{ Count int }
	// Handle is a pointer with a name of its own.
	Handle *Lid
	Saucer *Cup
	Coffee *Mug
	// Binder is an alias.
	Binder = Folder
	// Box is generic.
	Box[T any] struct{ Value T }
	// Gauge and Scale are interfaces, and a Dial is both.
	Gauge interface{ Read() int }
	Scale interface{ Read() int }
	Dial  struct{ Count int }
)

// Read reads the dial.
func (d Dial) Read() int { return d.Count }

func newBooks(*config.Env, *laravel.App) *Books    { return &Books{} }
func newDesk(*config.Env, *laravel.App) Desk       { return Desk{} }
func newBox(*config.Env, *laravel.App) *Box[int]   { return &Box[int]{} }
func newBytes(*config.Env, *laravel.App) Box[byte] { return Box[byte]{} }
func newFolder(*config.Env, *laravel.App) *Folder  { return &Folder{} }
func newShelf(*config.Env, *laravel.App) Shelf     { return Shelf{} }
func newChest(*config.Env, *laravel.App) *Chest    { return &Chest{} }
func newVase(*config.Env, *laravel.App) *Vase      { return &Vase{} }
func newHandle(*config.Env, *laravel.App) Handle   { return &Lid{} }
func newSaucer(*config.Env, *laravel.App) Saucer   { return &Cup{} }
func newCoffee(*config.Env, *laravel.App) Coffee   { return &Mug{} }
func newGauge(*config.Env, *laravel.App) Gauge     { return Dial{} }
func newScale(*config.Env, *laravel.App) Scale     { return Dial{} }

func newOf[T any](*config.Env, *laravel.App) *T { return new(T) }

// Ask is how the last case asks for its services.
var Ask func(ctx context.Context)

// Built are the cases of laravel.Options.Services.
var Built = []func() func(env *config.Env, app *laravel.App) any{
	// The function returns a pointer, which the application keeps.
	func() func(env *config.Env, app *laravel.App) any {
		Ask = func(ctx context.Context) { laravel.ServicesOf[Books](ctx) }

		return laravel.BuildServices(newBooks) // want `the application has services of type \*registered\.Books, not registered\.Books: pass \*registered\.Books to laravel\.ServicesOf, or register registered\.Books instead(?<hint> \(change laravel\.ServicesOf: laravel\.BuildServices always keeps a pointer\))$`
	},
	// The function returns a value, and the application keeps a pointer to it.
	func() func(env *config.Env, app *laravel.App) any {
		Ask = func(ctx context.Context) { laravel.ServicesOf[Desk](ctx) }

		return laravel.BuildServices[Desk](newDesk) // want `the application has services of type \*registered\.Desk, not registered\.Desk: pass \*registered\.Desk to laravel\.ServicesOf, or register registered\.Desk instead(?<hint> \(change laravel\.ServicesOf: laravel\.BuildServices always keeps a pointer\))$`
	},
	// The code that asks is in the package of the type.
	func() func(env *config.Env, app *laravel.App) any {
		Ask = func(ctx context.Context) { billing.From(ctx) }

		return laravel.BuildServices(billing.New) // want `the application has services of type \*billing\.Client, not billing\.Client: pass \*billing\.Client to laravel\.ServicesOf, or register billing\.Client instead(?<hint> \(change laravel\.ServicesOf: laravel\.BuildServices always keeps a pointer\))$`
	},
	func() func(env *config.Env, app *laravel.App) any {
		Ask = func(ctx context.Context) { laravel.ServicesOf[Box[int]](ctx) }

		return laravel.BuildServices(newBox) // want `the application has services of type \*registered\.Box\[int\], not registered\.Box\[int\]: pass \*registered\.Box\[int\] to laravel\.ServicesOf, or register registered\.Box\[int\] instead(?<hint> \(change laravel\.ServicesOf: laravel\.BuildServices always keeps a pointer\))$`
	},
	func() func(env *config.Env, app *laravel.App) any {
		Ask = func(ctx context.Context) { laravel.ServicesOf[Box[uint8]](ctx) }

		return laravel.BuildServices(newBytes) // want `the application has services of type \*registered\.Box\[uint8\], not registered\.Box\[uint8\]: pass \*registered\.Box\[uint8\] to laravel\.ServicesOf, or register registered\.Box\[uint8\] instead(?<hint> \(change laravel\.ServicesOf: laravel\.BuildServices always keeps a pointer\))$`
	},
	// The alias is another name of the type.
	func() func(env *config.Env, app *laravel.App) any {
		Ask = func(ctx context.Context) { laravel.ServicesOf[Binder](ctx) }

		return laravel.BuildServices(newFolder) // want `the application has services of type \*registered\.Folder, not registered\.Folder: pass \*registered\.Folder to laravel\.ServicesOf, or register registered\.Folder instead(?<hint> \(change laravel\.ServicesOf: laravel\.BuildServices always keeps a pointer\))$`
	},
	// This was right before v0.6.0 of the framework.
	func() func(env *config.Env, app *laravel.App) any {
		Ask = func(ctx context.Context) { laravel.ServicesOf[**Crate](ctx) }

		return laravel.BuildServices(newOf[Crate]) // want `the application has services of type \*registered\.Crate, not \*\*registered\.Crate: pass \*registered\.Crate to laravel\.ServicesOf, or register \*\*registered\.Crate instead$`
	},
	// BuildServices isn't given its function where it is named.
	func() func(env *config.Env, app *laravel.App) any {
		Ask = func(ctx context.Context) { laravel.ServicesOf[Chest](ctx) }
		keep := laravel.BuildServices[*Chest] // want `the application has services of type \*registered\.Chest, not registered\.Chest: pass \*registered\.Chest to laravel\.ServicesOf, or register registered\.Chest instead(?<hint> \(change laravel\.ServicesOf: laravel\.BuildServices always keeps a pointer\))$`

		return keep(newChest)
	},
	// The function returns a pointer to a pointer.
	func() func(env *config.Env, app *laravel.App) any {
		Ask = func(ctx context.Context) { laravel.ServicesOf[*Jar](ctx) }

		return laravel.BuildServices(newOf[*Jar]) // want `the application has services of type \*\*registered\.Jar, not \*registered\.Jar: pass \*\*registered\.Jar to laravel\.ServicesOf, or register \*registered\.Jar instead$`
	},
	// The application keeps a pointer that has a name as it is.
	func() func(env *config.Env, app *laravel.App) any {
		Ask = func(ctx context.Context) { laravel.ServicesOf[*Handle](ctx) }

		return laravel.BuildServices(newHandle) // want `the application has services of type registered\.Handle, not \*registered\.Handle: pass registered\.Handle to laravel\.ServicesOf, or register \*registered\.Handle instead$`
	},
	// The pointer that it is declared as is another type.
	func() func(env *config.Env, app *laravel.App) any {
		Ask = func(ctx context.Context) { laravel.ServicesOf[*Cup](ctx) }

		return laravel.BuildServices(newSaucer) // want `the application has no services of type \*registered\.Cup: build them in laravel\.Options\.Services, or install the package that registers them in laravel\.Options\.Packages(?<hint> \(pass registered\.Saucer to laravel\.ServicesOf, the type that the application keeps\))$`
	},
	// An interface is kept as what it holds. A pointer to one was right before v0.6.0.
	func() func(env *config.Env, app *laravel.App) any {
		Ask = func(ctx context.Context) { laravel.ServicesOf[*Gauge](ctx) }

		return laravel.BuildServices(newGauge) // want `the application has no services of type \*registered\.Gauge: build them in laravel\.Options\.Services, or install the package that registers them in laravel\.Options\.Packages(?<hint> \(pass registered\.Gauge to laravel\.ServicesOf, not a pointer to it\))$`
	},
	// These are right.
	func() func(env *config.Env, app *laravel.App) any {
		Ask = func(ctx context.Context) { laravel.ServicesOf[Coffee](ctx) }

		return laravel.BuildServices(newCoffee)
	},
	func() func(env *config.Env, app *laravel.App) any {
		Ask = func(ctx context.Context) { laravel.ServicesOf[*Shelf](ctx) }

		return laravel.BuildServices(newShelf)
	},
	func() func(env *config.Env, app *laravel.App) any {
		Ask = func(ctx context.Context) { laravel.ServicesOf[*Vase](ctx) }

		return laravel.BuildServices(newVase)
	},
	func() func(env *config.Env, app *laravel.App) any {
		Ask = func(ctx context.Context) { laravel.ServicesOf[Scale](ctx) }

		return laravel.BuildServices(newScale)
	},
	func() func(env *config.Env, app *laravel.App) any {
		Ask = func(ctx context.Context) { laravel.ServicesOf[**Jug](ctx) }

		return laravel.BuildServices(newOf[*Jug])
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
