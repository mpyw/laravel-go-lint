package services_test

import (
	"fmt"
	"testing"

	"golang.org/x/tools/go/analysis"

	"github.com/mpyw/laravel-go-lint/internal/app/services"
)

// A driver prints a fact with String, as analysistest does when it compares
// facts.
func TestFactPrintsItsTypes(t *testing.T) {
	var f analysis.Fact = &services.Fact{Asked: []string{"*shop.Services"}, Registered: []string{"shop.Services"}}
	f.AFact()
	if got, want := fmt.Sprint(f), `asks for ["*shop.Services"], registers ["shop.Services"]`; got != want {
		t.Errorf("fmt.Sprint(fact) = %q, want %q", got, want)
	}
}
