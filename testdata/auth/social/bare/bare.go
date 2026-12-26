// Command bare makes no application, so it may be another program of one. The analyzer is
// silent on every login.
package main

import (
	"go.laravel.com"
	"go.laravel.com/auth/social"
	"go.laravel.com/web"

	"example.com/app/auth/social/logins"
)

func main() {
	_ = laravel.Routes{Web: logins.Routes}
}

// Own logs in here, where no route is asked for.
func Own(r *web.Request) *web.Response { return social.Redirect(r, "bitbucket") }
