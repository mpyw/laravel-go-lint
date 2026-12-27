// Package authconfig defines an analyzer that reports the guards, the user providers, and the
// social login providers that a program sets up, and that auth can't use as they are set up,
// the user types whose two-factor methods auth doesn't find, the logins with a social
// provider that nothing in the program registers, and the calls that need personal access tokens
// or a session, which the application doesn't have there.
package authconfig

import (
	"slices"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/auth/lacking"
	"github.com/mpyw/laravel-go-lint/internal/auth/register"
	"github.com/mpyw/laravel-go-lint/internal/auth/setup"
	"github.com/mpyw/laravel-go-lint/internal/auth/twice"
	"github.com/mpyw/laravel-go-lint/internal/auth/twofactor"
	"github.com/mpyw/laravel-go-lint/internal/auth/unregistered"
)

// Analyzer reports two guards of which only one is left, two providers of one user type,
// providers that can't store the verification of an email address, the two-factor methods of
// a user type that only its pointer has, the social login providers that laravel.New refuses,
// the logins with one that nothing registers, and the calls that need tokens or a session where
// there are none.
var Analyzer = &analysis.Analyzer{
	Name:     "authconfig",
	Doc:      "report two auth.Session middleware of different user types in one stack, two providers of one user type in Options.Users, a provider without MarkEmailAsVerified for a user type that auth.VerifyEmail is called with, a user type whose TwoFactorCredentials or TwoFactorAccount has a pointer receiver, so that no login asks for a code, a social login provider that (*laravel.Registrar).SocialProvider adds with an empty name, without a User function, or, in a package, with the name of one of Laravel's, all of which laravel.New refuses, a social.Redirect or social.User with a constant provider that nothing registers, which answers 404, an auth.CreateToken in an application that doesn't turn personal access tokens on, or has them for another user type, and an auth.Attempt or the like on an API route, which has no session",
	URL:      "https://mpyw.github.io/laravel-go-lint/latest/auth/#authconfig",
	Requires: []*analysis.Analyzer{inspect.Analyzer, setup.Analyzer, register.Analyzer, unregistered.Analyzer, lacking.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		twice.Run(pass)
		reports := pass.ResultOf[setup.Analyzer].(setup.Reports)
		for _, d := range slices.Concat(reports.Guards, reports.Verifications) {
			pass.Report(d)
		}
		twofactor.Run(pass)
		register.Run(pass)
		unregistered.Run(pass)
		lacking.Run(pass)

		return nil, nil
	},
}
