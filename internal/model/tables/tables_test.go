package tables_test

import (
	"fmt"
	"testing"

	"golang.org/x/tools/go/analysis"

	"github.com/mpyw/laravel-go-lint/internal/model/tables"
)

// A driver prints a fact with String, as analysistest does when it
// compares facts.
func TestFactPrintsItsTable(t *testing.T) {
	var f analysis.Fact = &tables.Fact{Table: "posts"}
	f.AFact()
	if got, want := fmt.Sprint(f), "table posts"; got != want {
		t.Errorf("fmt.Sprint(fact) = %q, want %q", got, want)
	}
}
