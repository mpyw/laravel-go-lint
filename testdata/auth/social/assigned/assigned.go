// Command assigned adds a provider to its options after it makes them. The analyzer is
// silent on every login.
package main

import (
	"go.laravel.com"
	"go.laravel.com/auth/social"

	"example.com/app/auth/social/handlers"
	"example.com/app/auth/social/logins"
)

func main() {
	options := handlers.Options()
	options.SocialProviders["bitbucket"] = social.OAuth2{User: social.UserInfo("https://bitbucket.org/userinfo")}
	app, err := laravel.New(options)
	_, _ = app, err
	_ = laravel.Routes{Web: logins.Routes}
}
