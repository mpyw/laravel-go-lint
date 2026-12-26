// Package packaged adds social login providers in the Register methods of packages, some of
// which laravel.New refuses.
package packaged

import (
	"go.laravel.com"
	"go.laravel.com/auth/social"
)

// Gitlab is a provider that the framework takes.
var Gitlab = social.OAuth2{ClientID: "id", User: social.UserInfo("https://gitlab.com/oauth/userinfo")}

// Taken takes the name of one of Laravel's providers.
type Taken struct{}

// Register adds the provider.
func (Taken) Register(app *laravel.Registrar) error {
	app.SocialProvider("github", Gitlab)               // want `the social provider name "github" is Laravel's: give the package's provider a name of its own`
	app.SocialProvider(social.Google, social.OAuth2{}) // want `the social provider name "google" is Laravel's: give the package's provider a name of its own`
	app.SocialProvider(social.Microsoft, Gitlab)       // want `the social provider name "microsoft" is Laravel's: give the package's provider a name of its own`

	return nil
}

// Nameless adds a provider without a name.
type Nameless struct{}

// Register adds the provider.
func (*Nameless) Register(app *laravel.Registrar) error {
	app.SocialProvider("", Gitlab) // want `the social provider name "" is Laravel's: give the package's provider a name of its own(?<hint> \(the name is empty: give the provider one\))$`

	return nil
}

// Userless adds providers without a User function.
type Userless struct{}

// Register adds the providers.
func (Userless) Register(app *laravel.Registrar) error {
	app.SocialProvider("gitlab", social.OAuth2{ClientID: "id"})                        // want `the social provider gitlab has no User function: set User, such as to social\.UserInfo with the provider's user info URL`
	app.SocialProvider("okta", social.OAuth2{User: nil})                               // want `the social provider okta has no User function: set User, such as to social\.UserInfo with the provider's user info URL`
	app.SocialProvider("gitea", social.OAuth2{"a", "t", nil, "id", "secret", "", nil}) // want `the social provider gitea has no User function: set User, such as to social\.UserInfo with the provider's user info URL`

	return nil
}

// Named adds providers that the framework takes.
type Named struct{}

// Register adds the providers.
func (Named) Register(app *laravel.Registrar) error {
	app.SocialProvider("gitlab", social.OAuth2{User: social.UserInfo("https://gitlab.com/oauth/userinfo")})
	app.SocialProvider("gitea", social.OAuth2{"a", "t", nil, "id", "secret", "", social.UserInfo("https://gitea.com/userinfo")})

	return nil
}

// Own is the application's Options.Register, which may replace Laravel's providers.
func Own() laravel.Options {
	return laravel.Options{Register: func(app *laravel.Registrar) error {
		app.SocialProvider("github", Gitlab)

		return nil
	}}
}

// Handed is a type whose Register is the application's Options.Register.
type Handed struct{}

// Register replaces Laravel's GitHub.
func (Handed) Register(app *laravel.Registrar) error {
	app.SocialProvider("github", Gitlab)

	return nil
}

// OwnMethod gives the method of Handed as Options.Register.
func OwnMethod() laravel.Options {
	return laravel.Options{Register: Handed{}.Register}
}

// Helper is called by the application's Options.Register too.
func Helper(app *laravel.Registrar) {
	app.SocialProvider("github", Gitlab)
}

// Helped gives Options.Register a function that calls Helper.
func Helped() laravel.Options {
	return laravel.Options{Register: func(app *laravel.Registrar) error {
		Helper(app)

		return nil
	}}
}

// Refused lists the packages that take the names of Laravel's providers.
func Refused() laravel.Options {
	return laravel.Options{Packages: []laravel.Package{Taken{}}}
}
