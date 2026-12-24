package named_test

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/packages"

	"github.com/mpyw/laravel-go-lint/internal/route/named"
)

// go vet gives a package the package facts of its direct imports alone, so the
// fact of a package must also have the routes that it imports only through
// another. The analyzer's own test can't tell, since its driver gives a package
// the facts of all that it imports.
func TestFactHasTheRoutesOfIndirectImports(t *testing.T) {
	dir, err := filepath.Abs("../../../testdata")
	if err != nil {
		t.Fatal(err)
	}
	pkgs, err := packages.Load(&packages.Config{Mode: packages.LoadAllSyntax, Dir: dir}, "example.com/app/route/named/feature")
	if err != nil {
		t.Fatal(err)
	}
	if packages.PrintErrors(pkgs) > 0 {
		t.Fatal("package feature doesn't build")
	}
	const routes = "example.com/app/route/named/routes"
	fact := factOf(t, pkgs[0])
	if !slices.ContainsFunc(fact.Packages, func(p named.Package) bool { return p.Path == routes && len(p.Routes) == 13 }) {
		t.Errorf("the fact of package feature is %+v, without the 13 routes of %s", fact, routes)
	}
}

// factOf runs the analyzer on a package of the fixtures as go vet does, after
// those that it imports.
func factOf(t *testing.T, pkg *packages.Package) *named.Fact {
	t.Helper()
	var direct []analysis.PackageFact
	for path, imported := range pkg.Imports {
		if strings.HasPrefix(path, "example.com/app/") {
			direct = append(direct, analysis.PackageFact{Package: imported.Types, Fact: factOf(t, imported)})
		}
	}
	exported := &named.Fact{}
	_, err := named.Analyzer.Run(&analysis.Pass{
		Analyzer:          named.Analyzer,
		Fset:              pkg.Fset,
		Files:             pkg.Syntax,
		Pkg:               pkg.Types,
		TypesInfo:         pkg.TypesInfo,
		ResultOf:          map[*analysis.Analyzer]any{inspect.Analyzer: inspector.New(pkg.Syntax)},
		AllPackageFacts:   func() []analysis.PackageFact { return direct },
		ExportPackageFact: func(fact analysis.Fact) { exported = fact.(*named.Fact) },
	})
	if err != nil {
		t.Fatal(err)
	}

	return exported
}

// A driver prints a fact with String, as analysistest does when it compares
// facts.
func TestFactPrintsItsCount(t *testing.T) {
	var f analysis.Fact = &named.Fact{Packages: []named.Package{{Routes: make([]named.Route, 2)}, {Routes: make([]named.Route, 1), Calls: make([]named.Call, 4)}}}
	f.AFact()
	if got, want := fmt.Sprint(f), "3 named routes, 4 calls"; got != want {
		t.Errorf("fmt.Sprint(fact) = %q, want %q", got, want)
	}
}
