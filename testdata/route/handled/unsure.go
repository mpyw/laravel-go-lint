package handled

import (
	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/model"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

// Unsure holds routes that no application boots with. The oracle doesn't run them.
var Unsure = []laravel.Routes{
	// Its router has a parameter of the same name.
	{Web: func(route *routing.Router, _ *config.Config) { again2(route.Prefix("/{id}")) }},
	{Web: func(route *routing.Router, _ *config.Config) {
		route.Resource("two words", routing.Resource{Show: func(r *web.Request) *web.Response { return byRead(r.PathValue("order")) }})
	}},
	{Web: recursively},
	{Web: func(route *routing.Router, _ *config.Config) {
		route.Match([]string{"GET"}, "/none/{id}", nil)
		(*routing.Router).Group(route, recursive)
		(*Orders).register(&Orders{}, route)
	}},
}

func again2(route *routing.Router) {
	route.Get("/{id}", func(r *web.Request) *web.Response { return byRead(r.PathValue("order")) })
}

func recursively(route *routing.Router, _ *config.Config) { recursive(route.Prefix("/recursive")) }

func (o *Orders) register(route *routing.Router) {
	route.Get("/registered/{id}", func(r *web.Request) *web.Response { return byRead(r.PathValue("order")) })
}

// generic reads the parameter of a model that isn't known.
func generic[T any](r *web.Request) *web.Response { return found(model.FromRoute[T](r)) }

// Generic registers it.
func Generic(route *routing.Router, _ *config.Config) { route.Get("/generic/{id}", generic[Order]) }

var _ = laravel.Routes{Web: Generic}
