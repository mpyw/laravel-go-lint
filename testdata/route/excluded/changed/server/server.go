// Command server moves a global middleware to the web group of its options.
package main

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/middleware"

	"example.com/app/route/excluded/changed/bootstrap"
)

func main() {
	o := bootstrap.Options()
	o.Middleware = func(m *laravel.Middleware, _ *config.Config) {
		m.Remove(middleware.TrimStrings{})
		m.Web.Prepend(middleware.TrimStrings{})
	}
	_ = o
}
