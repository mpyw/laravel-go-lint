// Package userpassword defines an analyzer of the password of a user that auth logs in:
// one that a model stores as a form gave it, so that no login matches it, and one that a
// JSON response sends to the browser with the remember token.
package userpassword

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/auth/credential"
	"github.com/mpyw/laravel-go-lint/internal/auth/exposed"
	"github.com/mpyw/laravel-go-lint/internal/auth/login"
	"github.com/mpyw/laravel-go-lint/internal/auth/stored"
)

// Analyzer reports the passwords that are stored as they were typed, and the hashes that a
// response sends.
var Analyzer = &analysis.Analyzer{
	Name:     "userpassword",
	Doc:      "report a user's password that a model stores as a form gave it, without hash.Make, and a password hash or remember token that web.JSON or an Inertia prop sends, since its field has no json:\"-\" tag",
	URL:      "https://mpyw.github.io/laravel-go-lint/latest/auth/#userpassword",
	Requires: []*analysis.Analyzer{inspect.Analyzer, credential.Analyzer, login.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		facts := pass.ResultOf[credential.Analyzer].(*credential.Facts)
		stored.Run(pass, facts)
		exposed.Run(pass, facts, pass.ResultOf[login.Analyzer].(login.Lacks))

		return nil, nil
	},
}
