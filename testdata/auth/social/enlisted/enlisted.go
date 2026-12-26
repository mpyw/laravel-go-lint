// Package enlisted lists the types of package shared as packages, where they are reported.
package enlisted

import (
	"go.laravel.com"

	"example.com/app/auth/social/shared"
)

// Options lists one itself, and one in a package.
func Options() laravel.Options {
	return laravel.Options{Packages: []laravel.Package{
		&shared.Enterprise{}, // want `the social provider name "github" is Laravel's: give the package's provider a name of its own(?<hint> \(the name is at example\.com/app/auth/social/shared/shared\.go:17\))$`
		Bundle{},
	}}
}

// Bundle is a package of two.
type Bundle struct{}

// Register adds the package, which the framework runs once.
func (Bundle) Register(app *laravel.Registrar) error {
	bundled := shared.Bundled{}
	app.Packages(bundled) // want `the social provider name "google" is Laravel's: give the package's provider a name of its own(?<hint> \(the name is at example\.com/app/auth/social/shared/shared\.go:27\))$`
	app.Packages(bundled)

	return nil
}
