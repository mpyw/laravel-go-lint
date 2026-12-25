// Package generated reads and runs the Go code that a test generates.
//
// The tests alone use it, so it ships nothing.
package generated

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/checker"
	"golang.org/x/tools/go/packages"
	"pgregory.net/rapid"
)

// testdata is the module whose go.sum holds the framework's dependencies,
// which the root module's doesn't.
func testdata() string {
	_, file, _, _ := runtime.Caller(0)

	return filepath.Join(filepath.Dir(file), "..", "..", "testdata")
}

// Imports are the packages that generated code may import, by their paths.
type Imports map[string]*types.Package

// Import is that of types.Importer.
func (im Imports) Import(path string) (*types.Package, error) {
	if path == "unsafe" {
		return types.Unsafe, nil
	}
	if p := im[path]; p != nil {
		return p, nil
	}

	return nil, os.ErrNotExist
}

// Load reads the types of packages, such as the framework's, and runs none.
func Load(t *testing.T, paths ...string) Imports {
	t.Helper()
	pkgs, err := packages.Load(&packages.Config{Mode: packages.NeedName | packages.NeedTypes, Dir: testdata()}, paths...)
	if err != nil {
		t.Fatal(err)
	}
	im := Imports{}
	for _, pkg := range pkgs {
		if len(pkg.Errors) > 0 {
			t.Fatalf("loading %s: %v", pkg.PkgPath, pkg.Errors)
		}
		im[pkg.PkgPath] = pkg.Types
	}

	return im
}

// Check type-checks a package of one file, which must compile.
func (im Imports) Check(t rapid.TB, path, src string) *packages.Package {
	t.Helper()
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "generated.go", src, parser.SkipObjectResolution)
	if err != nil {
		t.Fatalf("the generated code doesn't parse: %v\n%s", err, src)
	}
	info := &types.Info{
		Types:        map[ast.Expr]types.TypeAndValue{},
		Instances:    map[*ast.Ident]types.Instance{},
		Defs:         map[*ast.Ident]types.Object{},
		Uses:         map[*ast.Ident]types.Object{},
		Implicits:    map[ast.Node]types.Object{},
		Selections:   map[*ast.SelectorExpr]*types.Selection{},
		Scopes:       map[ast.Node]*types.Scope{},
		FileVersions: map[*ast.File]string{},
	}
	sizes := types.SizesFor("gc", runtime.GOARCH)
	pkg, err := (&types.Config{Importer: im, Sizes: sizes}).Check(path, fset, []*ast.File{file}, info)
	if err != nil {
		t.Fatalf("the generated code doesn't compile: %v\n%s", err, src)
	}

	return &packages.Package{
		ID: path, Name: pkg.Name(), PkgPath: path,
		Fset: fset, Syntax: []*ast.File{file}, Types: pkg, TypesInfo: info, TypesSizes: sizes,
	}
}

// Reports gives the messages of an analyzer on a package of Check, by line.
func Reports(t rapid.TB, a *analysis.Analyzer, pkg *packages.Package) map[int][]string {
	t.Helper()
	graph, err := checker.Analyze([]*analysis.Analyzer{a}, []*packages.Package{pkg}, nil)
	if err != nil {
		t.Fatal(err)
	}
	reports := map[int][]string{}
	for _, act := range graph.Roots {
		if act.Err != nil {
			t.Fatal(act.Err)
		}
		for _, d := range act.Diagnostics {
			line := pkg.Fset.Position(d.Pos).Line
			reports[line] = append(reports[line], d.Message)
		}
	}

	return reports
}

var numbered = regexp.MustCompile(`(example\.com/app/[a-z]+)[0-9]+\b`)

// Run runs a program that may import the framework. Its files are given by
// their paths in the module example.com/app. It prints JSON, which Run reads
// into out.
//
// A program may hold many packages of one name, in folders with that name and a
// number, such as forms3. Run leaves the number out of the paths that it reads,
// since Check knows such a package as example.com/app/forms.
func Run(t *testing.T, files map[string]string, out any) {
	t.Helper()
	dir := t.TempDir()
	write := func(name string, body []byte) {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, body, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"go.mod", "go.sum"} {
		b, err := os.ReadFile(filepath.Join(testdata(), name))
		if err != nil {
			t.Fatal(err)
		}
		write(name, b)
	}
	for name, src := range files {
		write(name, []byte(src))
	}
	cmd := exec.Command("go", "run", ".")
	cmd.Dir, cmd.Env = dir, append(os.Environ(), "GOFLAGS=-mod=mod", "GOPROXY=off")
	cmd.Stderr = os.Stderr
	printed, err := cmd.Output()
	if err != nil {
		t.Fatalf("the generated program failed: %v\n%s", err, files)
	}
	printed = numbered.ReplaceAll(printed, []byte("$1"))
	if err := json.Unmarshal(printed, out); err != nil {
		t.Fatalf("the generated program printed %s: %v", printed, err)
	}
}
