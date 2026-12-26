// Package handlers is an application with social providers.
package handlers

import (
	"go.laravel.com"
	"go.laravel.com/auth/social"

	"example.com/app/auth/social/logins"
)

// Provider is a package that adds the provider okta.
type Provider struct{}

// Register adds it.
func (Provider) Register(app *laravel.Registrar) error {
	app.SocialProvider("okta", social.OAuth2{ClientID: "id", AuthorizeURL: "https://okta.example.com/authorize", User: social.UserInfo("https://okta.example.com/userinfo")})

	return nil
}

// Options is the application.
func Options() laravel.Options {
	return laravel.Options{
		Packages: []laravel.Package{Provider{}},
		Routes:   laravel.Routes{Web: logins.Routes},
		SocialProviders: map[social.Provider]social.OAuth2{
			"gitlab": {ClientID: "id", AuthorizeURL: "https://gitlab.com/oauth/authorize", User: social.UserInfo("https://gitlab.com/oauth/userinfo")},
		},
	}
}
