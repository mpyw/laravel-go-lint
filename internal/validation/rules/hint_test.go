// These tests are of the hints of rules.go, so they join its namespace.
//
//declscope:namespace rules

package rules

import (
	"go/token"
	"go/types"
	"testing"

	"golang.org/x/tools/go/analysis"
)

// TestRulesHintNamesNoStructOfAnotherModule gives rulesHint a struct without a name, as a
// field of another module's struct may point to. No package that the fixtures import has
// such a field.
func TestRulesHintNamesNoStructOfAnotherModule(t *testing.T) {
	pass := &analysis.Pass{Pkg: types.NewPackage("example.com/app", "app")}
	for path, want := range map[string]string{
		"example.com/app": "declare that struct as a type, with a Rules method that gives these rules",
		"example.com/lib": "",
	} {
		city := types.NewField(token.NoPos, types.NewPackage(path, "p"), "City", types.Typ[types.String], false)
		if got := rulesHint(pass, types.NewStruct([]*types.Var{city}, nil)); got != want {
			t.Errorf("rulesHint of a struct of %s is %q, want %q", path, got, want)
		}
	}
}
