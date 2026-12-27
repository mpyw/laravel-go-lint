// Command inline has its application in package main, so its report is where the function
// returns.
package main

import (
	"context"

	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

type services struct{ currency string }

func from(ctx context.Context) *services { return laravel.ServicesOf[*services](ctx) }

func currency(r *web.Request) *web.Response { return web.Text(from(r).currency) }

func main() {
	laravel.Run(laravel.Options{
		Routes: laravel.Routes{Web: func(route *routing.Router, _ *config.Config) { route.Get("/currency", currency) }},
		Services: func(*config.Env, *laravel.App) any {
			return services{currency: "EUR"} // want `the application has services of type main\.services, not \*main\.services: pass main\.services to laravel\.ServicesOf, or register \*main\.services instead$`
		},
	})
}
