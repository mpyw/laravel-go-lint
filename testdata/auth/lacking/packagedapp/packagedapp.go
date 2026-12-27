// Command packagedapp has the tokens of package packaged. The analyzer is silent.
package main

import (
	"go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"example.com/app/auth/guards/people"
	"example.com/app/auth/lacking/calls"
	"example.com/app/auth/lacking/packaged"
)

func main() {
	laravel.Run(laravel.Options{
		Packages: []laravel.Package{packaged.Tokens{}},
		Routes:   laravel.Routes{API: api},
		Middleware: func(m *laravel.Middleware, _ *config.Config) {
			m.Web.Append(auth.Session[people.User]{})
		},
	})
}

func api(route *routing.Router, _ *config.Config) {
	route.Post("/issue", calls.Issue)
	route.Post("/in", calls.SignIn)
}
