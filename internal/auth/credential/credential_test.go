package credential_test

import (
	"go/types"
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/checker"
	"golang.org/x/tools/go/packages"

	"github.com/mpyw/laravel-go-lint/internal/auth/credential"
)

// TestFacts reads each type of package facts.
func TestFacts(t *testing.T) {
	dir, err := filepath.Abs("../../../testdata")
	if err != nil {
		t.Fatal(err)
	}
	pkgs, err := packages.Load(&packages.Config{Mode: packages.LoadAllSyntax, Dir: dir}, "example.com/app/auth/credential/facts")
	if err != nil {
		t.Fatal(err)
	}
	graph, err := checker.Analyze([]*analysis.Analyzer{credential.Analyzer}, pkgs, nil)
	if err != nil {
		t.Fatal(err)
	}
	root := graph.Roots[0]
	if root.Err != nil {
		t.Fatal(root.Err)
	}
	facts := root.Result.(*credential.Facts)
	scope := root.Package.Types.Scope()
	// The field that each method returns, "" for one that does more.
	returned := map[string][2]string{
		"direct": {"password", ""}, "checked": {"", "token"}, "other": {"", ""}, "nested": {"", ""}, "looped": {"", ""},
		"converted": {"", ""}, "mismatched": {"", ""}, "unpointed": {"", ""}, "long": {"", ""}, "pointer": {"", ""},
	}
	for name, want := range returned {
		named := scope.Lookup(name).Type()
		for i, method := range []string{credential.Password, credential.Token} {
			if types.NewMethodSet(named).Lookup(nil, method) == nil {
				continue
			}
			got := ""
			if field, ok := facts.Field(named, method); ok {
				got = field.Var().Name()
			}
			if got != want[i] {
				t.Errorf("%s.%s returns the field %q, want %q", name, method, got, want[i])
			}
		}
	}
	// The fields that a pointer method of each type may set.
	for name, sets := range map[string][]bool{"filled": {true, true, false}, "reset": {true, true, true}, "read": {false, false, false}, "ruled": {false, false, false}} {
		for i, field := range []string{"Name", "Email", "Password"} {
			if got := facts.MaySet(scope.Lookup(name).Type(), field); got != sets[i] {
				t.Errorf("a method of %s may set %s: %t", name, field, got)
			}
		}
	}
}
