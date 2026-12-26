package register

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
