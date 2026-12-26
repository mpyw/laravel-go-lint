package authsetup_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/mpyw/laravel-go-lint/authlookup"
	"github.com/mpyw/laravel-go-lint/authresult"
	"github.com/mpyw/laravel-go-lint/authsetup"
	"github.com/mpyw/laravel-go-lint/authuser"
	"github.com/mpyw/laravel-go-lint/cryptsetting"
	"github.com/mpyw/laravel-go-lint/modelcolumn"
	"github.com/mpyw/laravel-go-lint/socialprovider"
	"github.com/mpyw/laravel-go-lint/userpassword"
)

// TestTheApplicationsOfTheSkeleton runs the auth area's analyzers together on applications
// that are laid out as laravel new does it: main.go runs the options that package bootstrap
// returns, so what is wrong shows only across packages. One has a mistake of each check of
// a program, and one is right.
func TestTheApplicationsOfTheSkeleton(t *testing.T) {
	area := []*analysis.Analyzer{modelcolumn.Analyzer, authuser.Analyzer, authresult.Analyzer, authlookup.Analyzer, authsetup.Analyzer, userpassword.Analyzer, socialprovider.Analyzer, cryptsetting.Analyzer}
	together := &analysis.Analyzer{Name: "auth", Doc: "run the analyzers of the auth area", Run: func(pass *analysis.Pass) (any, error) {
		for _, a := range area {
			if _, err := a.Run(pass); err != nil {
				return nil, err
			}
		}

		return nil, nil
	}}
	for _, a := range area {
		together.Requires = append(together.Requires, a.Requires...)
	}
	dir, err := filepath.Abs("../testdata")
	if err != nil {
		t.Fatal(err)
	}
	analysistest.Run(t, dir, together, "example.com/app/auth/skeleton/...")
}
