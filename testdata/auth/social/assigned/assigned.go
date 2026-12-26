// Command assigned adds a provider to its options after it makes them. The analyzer is
// silent on every login.
package main

import (
	"go.laravel.com"
	"go.laravel.com/auth/social"
	"go.laravel.com/web"

	"example.com/app/auth/social/handlers"
)

func main() {
	options := handlers.Options()
	options.SocialProviders["bitbucket"] = social.OAuth2{User: social.UserInfo("https://bitbucket.org/userinfo")}
	app, err := laravel.New(options)
	_, _ = app, err
}

// Own logs in here, where no route is asked for.
func Own(r *web.Request) *web.Response { return social.Redirect(r, "bitbucket") }
