package credential_test

import (
	"go/types"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/checker"
	"golang.org/x/tools/go/packages"

	"github.com/mpyw/laravel-go-lint/internal/auth/credential"
)

// analyze gives what the analyzer finds in a package of the fixtures.
func analyze(t *testing.T, path string) *checker.Action {
	t.Helper()
	dir, err := filepath.Abs("../../../testdata")
	if err != nil {
		t.Fatal(err)
	}
	pkgs, err := packages.Load(&packages.Config{Mode: packages.LoadAllSyntax, Dir: dir}, path)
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

	return root
}

// TestFactsOfUsersAlone checks that a user's methods have facts without an import of the
// framework, and that those of the framework and of the standard library have none: each
// package gets a copy of all of them, which made a run many times as long.
func TestFactsOfUsersAlone(t *testing.T) {
	root := analyze(t, "example.com/app/auth/credential/bare")
	rename, _, _ := types.LookupFieldOrMethod(root.Package.Types.Scope().Lookup("Member").Type(), true, root.Package.Types, "Rename")
	if root.Result.(*credential.Facts).SetsField(rename.(*types.Func), "Password") {
		t.Error("Rename may set Password")
	}
	for _, f := range analyze(t, "example.com/app/auth/credential/facts").AllObjectFacts() {
		if _, sets := f.Fact.(*credential.Sets); sets && !strings.HasPrefix(f.Object.Pkg().Path(), "example.com/app/") {
			t.Fatalf("%s has a fact", f.Object)
		}
	}
}

// TestFacts reads each type of package facts.
func TestFacts(t *testing.T) {
	root := analyze(t, "example.com/app/auth/credential/facts")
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
	for name, sets := range map[string][]bool{"filled": {true, true, false}, "reset": {true, true, true}, "read": {false, false, false}, "ruled": {false, false, false}, "cleared": {true, true, true}} {
		for i, field := range []string{"Name", "Email", "Password"} {
			if got := maySet(facts, scope.Lookup(name).Type(), field); got != sets[i] {
				t.Errorf("a method of %s may set %s: %t", name, field, got)
			}
		}
	}
	// What a method sets in a field of a field, itself or by another method.
	for field, sets := range map[string]bool{"user": true, "spare": true, "Name": true, "Password": false} {
		if got := maySet(facts, scope.Lookup("logins").Type(), field); got != sets {
			t.Errorf("a method of logins may set %s: %t", field, got)
		}
	}
	if !facts.SetsField(types.NewFunc(0, nil, "Hide", nil), "Password") {
		t.Error("a method without a fact sets nothing")
	}
	for name, want := range map[string]credential.Rules{
		"required":  {Required: []string{"Name", "Email"}, Odd: []string{"Email"}},
		"panicking": {Unknown: true},
		"looping":   {Unknown: true},
		"ruled":     {Unknown: true},
		"read":      {},
	} {
		if got := facts.Rules(scope.Lookup(name).Type()); !reflect.DeepEqual(*got, want) {
			t.Errorf("the rules of %s are %+v, want %+v", name, *got, want)
		}
	}
	for _, fact := range credential.Analyzer.FactTypes {
		fact.AFact()
	}
}

// maySet reports whether a method of *t may set the field name.
func maySet(facts *credential.Facts, t types.Type, name string) bool {
	for method := range types.NewMethodSet(types.NewPointer(t)).Methods() {
		if facts.SetsField(method.Obj().(*types.Func), name) {
			return true
		}
	}

	return false
}
