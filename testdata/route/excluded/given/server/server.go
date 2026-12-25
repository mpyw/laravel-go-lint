// Command server gives its options a function that moves a global middleware.
package main

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/middleware"

	"example.com/app/route/excluded/given/bootstrap"
)

func main() {
	_ = bootstrap.New(func(m *laravel.Middleware, _ *config.Config) {
		m.Remove(middleware.TrimStrings{})
		m.Web.Prepend(middleware.TrimStrings{})
	})
}
