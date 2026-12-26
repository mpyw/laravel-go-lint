package packaged_test

import (
	"testing"

	"go.laravel.com"
	"go.laravel.com/auth/social"
)

// A test may add a provider that the framework refuses, to see that it does.
func TestRefused(t *testing.T) {
	_ = laravel.Options{Register: func(app *laravel.Registrar) error {
		app.SocialProvider("", social.OAuth2{})

		return nil
	}}
}
