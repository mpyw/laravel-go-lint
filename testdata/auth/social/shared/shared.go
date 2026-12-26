// Package shared has types with a Register method that other packages list as packages, or
// give to an application of their own.
package shared

import (
	"go.laravel.com"
	"go.laravel.com/auth/social"
)

var provider = social.OAuth2{ClientID: "id", User: social.UserInfo("https://git.example.com/userinfo")}

// Enterprise is listed as a package by package enlisted.
type Enterprise struct{}

// Register adds a provider with the name of Laravel's.
func (*Enterprise) Register(app *laravel.Registrar) error {
	app.SocialProvider("github", provider)

	return nil
}

// Bundled is listed by a package of package enlisted.
type Bundled struct{}

// Register adds the provider.
func (Bundled) Register(app *laravel.Registrar) error {
	app.SocialProvider(social.Google, provider)

	return nil
}

// App is only the application's Options.Register, in package replacing.
type App struct{}

// Register replaces Laravel's.
func (App) Register(app *laravel.Registrar) error {
	app.SocialProvider("github", provider)

	return nil
}
