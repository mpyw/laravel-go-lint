// Package valued gives an application a value, and asks it for a pointer. Command valuedapp
// is its program.
package valued

import (
	"context"

	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

// Services are those of the application.
type Services struct{ Currency string }

// From asks for a pointer.
func From(ctx context.Context) *Services { return laravel.ServicesOf[*Services](ctx) }

func currency(r *web.Request) *web.Response { return web.Text(From(r).Currency) }

// Options are those of the application.
func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{Web: func(route *routing.Router, _ *config.Config) { route.Get("/currency", currency) }},
		Services: func(*config.Env, *laravel.App) any {
			return Services{Currency: "EUR"}
		},
	}
}
