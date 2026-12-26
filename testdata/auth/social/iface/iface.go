// Command iface adds its providers through an interface that the registrar implements. The
// analyzer is silent on every login.
package main

import (
	"go.laravel.com"
	"go.laravel.com/auth/social"

	"example.com/app/auth/social/logins"
)

type providers interface {
	SocialProvider(name social.Provider, provider social.OAuth2)
}

func add(p providers) {
	p.SocialProvider("bitbucket", social.OAuth2{User: social.UserInfo("https://bitbucket.org/userinfo")})
}

func main() {
	app, err := laravel.New(laravel.Options{Users: []laravel.UserProvider{}, Register: func(app *laravel.Registrar) error {
		add(app)

		return nil
	}})
	_, _ = app, err
	_ = laravel.Routes{Web: logins.Routes}
}
