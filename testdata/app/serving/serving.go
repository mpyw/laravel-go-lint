// Package serving holds writes, made while a request is served, to what every request
// shares.
package serving

import (
	"context"
	"net/http"

	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/feature"
	"go.laravel.com/web"

	"example.com/app/app/serving/flags"
)

// NewAPI is a flag that every request shares.
var NewAPI = feature.Define("new_api", func(context.Context, feature.Global) (bool, error) { return false, nil })

// Cases are handlers that each write once.
var Cases = []func(*web.Request){
	func(r *web.Request) {
		config.From(r).App.Name = "a" // want `this changes the configuration of every request, since they all share one Config: set it before the application starts`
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
	func(*web.Request) { NewAPI.ForGuests() }, // want `this changes NewAPI for every request, without a lock, since they all share the flag: call ForGuests where the flag is defined`
	func(r *web.Request) {
		NewAPI.Before(hook).ForGuests() // want `this changes NewAPI for every request, without a lock, since they all share the flag: call ForGuests where the flag is defined` `this changes NewAPI for every request, without a lock, since they all share the flag: call Before where the flag is defined`
	},
	func(r *Request) {
		func() {
			config.From(r).Server.Port++ // want `this changes the configuration of every request`
		}()
	},
	func(*web.Request) { flags.Search.ForGuests() }, // want `this changes Search for every request, without a lock, since they all share the flag: call ForGuests where the flag is defined`
}

func hook(context.Context, feature.Global) (bool, bool) { return false, false }

// Request is another name for a handler's request.
type Request = web.Request

// Application writes to the Config that the application gives.
func Application(_ *Request, app *laravel.App) {
	app.Config().Server.Port++ // want `this changes the configuration of every request`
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

func mine() *feature.Flag[feature.Global, bool] { return NewAPI }
