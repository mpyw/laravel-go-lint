// Package replacing gives an application a Register method of another package, which may
// replace Laravel's providers. The analyzer is silent.
package replacing

import (
	"go.laravel.com"

	"example.com/app/auth/social/packaged"
	"example.com/app/auth/social/shared"
)

// Options gives the method.
func Options() laravel.Options {
	return laravel.Options{Register: shared.App{}.Register}
}

// Listed lists packages whose types aren't seen.
func Listed(packages []laravel.Package, first laravel.Package) laravel.Options {
	return laravel.Options{Packages: append(packages, []laravel.Package{first, nil}...)}
}

// Again lists a package that its own package lists too, where it is reported.
func Again() laravel.Options {
	return laravel.Options{Packages: []laravel.Package{packaged.Taken{}}}
}
