package exclusion_test

import (
	"testing"

	"golang.org/x/tools/go/analysis"

	"github.com/mpyw/laravel-go-lint/internal/route/exclusion"
)

// A driver prints a fact with String, as analysistest does when it compares
// it with a want.
func TestFactPrintsItsCounts(t *testing.T) {
	var fact analysis.Fact = &exclusion.Fact{Packages: []exclusion.Package{{Uses: []string{"TrimStrings"}, Excluded: []exclusion.Exclusion{{}, {}}}}}
	fact.AFact()
	if got := fact.(*exclusion.Fact).String(); got != "1 uses of global middleware, 2 exclusions" {
		t.Error(got)
	}
}
