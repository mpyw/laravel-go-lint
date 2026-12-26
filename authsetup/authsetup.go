// Package authsetup defines an analyzer that reports the guards and the user providers that
// a program sets up, and that auth can't use as they are set up.
package authsetup

import (
	"slices"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/auth/setup"
	"github.com/mpyw/laravel-go-lint/internal/auth/twice"
)

// Analyzer reports two guards of which only one is left, two providers of one user type,
// and providers that can't store the verification of an email address.
var Analyzer = &analysis.Analyzer{
	Name:     "authsetup",
	Doc:      "report two auth.Session middleware of different user types in one stack, two providers of one user type in Options.Users, and a provider without MarkEmailAsVerified for a user type that auth.VerifyEmail is called with",
	URL:      "https://mpyw.github.io/laravel-go-lint/auth/#authsetup",
	Requires: []*analysis.Analyzer{inspect.Analyzer, setup.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		twice.Run(pass)
		reports := pass.ResultOf[setup.Analyzer].(setup.Reports)
		for _, d := range slices.Concat(reports.Guards, reports.Verifications) {
			pass.Report(d)
		}

		return nil, nil
	},
}
