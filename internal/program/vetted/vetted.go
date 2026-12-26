// Package vetted runs an analyzer on packages as go vet does, for the tests of the reports
// on whole programs. go vet gives a package the facts of its direct imports alone, while the
// driver of analysistest gives it those of all that it imports, so a fact that leaves out
// what lies below passes there. It also reads each import from export data, which leaves out
// the imports that only the bodies of functions use. It passes on no facts of objects, such as
// the table that a method of a model names.
package vetted

import (
	"bytes"
	"go/token"
	"go/types"
	"maps"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/gcexportdata"
	"golang.org/x/tools/go/packages"
)

const root = "example.com/app/"

// Messages runs the analyzer, and those that it requires, on the packages of sources, by
// their folder in testdata, and on those of the fixtures that they import. The packages are
// of module. It gives the sorted messages of each package that has any.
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
	r := &runner{t, module, map[action]outcome{}, map[string]*types.Package{}}
	messages := map[string][]string{}
	for _, pkg := range pkgs {
		r.run(analyzer, pkg)
	}
	for at, done := range r.done {
		if at.analyzer == analyzer && len(done.messages) > 0 {
			slices.Sort(done.messages)
			messages[strings.TrimPrefix(at.path, root)] = done.messages
		}
	}

	return messages
}

// Exported is a package as one that imports it reads it from its export data.
func Exported(t *testing.T, pkg *packages.Package) *types.Package {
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

// An action is an analyzer and the path of the package that it runs on.
type action struct {
	analyzer *analysis.Analyzer
	path     string
}

type outcome struct {
	result   any
	fact     analysis.Fact
	messages []string
}

type runner struct {
	t        *testing.T
	module   string
	done     map[action]outcome
	exported map[string]*types.Package
}

// run runs the analyzer on what pkg imports, and then on pkg.
func (r *runner) run(analyzer *analysis.Analyzer, pkg *packages.Package) outcome {
	at := action{analyzer, pkg.PkgPath}
	if done, ok := r.done[at]; ok {
		return done
	}
	var direct []analysis.PackageFact
	if len(analyzer.FactTypes) > 0 {
		for path, imported := range pkg.Imports {
			if strings.HasPrefix(path, root) {
				if fact := r.run(analyzer, imported).fact; fact != nil {
					direct = append(direct, analysis.PackageFact{Package: imported.Types, Fact: fact})
				}
			}
		}
	}
	results := map[*analysis.Analyzer]any{}
	for _, required := range analyzer.Requires {
		results[required] = r.run(required, pkg).result
	}
	r.see(pkg)
	var done outcome
	pass := &analysis.Pass{
		Analyzer:        analyzer,
		Fset:            pkg.Fset,
		Files:           pkg.Syntax,
		Pkg:             pkg.Types,
		TypesInfo:       pkg.TypesInfo,
		Module:          &analysis.Module{Path: r.module},
		ResultOf:        results,
		AllPackageFacts: func() []analysis.PackageFact { return direct },
		ImportPackageFact: func(of *types.Package, fact analysis.Fact) bool {
			i := slices.IndexFunc(direct, func(f analysis.PackageFact) bool { return f.Package == of })
			if i >= 0 {
				reflect.ValueOf(fact).Elem().Set(reflect.ValueOf(direct[i].Fact).Elem())
			}

			return i >= 0
		},
		ExportPackageFact: func(fact analysis.Fact) { done.fact = fact },
		ExportObjectFact:  func(types.Object, analysis.Fact) {},
		AllObjectFacts:    func() []analysis.ObjectFact { return nil },
		Report:            func(d analysis.Diagnostic) { done.messages = append(done.messages, d.Message) },
	}
	var err error
	if done.result, err = analyzer.Run(pass); err != nil {
		r.t.Fatal(err)
	}
	// The analyzers of whole programs give their reports as their result, for another to
	// report.
	if reports, ok := done.result.(interface{ Messages() []string }); ok {
		done.messages = append(done.messages, reports.Messages()...)
	}
	r.done[at] = done

	return done
}

// see gives pkg the imports that it writes, and each package of the fixtures among them those
// of its export data.
func (r *runner) see(pkg *packages.Package) {
	var imports []*types.Package
	for path, imported := range pkg.Imports {
		imports = append(imports, imported.Types)
		if !strings.HasPrefix(path, root) {
			continue
		}
		if r.exported[path] == nil {
			r.exported[path] = Exported(r.t, imported)
		}
		imported.Types.SetImports(r.exported[path].Imports())
	}
	// Another package may have left it with those of its export data.
	pkg.Types.SetImports(imports)
}
