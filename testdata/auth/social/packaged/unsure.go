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

// Registerer is what an application may give its Options.Register from.
type Registerer interface {
	Register(app *laravel.Registrar) error
}

// Replacing is given to an application through an interface.
type Replacing struct{}

// Register replaces Laravel's GitHub.
func (Replacing) Register(app *laravel.Registrar) error {
	app.SocialProvider("github", Gitlab)

	return nil
}

// Through gives the method of any type.
func Through(r Registerer) laravel.Options { return laravel.Options{Register: r.Register} }

// Either is a package, and the Options.Register of the application when it has Own.
type Either struct{ Own bool }

// Register replaces Laravel's providers only for the application.
func (e Either) Register(app *laravel.Registrar) error {
	if e.Own {
		app.SocialProvider("google", Gitlab)
	}
	if !e.Own {
		return nil
	}
	app.SocialProvider("github", Gitlab)

	return nil
}

// Jumping is one too.
type Jumping struct{ Own bool }

// Register leaves out the provider with a goto.
func (j Jumping) Register(app *laravel.Registrar) error {
	func() { return }()
	if !j.Own {
		goto end
	}
	app.SocialProvider("github", Gitlab)
end:
	return nil
}

// Both lists the two as packages.
func Both() laravel.Options {
	return laravel.Options{Register: Either{Own: true}.Register, Packages: []laravel.Package{Either{}, Jumping{}}}
}

// name is empty in this build.
const name = ""

// Unset asks first whether the build has a provider.
type Unset struct{}

// Register adds the provider.
func (Unset) Register(app *laravel.Registrar) error {
	if name != "" {
		app.SocialProvider(name, Gitlab)
	}

	return nil
}
