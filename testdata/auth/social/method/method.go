// Command method takes the method that adds a provider as a value, whose calls aren't
// seen. The analyzer is silent on every login.
package main

import (
	"go.laravel.com"
	"go.laravel.com/auth/social"

	"example.com/app/auth/social/logins"
)

func main() {
	app, err := laravel.New(laravel.Options{Users: []laravel.UserProvider{}, Register: func(app *laravel.Registrar) error {
		add := app.SocialProvider
		add("bitbucket", social.OAuth2{User: social.UserInfo("https://bitbucket.org/userinfo")})

		return nil
	}})
	_, _ = app, err
	_ = laravel.Routes{Web: logins.Routes}
}
