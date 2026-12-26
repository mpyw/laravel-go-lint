// Package socialprovider defines an analyzer that reports the mistakes in the social login
// providers of go.laravel.com/auth/social: a provider that a package adds with a name or a
// value that laravel.New refuses, in the framework's words, and, in our words, a login with
// a provider that nothing in the program registers, which answers 404.
package socialprovider

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/auth/register"
	"github.com/mpyw/laravel-go-lint/internal/auth/unregistered"
)

// Analyzer reports the social login providers that laravel.New refuses, and the logins with
// one that nothing registers.
var Analyzer = &analysis.Analyzer{
	Name:     "socialprovider",
	Doc:      "report the social login providers of go.laravel.com/auth/social that fail: a provider that (*laravel.Registrar).SocialProvider adds with an empty name, without a User function, or, in a package, with the name of one of Laravel's, all of which laravel.New refuses, and a social.Redirect or social.User with a constant provider that nothing registers, which answers 404",
	URL:      "https://mpyw.github.io/laravel-go-lint/auth/#socialprovider",
	Requires: []*analysis.Analyzer{inspect.Analyzer, unregistered.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		register.Run(pass)
		unregistered.Run(pass)

		return nil, nil
	},
}
