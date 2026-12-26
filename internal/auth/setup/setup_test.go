package setup_test

import (
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis"

	"github.com/mpyw/laravel-go-lint/authsetup"
	"github.com/mpyw/laravel-go-lint/internal/auth/application"
	"github.com/mpyw/laravel-go-lint/internal/auth/setup"
	"github.com/mpyw/laravel-go-lint/internal/program/vetted"
	"github.com/mpyw/laravel-go-lint/modelcolumn"
	"github.com/mpyw/laravel-go-lint/socialprovider"
)

// The drivers never call AFact.
func TestFacts(*testing.T) {
	new(setup.Fact).AFact()
	new(application.Fact).AFact()
}

// go vet gives a package the facts of its direct imports alone. Package main imports only
// bootstrap, and still has to see the guards, the models, and the handlers below it.
func TestTheOptionsOfAnotherPackageUnderGoVet(t *testing.T) {
	const command = "auth/skeleton/vetted"
	sources := map[string]string{command: `package main

import (
	"go.laravel.com"

	"example.com/app/auth/skeleton/mistaken/bootstrap"
)

func main() { laravel.Run(bootstrap.Options()) }
`}
	for analyzer, words := range map[*analysis.Analyzer][]string{
		modelcolumn.Analyzer:    {`no column "email"`, `no column "handel"`, `no column "id"`},
		authsetup.Analyzer:      {"has no MarkEmailAsVerified method"},
		socialprovider.Analyzer: {`for the provider "GitLab"`},
	} {
		got := vetted.Messages(t, analyzer, "example.com/app", sources)[command]
		if len(got) != len(words) {
			t.Errorf("%s reports %q, not %d mistakes", analyzer.Name, got, len(words))
			continue
		}
		for i, want := range words {
			if !strings.Contains(got[i], want) {
				t.Errorf("%s reports %q, without %s", analyzer.Name, got[i], want)
			}
		}
	}
}
