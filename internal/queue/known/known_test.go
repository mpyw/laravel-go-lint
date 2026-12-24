package known_test

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/packages"

	"github.com/mpyw/laravel-go-lint/internal/queue/boot"
	"github.com/mpyw/laravel-go-lint/internal/queue/known"
)

// go vet gives a package the package facts of its direct imports alone, so the fact of
// a package must also have the dispatches that it imports only through another. The
// analyzer's own test can't tell, since its driver gives a package the facts of all
// that it imports.
func TestFactHasTheDispatchesOfIndirectImports(t *testing.T) {
	dir, err := filepath.Abs("../../../testdata")
	if err != nil {
		t.Fatal(err)
	}
	const sender, site = "example.com/app/queue/unknown/sender", "example.com/app/queue/unknown/site"
	pkgs, err := packages.Load(&packages.Config{Mode: packages.LoadAllSyntax, Dir: dir}, site)
	if err != nil {
		t.Fatal(err)
	}
	if packages.PrintErrors(pkgs) > 0 {
		t.Fatal("package site doesn't build")
	}
	fact := factOf(t, pkgs[0])
	fact.AFact()
	if !slices.ContainsFunc(fact.Packages, func(p known.Package) bool { return p.Path == sender && len(p.Jobs.Given) == 12 }) {
		t.Errorf("the fact of package site is %+v, without the 12 dispatches of %s", fact, sender)
	}
}

// factOf runs the analyzer on a package of the fixtures as go vet does, after those
// that it imports.
func factOf(t *testing.T, pkg *packages.Package) *known.Fact {
	t.Helper()
	var direct []analysis.PackageFact
	for path, imported := range pkg.Imports {
		if strings.HasPrefix(path, "example.com/app/") {
			direct = append(direct, analysis.PackageFact{Package: imported.Types, Fact: factOf(t, imported)})
		}
	}
	exported := &known.Fact{}
	_, err := known.Analyzer.Run(&analysis.Pass{
		Analyzer:  known.Analyzer,
		Fset:      pkg.Fset,
		Files:     pkg.Syntax,
		Pkg:       pkg.Types,
		TypesInfo: pkg.TypesInfo,
		ResultOf: map[*analysis.Analyzer]any{
			inspect.Analyzer: inspector.New(pkg.Syntax),
			boot.Analyzer:    boot.Lists{},
		},
		AllPackageFacts:   func() []analysis.PackageFact { return direct },
		ExportPackageFact: func(fact analysis.Fact) { exported = fact.(*known.Fact) },
	})
	if err != nil {
		t.Fatal(err)
	}

	return exported
}
