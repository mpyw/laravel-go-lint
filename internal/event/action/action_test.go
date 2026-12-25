package action

import (
	"go/types"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/packages"

	"github.com/mpyw/laravel-go-lint/internal/framework"
)

func TestCarriersAreTheFrameworks(t *testing.T) {
	var want []string
	scope := framework.Root(t).Imports["go.laravel.com/slack"].Types.Scope()
	for _, name := range scope.Names() {
		structure, ok := scope.Lookup(name).Type().Underlying().(*types.Struct)
		if !ok || !scope.Lookup(name).Exported() {
			continue
		}
		for i := range structure.NumFields() {
			if types.TypeString(structure.Field(i).Type(), nil) == slack+"Action" {
				want = append(want, slack+name)
			}
		}
	}
	if !slices.Equal(carriers, want) {
		t.Errorf("the types with an Action are %v, not %v", want, carriers)
	}
}

// go vet gives a package the package facts of its direct imports alone, and stores each
// fact, which drops the position of an action. A package reports only in its own files.
func TestReportsAreInTheirPackage(t *testing.T) {
	dir, err := filepath.Abs("../../../testdata")
	if err != nil {
		t.Fatal(err)
	}
	pkgs, err := packages.Load(&packages.Config{Mode: packages.LoadAllSyntax, Dir: dir}, "example.com/app/event/clicked")
	if err != nil {
		t.Fatal(err)
	}
	if packages.PrintErrors(pkgs) > 0 {
		t.Fatal("package clicked doesn't build")
	}
	lists := map[types.Object]*ListFact{}
	fact, reports := run(t, pkgs[0], lists)
	fact.AFact()
	new(ListFact).AFact()
	if !slices.ContainsFunc(fact.Packages, func(p Package) bool { return strings.HasSuffix(p.Path, "/actions") && p.Names != nil }) {
		t.Errorf("the fact is %+v, without what the package that declares the actions says", fact)
	}
	if len(reports) != 7 {
		t.Errorf("there are %d reports, not 7: %v", len(reports), reports)
	}
	for _, d := range reports {
		if name := filepath.Base(pkgs[0].Fset.Position(d.Pos).Filename); name != "clicked.go" {
			t.Errorf("%s has the report %q", name, d.Message)
		}
	}
}

// run runs the analyzer on a package of the fixtures as go vet does, after those that it
// imports.
func run(t *testing.T, pkg *packages.Package, lists map[types.Object]*ListFact) (*Fact, Reports) {
	t.Helper()
	var direct []analysis.PackageFact
	for path, imported := range pkg.Imports {
		if strings.HasPrefix(path, "example.com/app/") {
			fact, _ := run(t, imported, lists)
			for i := range fact.Packages {
				for j := range fact.Packages[i].Used {
					fact.Packages[i].Used[j].at = nil
				}
			}
			direct = append(direct, analysis.PackageFact{Package: imported.Types, Fact: fact})
		}
	}
	exported := &Fact{}
	reports, err := Analyzer.Run(&analysis.Pass{
		Analyzer:          Analyzer,
		Fset:              pkg.Fset,
		Files:             pkg.Syntax,
		Pkg:               pkg.Types,
		TypesInfo:         pkg.TypesInfo,
		ResultOf:          map[*analysis.Analyzer]any{inspect.Analyzer: inspector.New(pkg.Syntax)},
		AllPackageFacts:   func() []analysis.PackageFact { return direct },
		ExportPackageFact: func(fact analysis.Fact) { exported = fact.(*Fact) },
		ExportObjectFact:  func(v types.Object, fact analysis.Fact) { lists[v] = fact.(*ListFact) },
		ImportObjectFact: func(v types.Object, fact analysis.Fact) bool {
			if lists[v] == nil {
				return false
			}
			*fact.(*ListFact) = *lists[v]

			return true
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	return exported, reports.(Reports)
}
