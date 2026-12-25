package exclusion_test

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

	"github.com/mpyw/laravel-go-lint/internal/route/exclusion"
)

// A driver prints a fact with String, as analysistest does when it compares
// it with a want.
func TestFactPrintsItsCounts(t *testing.T) {
	var fact analysis.Fact = &exclusion.Fact{Packages: []exclusion.Package{{Uses: []string{"TrimStrings"}, Excluded: []exclusion.Exclusion{{}, {}}}}}
	fact.AFact()
	if got := fact.(*exclusion.Fact).String(); got != "1 uses of global middleware, 2 exclusions" {
		t.Error(got)
	}
}

const (
	routes  = "example.com/app/route/excluded/changed/routes"
	message = "Without, in the call at " + routes + "/routes.go:14, excludes no middleware.TrimStrings in this application, since Laravel runs it on every request before it chooses a route"
)

// header starts a program, whose main has the code of a case.
const header = `package main

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"

	"example.com/app/route/excluded/changed/routes"
)

func declared(m *laravel.Middleware, _ *config.Config) { m.Web.Names() }

type stacks struct{}

func (stacks) change(m *laravel.Middleware, _ *config.Config) { m.Web.Names() }

type changer interface {
	change(m *laravel.Middleware, _ *config.Config)
}

var (
	inVariable = declared
	c          changer = stacks{}
	web        = laravel.Routes{Web: routes.Web}
	r          *laravel.Registrar
	onlyStacks func(*laravel.Middleware)
)

func main() {
`

// cases are the statements of main, by whether the program is sure what its
// application runs on its stacks.
var cases = map[bool][]string{
	true: {
		`_ = laravel.Options{Routes: web}`,
		`_ = &laravel.Options{Routes: web, Middleware: nil}`,
		`_ = laravel.Options{Routes: web, Middleware: declared}`,
		`_ = laravel.Options{Routes: web, Middleware: (stacks{}).change}`,
		`_ = laravel.Options{Routes: web, Middleware: func(m *laravel.Middleware, _ *config.Config) { m.Global.Names(); m.Web.Append() }}`,
		`_ = laravel.Options{Routes: web}; r.Middleware(func(m *laravel.Middleware) { m.Global.Append() })`,
	},
	false: {
		// These build no application.
		``,
		`_ = laravel.Options{}`,
		`_ = laravel.Options{Routes: web, Middleware: inVariable}`,
		`_ = laravel.Options{Routes: web, Middleware: c.change}`,
		`_ = laravel.Options{Routes: web, Middleware: []func(*laravel.Middleware, *config.Config){declared}[0]}`,
		`o := laravel.Options{Routes: web}; o.Middleware = inVariable; _ = o`,
		`o := laravel.Options{Routes: web}; change := &o.Middleware; _ = change`,
		`_ = laravel.Options{Routes: web}; r.Middleware(onlyStacks)`,
		`_ = laravel.Options{Routes: web}; add := r.Middleware; _ = add`,
		`_ = laravel.Options{Routes: web, Middleware: func(m *laravel.Middleware, _ *config.Config) { stack := &m.Global; _ = stack }}`,
	},
}

func TestOnlyWhatTheApplicationRunsForSure(t *testing.T) {
	sources := map[string]string{}
	for sure, codes := range cases {
		for i, code := range codes {
			name := "unsure"
			if sure {
				name = "sure"
			}
			sources[name+string(rune('a'+i))] = header + code + "\n}\n"
		}
	}
	for _, pkg := range load(t, sources) {
		var want []string
		if !strings.Contains(pkg.PkgPath, "/unsure") {
			want = []string{message}
		}
		if got := runAll(t, pkg, "example.com/app"); !slices.Equal(got, want) {
			t.Errorf("the reports are %q, not %q, for this code:\n%s", got, want, strings.TrimPrefix(sources[filepath.Base(pkg.PkgPath)], header))
		}
	}
}

// go vet gives a package the package facts of its direct imports alone, so the
// fact of a package must also have what it imports only through another. The
// analyzer's own test can't tell, since its driver gives a package the facts of
// all that it imports.
func TestOnlyAProgramOfTheUsersHasReports(t *testing.T) {
	boot := `package boot

import _ "example.com/app/route/excluded/changed/bootstrap"

// main is no program outside a package main.
func main() {}

var _ = main
`
	program := `package main

import _ "example.com/app/route/excluded/bootof"

func main() {}
`
	for _, pkg := range load(t, map[string]string{"bootof": boot, "programof": program}) {
		var want []string
		if pkg.Name == "main" {
			want = []string{message}
		}
		if got := runAll(t, pkg, "example.com/app"); !slices.Equal(got, want) {
			t.Errorf("%s has the reports %q, not %q", pkg.PkgPath, got, want)
		}
		// Another module's docs may ask for the call.
		if got := runAll(t, pkg, "example.com/other"); len(got) > 0 {
			t.Errorf("a call of another module has the reports %q", got)
		}
		// What go test writes is no program of the user's.
		test := types.NewPackage(pkg.PkgPath+".test", "main")
		test.Scope().Insert(types.NewFunc(pkg.Syntax[0].Pos(), test, "main", types.NewSignatureType(nil, nil, nil, nil, nil, false)))
		own := pkg.Types
		pkg.Types = test
		if got := runAll(t, pkg, "example.com/app"); len(got) > 0 {
			t.Errorf("%s has the reports %q", test.Path(), got)
		}
		// The next package imports this one.
		pkg.Types = own
	}
}

// A package of go.laravel.com in a module of its own, which isn't the
// framework's, may move a middleware too.
func TestThePackagesOfLaravelCount(t *testing.T) {
	source := `package moving

import "go.laravel.com/middleware"

var _ = middleware.TrimStrings{}
`
	pkg := load(t, map[string]string{"moving": source})[0]
	for path, want := range map[string]int{"go.laravel.com": 0, "go.laravel.com/middleware": 0, "go.laravel.com/horizon": 1} {
		pkg.Types = types.NewPackage(path, "moving")
		if fact, _ := run(t, pkg, "example.com/app", nil); len(fact.Packages) != want {
			t.Errorf("the fact of %s has %d packages, not %d", path, len(fact.Packages), want)
		}
	}
}

// load loads packages beside those of the fixtures, by their folder.
func load(t *testing.T, sources map[string]string) []*packages.Package {
	t.Helper()
	dir, err := filepath.Abs("../../../testdata")
	if err != nil {
		t.Fatal(err)
	}
	overlay, paths := map[string][]byte{}, []string{}
	for name, source := range sources {
		overlay[filepath.Join(dir, "route/excluded", name, name+".go")] = []byte(source)
		paths = append(paths, "example.com/app/route/excluded/"+name)
	}
	pkgs, err := packages.Load(&packages.Config{Mode: packages.LoadAllSyntax, Dir: dir, Overlay: overlay}, paths...)
	if err != nil {
		t.Fatal(err)
	}
	if packages.PrintErrors(pkgs) > 0 {
		t.Fatal("a package doesn't build")
	}

	return pkgs
}

// runAll runs the analyzer on a package as go vet does, after those that it
// imports, and returns the messages of its reports.
func runAll(t *testing.T, pkg *packages.Package, module string) (messages []string) {
	t.Helper()
	_, reports := runWithImports(t, pkg, module)
	for _, report := range reports {
		messages = append(messages, report.Message)
	}

	return messages
}

func runWithImports(t *testing.T, pkg *packages.Package, module string) (*exclusion.Fact, exclusion.Reports) {
	t.Helper()
	var direct []analysis.PackageFact
	for path, imported := range pkg.Imports {
		if strings.HasPrefix(path, "example.com/app/") {
			fact, _ := runWithImports(t, imported, module)
			direct = append(direct, analysis.PackageFact{Package: imported.Types, Fact: fact})
		}
	}

	return run(t, pkg, module, direct)
}

// run runs the analyzer on a package of a module that has the facts of its
// imports.
func run(t *testing.T, pkg *packages.Package, module string, direct []analysis.PackageFact) (*exclusion.Fact, exclusion.Reports) {
	t.Helper()
	exported := &exclusion.Fact{}
	reports, err := exclusion.Analyzer.Run(&analysis.Pass{
		Analyzer:          exclusion.Analyzer,
		Fset:              pkg.Fset,
		Files:             pkg.Syntax,
		Pkg:               pkg.Types,
		TypesInfo:         pkg.TypesInfo,
		Module:            &analysis.Module{Path: module},
		ResultOf:          map[*analysis.Analyzer]any{inspect.Analyzer: inspector.New(pkg.Syntax)},
		AllPackageFacts:   func() []analysis.PackageFact { return direct },
		ExportPackageFact: func(fact analysis.Fact) { exported = fact.(*exclusion.Fact) },
	})
	if err != nil {
		t.Fatal(err)
	}

	return exported, reports.(exclusion.Reports)
}
