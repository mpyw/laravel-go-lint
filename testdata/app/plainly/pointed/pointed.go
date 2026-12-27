// Package pointed gives an application a pointer, which a function with a name returns in
// two places, and asks it for a value. Command pointedapp is its program.
package pointed

import (
	"context"

	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

// Services are those of the application.
type Services struct{ Currency string }

// From asks for a value.
func From(ctx context.Context) Services { return laravel.ServicesOf[Services](ctx) }

func currency(r *web.Request) *web.Response { return web.Text(From(r).Currency) }

func build(_ *config.Env, app *laravel.App) any {
	if app.Config().App.Debug {
		return &Services{Currency: "XTS"}
	}
	s := &Services{Currency: "EUR"}

	return s
}

// Options are those of the application.
func Options() laravel.Options {
	options := laravel.Options{
		Routes: laravel.Routes{Web: func(route *routing.Router, _ *config.Config) { route.Get("/currency", currency) }},
	}
	options.Services = build

	return options
}
