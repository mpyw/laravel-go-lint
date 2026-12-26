// Command dynamic has a package that adds a provider under a name that isn't a constant.
// The analyzer is silent on every login.
package main

import (
	"os"

	"go.laravel.com"
	"go.laravel.com/auth/social"

	"example.com/app/auth/social/logins"
)

type tenant struct{}

func (tenant) Register(app *laravel.Registrar) error {
	app.SocialProvider(social.Provider(os.Getenv("SSO")), social.OAuth2{User: social.UserInfo("https://sso.example.com/userinfo")})

	return nil
}

func main() {
	app, err := laravel.New(laravel.Options{Packages: []laravel.Package{tenant{}}, SocialProviders: map[social.Provider]social.OAuth2{
		social.Provider(os.Getenv("OTHER_SSO")): {User: social.UserInfo("https://sso.example.com/userinfo")},
	}})
	_, _ = app, err
	_ = laravel.Routes{Web: logins.Routes}
}
