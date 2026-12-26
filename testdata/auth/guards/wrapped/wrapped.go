// Command wrapped runs another function around the middleware of its options, which takes the
// later guard out.
package main

import (
	"go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"

	"example.com/app/auth/guards/people"
	"example.com/app/auth/guards/stacked"
)

func main() {
	options := laravel.Options{Middleware: stacked.Middleware}
	middleware := options.Middleware
	options.Middleware = func(m *laravel.Middleware, cfg *config.Config) {
		middleware(m, cfg)
		m.Web.Remove(auth.Session[people.Admin]{})
	}
	laravel.Run(options)
}
