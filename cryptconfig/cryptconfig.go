// Package cryptconfig defines an analyzer that reports the constant settings of
// go.laravel.com/hash and go.laravel.com/crypt that the framework refuses: the rounds of a
// hash.Hasher that bcrypt doesn't take, and the names of ciphers and the keys that
// crypt.ParseCipher and crypt.New return an error for. No report shows a key.
package cryptconfig

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/auth/setting"
)

// Analyzer reports the constant settings of hash and crypt that the framework refuses.
var Analyzer = &analysis.Analyzer{
	Name:     "cryptconfig",
	Doc:      "report the constant settings of go.laravel.com/hash and go.laravel.com/crypt that fail on each run: a hash.Hasher whose Rounds is below 4 or above 31, whose Make returns an error, a name that crypt.ParseCipher doesn't know, and a key that crypt.New refuses, such as one of the wrong length for its cipher",
	URL:      "https://mpyw.github.io/laravel-go-lint/latest/auth/#cryptconfig",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		setting.Run(pass)

		return nil, nil
	},
}
