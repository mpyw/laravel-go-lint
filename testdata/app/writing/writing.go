// Package writing holds writes, made while a request is served, to what every request
// shares.
package writing

import (
	"context"
	"net/http"
	"sync"

	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/feature"
	"go.laravel.com/web"

	"example.com/app/app/writing/flags"
)

// NewAPI is a flag that every request shares.
var NewAPI = feature.Define("new_api", func(context.Context, feature.Global) (bool, error) { return false, nil })

// Cases are handlers that each write once.
var Cases = []func(*web.Request){
	func(r *web.Request) {
		config.From(r).App.Name = "a" // want `this changes the configuration of every request, since they all share one Config$`
	},
	func(r *web.Request) {
		config.From(r).App.Name += "a" // want `this changes the configuration of every request`
	},
	func(r *web.Request) {
		config.From(r).App.SignedURLIgnore[0] = "page" // want `this changes the configuration of every request`
	},
	func(r *web.Request) {
		(config.From(r)).App.Name, _ = "b", 1 // want `this changes the configuration of every request`
	},
	func(r *web.Request) {
		(*config.From(r)).App.Name = "a" // want `this changes the configuration of every request`
	},
	func(*web.Request) { NewAPI.ForGuests() }, // want `this changes NewAPI for every request, since they all share the flag$`
	func(r *web.Request) {
		NewAPI.Before(hook).ForGuests() // want `this changes NewAPI for every request, since they all share the flag$` `this changes NewAPI for every request, since they all share the flag$`
	},
	func(r *Request) {
		func() {
			config.From(r).Server.Port++ // want `this changes the configuration of every request`
		}()
	},
	func(*web.Request) { flags.Search.ForGuests() }, // want `this changes Search for every request, since they all share the flag$`
	func(r *web.Request) {
		config.From(r.Context()).App.Name = "a" // want `this changes the configuration of every request, since they all share one Config$`
	},
	func(r *web.Request) {
		config.From(r).App.Name = r.Method + "a" // want `this changes the configuration of every request, since they all share one Config$`
	},
	func(r *web.Request) {
		i := 0
		config.From(r).App.SignedURLIgnore[i] = "page" // want `this changes the configuration of every request, since they all share one Config$`
	},
	func(r *web.Request) {
		config.From(r).App.Name = func() string { name := http.MethodGet; return name }() // want `this changes the configuration of every request, since they all share one Config$`
	},
	func(r *web.Request) {
		config.From(r).App.Name = defaults.name // want `this changes the configuration of every request, since they all share one Config$`
	},
	func(r *web.Request) {
		on := r.Method != ""
		NewAPI.Before(func(context.Context, feature.Global) (bool, bool) { return on, true }) // want `this changes NewAPI for every request, since they all share the flag$`
	},
	func(r *web.Request) {
		if r.Method == http.MethodGet {
			config.From(r).App.Debug = true // want `this changes the configuration of every request, since they all share one Config$`
		}
	},
	func(r *web.Request) {
		if r.UserAgent() == "" {
			NewAPI.ForGuests() // want `this changes NewAPI for every request, since they all share the flag$`
		}
	},
	func(*web.Request) {
		once.Do(func() { NewAPI.ForGuests() }) // want `this changes NewAPI for every request, since they all share the flag$`
	},
}

var once sync.Once

var defaults = struct{ name string }{"a"}

func hook(context.Context, feature.Global) (bool, bool) { return false, false }

// Request is another name for a handler's request.
type Request = web.Request

// Application writes to the Config that the application gives.
func Application(_ *Request, app *laravel.App) {
	app.Config().Server.Port++ // want `this changes the configuration of every request`
}

// Shared is an application that a package variable holds.
var Shared *laravel.App

// Handler has the application in a field.
type Handler struct{ app *laravel.App }

// Serve writes to the Config of each application that every request shares.
func (h Handler) Serve(r *web.Request) {
	h.app.Config().App.Name = "a"     // want `this changes the configuration of every request`
	Shared.Config().App.Name = "a"    // want `this changes the configuration of every request`
	flags.App.Config().App.Name = "a" // want `this changes the configuration of every request`
}

// Handlers gives a handler that uses the application that it was given.
func Handlers(app *laravel.App) func(*web.Request) {
	return func(r *web.Request) {
		app.Config().App.Name = "a"   // want `this changes the configuration of every request`
		config.From(r).App.Name = "a" // want `this changes the configuration of every request`
	}
}

type application = *laravel.App

func (h Handler) context() context.Context { return context.Background() }

// Elsewhere writes to the Config of a context that a method of its own gives.
func (h Handler) Elsewhere(r *web.Request) {
	config.From(h.context()).App.Name = "a"
	config.From(h.app.Context(r)).App.Name = "a"
}

// Own writes to the Config of an application that the handler makes itself, or may have.
func Own(r *web.Request, given *laravel.App) error {
	app, err := laravel.New(laravel.Options{})
	if err != nil {
		return err
	}
	app.Config().App.Name = "a"
	config.From(app.Context(r)).App.Name = "a"
	own := r.WithContext(app.Context(r))
	config.From(own).App.Name = "a"
	config.From(own.Context()).App.Name = "a"
	Handler{app}.app.Config().App.Name = "a"
	func(app *laravel.App) { app.Config().App.Name = "a" }(app)
	given = app
	given.Config().App.Name = "a"
	(*laravel.App).Config(app).App.Name = "a"
	application.Config(app).App.Name = "a"
	from := func() context.Context { return app.Context(r) }
	config.From(from()).App.Name = "a"

	return nil
}

// Startup runs before the application serves a request.
func Startup(ctx context.Context, app *laravel.App) {
	config.From(ctx).App.Name = "a"
	app.Config().App.Debug = true
	NewAPI.ForGuests()
}

// Raw takes a request of net/http, which a client of another server has too.
func Raw(r *http.Request) {
	config.From(r.Context()).App.Name = "a"
}

// Reads writes what no other request sees, or what the analyzer can't tell is shared.
func Reads(r *web.Request, c config.Config, p *web.Request) {
	name := config.From(r).App.Name
	name = "a"
	c.App.Name = name
	copied := *config.From(r)
	copied.App.Name = "a"
	app := config.From(r).App
	app.Name = "a"
	cfg := config.From(r)
	cfg = nil
	_ = cfg
	local := feature.Define("local", func(context.Context, feature.Global) (bool, error) { return false, nil })
	local.ForGuests()
	feature.Define("other", func(context.Context, feature.Global) (bool, error) { return false, nil }).ForGuests()
	flags := []*feature.Flag[feature.Global, bool]{NewAPI}
	flags[0].ForGuests()
	of := NewAPI.ForGuests
	of()
	(*feature.Flag[feature.Global, bool]).ForGuests(NewAPI)
	_ = NewAPI.Name()
	mine().ForGuests()
	settings(r).App.Name = "a"
	holder.flag.ForGuests()
	(*feature.Flag[feature.Global, bool]).Before(NewAPI, hook).ForGuests()
	before := NewAPI.Before
	before(hook).ForGuests()
	pointer.ForGuests(NewAPI)
}

type pointer = *feature.Flag[feature.Global, bool]

var holder struct {
	flag *feature.Flag[feature.Global, bool]
}

func settings(ctx context.Context) *config.Config { return config.From(ctx) }

func mine() *feature.Flag[feature.Global, bool] { return NewAPI }
