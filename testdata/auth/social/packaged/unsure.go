package packaged

import (
	"go.laravel.com"
	"go.laravel.com/auth/social"
)

// Unknown adds providers whose names or values aren't seen. The analyzer is silent on them.
type Unknown struct {
	Name     social.Provider
	Provider social.OAuth2
}

// Register adds the providers.
func (u Unknown) Register(app *laravel.Registrar) error {
	app.SocialProvider(u.Name, social.OAuth2{})
	app.SocialProvider("gitlab", u.Provider)

	return nil
}

// Held makes the call on a registrar that it holds, which may be the application's.
type Held struct{ app *laravel.Registrar }

// Register adds the provider.
func (h Held) Register(app *laravel.Registrar) error {
	h.app = app
	h.app.SocialProvider("github", Gitlab)

	return nil
}

// Quiet has a method named Register that isn't a laravel.Package's.
type Quiet struct{}

// Register adds the provider.
func (Quiet) Register(app *laravel.Registrar) {
	app.SocialProvider("github", Gitlab)
}
