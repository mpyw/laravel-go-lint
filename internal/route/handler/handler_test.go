package handler_test

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/packages"

	"github.com/mpyw/laravel-go-lint/internal/route/handler"
	"github.com/mpyw/laravel-go-lint/internal/route/pathvalue"
	"github.com/mpyw/laravel-go-lint/internal/route/reads"
)

// go vet gives a package the package facts of its direct imports alone, so the fact of a
// package must also have the handlers that it imports only through another. The analyzer's own
// test can't tell, since its driver gives a package the facts of all that it imports.
func TestFactHasTheHandlersOfIndirectImports(t *testing.T) {
	dir, err := filepath.Abs("../../../testdata")
	if err != nil {
		t.Fatal(err)
	}
	pkgs, err := packages.Load(&packages.Config{Mode: packages.LoadAllSyntax, Dir: dir}, "example.com/app/route/handled/sites")
	if err != nil {
		t.Fatal(err)
	}
	if packages.PrintErrors(pkgs) > 0 {
		t.Fatal("package sites doesn't build")
	}
	const blog = "example.com/app/route/handled/blog"
	fact := factOf(t, pkgs[0])
	fact.AFact()
	if !slices.ContainsFunc(fact.Packages, func(p handler.Package) bool {
		return p.Path == blog && slices.ContainsFunc(p.Readers, func(r reads.Reader) bool { return r.Name == blog+".Show" && r.Reads[0].Name == "post" })
	}) {
		t.Errorf("the fact of package sites is %+v, without what blog.Show reads", fact)
	}
}

// factOf runs the analyzer on a package of the fixtures as go vet does, after those that it
// imports.
func factOf(t *testing.T, pkg *packages.Package) *handler.Fact {
	t.Helper()
	var direct []analysis.PackageFact
	for path, imported := range pkg.Imports {
		if strings.HasPrefix(path, "example.com/app/") {
			direct = append(direct, analysis.PackageFact{Package: imported.Types, Fact: factOf(t, imported)})
		}
	}
	exported := &handler.Fact{}
	_, err := handler.Analyzer.Run(&analysis.Pass{
		Analyzer:          handler.Analyzer,
		Fset:              pkg.Fset,
		Files:             pkg.Syntax,
		Pkg:               pkg.Types,
		TypesInfo:         pkg.TypesInfo,
		ResultOf:          map[*analysis.Analyzer]any{inspect.Analyzer: inspector.New(pkg.Syntax), pathvalue.Analyzer: false},
		AllPackageFacts:   func() []analysis.PackageFact { return direct },
		ExportPackageFact: func(fact analysis.Fact) { exported = fact.(*handler.Fact) },
	})
	if err != nil {
		t.Fatal(err)
	}

	return exported
}
