package handler_test

import (
	"bytes"
	"go/token"
	"go/types"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/gcexportdata"
	"golang.org/x/tools/go/packages"

	"github.com/mpyw/laravel-go-lint/internal/route/handler"
	"github.com/mpyw/laravel-go-lint/internal/route/pathvalue"
	"github.com/mpyw/laravel-go-lint/internal/route/reads"
)

// go vet gives a package the package facts of its direct imports alone, so the fact of a
// package must also have the handlers that it imports only through another. The analyzer's own
// test can't tell, since its driver gives a package the facts of all that it imports.
func TestFactHasTheHandlersOfIndirectImports(t *testing.T) {
	const blog = "example.com/app/route/handled/blog"
	fact, _ := factOf(t, load(t, "sites"))
	fact.AFact()
	if !slices.ContainsFunc(fact.Packages, func(p handler.Package) bool {
		return p.Path == blog && slices.ContainsFunc(p.Readers, func(r reads.Reader) bool { return r.Name == blog+".Show" && r.Reads[0].Name == "post" })
	}) {
		t.Errorf("the fact of package sites is %+v, without what blog.Show reads", fact)
	}
}

// go vet reads the imports of a package from export data, which leaves out what only the bodies
// of their functions use. So package starter seems to reach no framework, and still has to
// pass on the route of package worker.
func TestFactPassesThroughAPackageWithoutTheFramework(t *testing.T) {
	pkg := load(t, "starter")
	const worker = "example.com/app/route/handled/worker"
	fact, _ := factOf(t, pkg)
	if pathvalue.Reaches(pkg.Types) {
		t.Error("package starter reaches the framework, so it shows nothing here")
	}
	if !slices.ContainsFunc(fact.Packages, func(p handler.Package) bool { return p.Path == worker && len(p.Routes) == 1 }) {
		t.Errorf("the fact of package starter is %+v, without the route of package worker", fact)
	}
	if _, reports := factOf(t, load(t, "started")); len(reports) > 0 {
		t.Errorf("package started has the report %q, though the handler has a route with the parameter", reports[0].Message)
	}
}

// A driver that runs in one process may give a package the facts of another as they are, with
// where its routes are. That place is in another package, so no report may be there. The
// analyzer's own test can't tell, since its driver encodes each fact.
func TestReportsAreInTheirPackage(t *testing.T) {
	pkg := load(t, "mounts")
	_, reports := factOf(t, pkg)
	if len(reports) == 0 {
		t.Error("package mounts has no reports")
	}
	for _, report := range reports {
		if file := pkg.Fset.Position(report.Pos).Filename; !slices.Contains(pkg.GoFiles, file) {
			t.Errorf("a report of package mounts is in %s: %s", file, report.Message)
		}
	}
}

// load loads a package of the fixtures of handlers.
func load(t *testing.T, name string) *packages.Package {
	t.Helper()
	dir, err := filepath.Abs("../../../testdata")
	if err != nil {
		t.Fatal(err)
	}
	pkgs, err := packages.Load(&packages.Config{Mode: packages.LoadAllSyntax, Dir: dir}, "example.com/app/route/handled/"+name)
	if err != nil {
		t.Fatal(err)
	}
	if packages.PrintErrors(pkgs) > 0 {
		t.Fatalf("package %s doesn't build", name)
	}

	return pkgs[0]
}

// factOf runs the analyzer on a package of the fixtures as go vet does, after those that it
// imports, and returns its fact and its reports.
func factOf(t *testing.T, pkg *packages.Package) (*handler.Fact, handler.Reports) {
	t.Helper()
	var direct []analysis.PackageFact
	var imports []*types.Package
	for path, imported := range pkg.Imports {
		if strings.HasPrefix(path, "example.com/app/") {
			fact, _ := factOf(t, imported)
			direct = append(direct, analysis.PackageFact{Package: imported.Types, Fact: fact})
			imported.Types.SetImports(exported(t, imported).Imports())
		}
		imports = append(imports, imported.Types)
	}
	// Another package may have left it with those of its export data.
	pkg.Types.SetImports(imports)
	fact := &handler.Fact{}
	result, err := handler.Analyzer.Run(&analysis.Pass{
		Analyzer:          handler.Analyzer,
		Fset:              pkg.Fset,
		Files:             pkg.Syntax,
		Pkg:               pkg.Types,
		TypesInfo:         pkg.TypesInfo,
		ResultOf:          map[*analysis.Analyzer]any{inspect.Analyzer: inspector.New(pkg.Syntax), pathvalue.Analyzer: false},
		AllPackageFacts:   func() []analysis.PackageFact { return direct },
		ExportPackageFact: func(f analysis.Fact) { fact = f.(*handler.Fact) },
	})
	if err != nil {
		t.Fatal(err)
	}

	return fact, result.(handler.Result).Reports
}

// exported is a package as one that imports it reads it from its export data.
func exported(t *testing.T, pkg *packages.Package) *types.Package {
	t.Helper()
	var data bytes.Buffer
	if err := gcexportdata.Write(&data, pkg.Fset, pkg.Types); err != nil {
		t.Fatal(err)
	}
	read, err := gcexportdata.Read(&data, token.NewFileSet(), map[string]*types.Package{}, pkg.PkgPath)
	if err != nil {
		t.Fatal(err)
	}

	return read
}
