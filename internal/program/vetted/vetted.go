// Package vetted runs an analyzer on packages as go vet does, for the tests of the reports
// on whole programs. go vet gives a package the facts of its direct imports alone, while the
// driver of analysistest gives it those of all that it imports, so a fact that leaves out
// what lies below passes there.
package vetted

import (
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/packages"
)

const root = "example.com/app/"

// Messages runs the analyzer on the packages of sources, by their folder in testdata, and on
// those of the fixtures that they import. The packages are of module. It gives the sorted
// messages of each package that has any.
func Messages(t *testing.T, analyzer *analysis.Analyzer, module string, sources map[string]string) map[string][]string {
	t.Helper()
	dir, err := filepath.Abs("../../../testdata")
	if err != nil {
		t.Fatal(err)
	}
	overlay := map[string][]byte{}
	var paths []string
	for _, name := range slices.Sorted(maps.Keys(sources)) {
		overlay[filepath.Join(dir, name, filepath.Base(name)+".go")] = []byte(sources[name])
		paths = append(paths, root+name)
	}
	pkgs, err := packages.Load(&packages.Config{Mode: packages.LoadAllSyntax, Dir: dir, Overlay: overlay}, paths...)
	if err != nil {
		t.Fatal(err)
	}
	if packages.PrintErrors(pkgs) > 0 {
		t.Fatal("a package doesn't build")
	}
	r := &runner{t, analyzer, module, map[string]analysis.Fact{}, map[string][]string{}}
	for _, pkg := range pkgs {
		r.run(pkg)
	}

	return r.messages
}

type runner struct {
	t        *testing.T
	analyzer *analysis.Analyzer
	module   string
	facts    map[string]analysis.Fact
	messages map[string][]string
}

// run runs the analyzer on what pkg imports, and then on pkg, and gives its fact, or nil.
func (r *runner) run(pkg *packages.Package) analysis.Fact {
	if fact, done := r.facts[pkg.PkgPath]; done {
		return fact
	}
	r.facts[pkg.PkgPath] = nil
	var direct []analysis.PackageFact
	for path, imported := range pkg.Imports {
		if !strings.HasPrefix(path, root) {
			continue
		}
		if fact := r.run(imported); fact != nil {
			direct = append(direct, analysis.PackageFact{Package: imported.Types, Fact: fact})
		}
	}
	name := strings.TrimPrefix(pkg.PkgPath, root)
	pass := &analysis.Pass{
		Analyzer:          r.analyzer,
		Fset:              pkg.Fset,
		Files:             pkg.Syntax,
		Pkg:               pkg.Types,
		TypesInfo:         pkg.TypesInfo,
		Module:            &analysis.Module{Path: r.module},
		ResultOf:          map[*analysis.Analyzer]any{inspect.Analyzer: inspector.New(pkg.Syntax)},
		AllPackageFacts:   func() []analysis.PackageFact { return direct },
		ExportPackageFact: func(fact analysis.Fact) { r.facts[pkg.PkgPath] = fact },
		Report:            func(d analysis.Diagnostic) { r.messages[name] = append(r.messages[name], d.Message) },
	}
	result, err := r.analyzer.Run(pass)
	if err != nil {
		r.t.Fatal(err)
	}
	// The analyzers of whole programs give their reports as their result, for another to
	// report.
	if reports, ok := result.(interface{ Messages() []string }); ok {
		r.messages[name] = append(r.messages[name], reports.Messages()...)
	}
	if len(r.messages[name]) == 0 {
		delete(r.messages, name)
	}
	slices.Sort(r.messages[name])

	return r.facts[pkg.PkgPath]
}
