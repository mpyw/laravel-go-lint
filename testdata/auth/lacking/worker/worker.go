// Command worker runs jobs, which may look users up, and has the routes for the URLs in its
// mails. It answers no request, so the analyzer is silent.
package main

import (
	"go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"example.com/app/auth/guards/people"
	"example.com/app/auth/lacking/calls"
)

func main() {
	laravel.Run(laravel.Options{
		Users: []laravel.UserProvider{laravel.Users(auth.ModelUsers[people.User]{})},
		Routes: laravel.Routes{
			Web: func(route *routing.Router, _ *config.Config) { route.Post("/token", calls.Issue) },
			API: func(route *routing.Router, _ *config.Config) { route.Post("/in", calls.Enter) },
		},
	})
}
