// Command built makes its providers in a function, whose names aren't seen. The analyzer
// is silent on every login.
package main

import (
	"go.laravel.com"
	"go.laravel.com/auth/social"

	"example.com/app/auth/social/logins"
)

func providers() map[social.Provider]social.OAuth2 { return nil }

// None adds no provider of its own.
var None = laravel.Options{SocialProviders: nil}

func main() {
	app, err := laravel.New(laravel.Options{SocialProviders: providers()})
	_, _ = app, err
	_ = laravel.Routes{Web: logins.Routes}
}
