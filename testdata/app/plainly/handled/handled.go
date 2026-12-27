// Package handled gives an application a pointer type with a name, and asks it for the
// pointer that it is declared as. Command handledapp is its program.
package handled

import (
	"context"

	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

type (
	// Services are those of the application.
	Services struct{ Currency string }
	// Handle is another type than *Services.
	Handle *Services
)

// From asks for the pointer.
func From(ctx context.Context) *Services { return laravel.ServicesOf[*Services](ctx) }

func currency(r *web.Request) *web.Response { return web.Text(From(r).Currency) }

// Options are those of the application.
func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{Web: func(route *routing.Router, _ *config.Config) { route.Get("/currency", currency) }},
		Services: func(*config.Env, *laravel.App) any {
			return Handle(&Services{Currency: "EUR"})
		},
	}
}
