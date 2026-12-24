// Package framework loads go.laravel.com/model, go.laravel.com/factory,
// go.laravel.com/schedule, go.laravel.com/task, go.laravel.com/auth,
// go.laravel.com/validation/rule, go.laravel.com/routing,
// go.laravel.com/middleware, go.laravel.com/queue, go.laravel.com/workflow,
// go.laravel.com/notification, go.laravel.com/sms, go.laravel.com/slack,
// go.laravel.com/console, and go.laravel.com/search, at the version go.mod
// pins, for the tests that compare the analyzers' tables with the framework's,
// the root package go.laravel.com for the site list, and every package of the
// framework for the table of appcontext. It parses and type-checks the
// framework's source, and runs none of it.
package framework

import (
	"go/ast"
	"go/format"
	"go/token"
	"go/types"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"testing"

	"golang.org/x/tools/go/packages"
	"golang.org/x/tools/go/types/typeutil"
)

// load type-checks every package from source, so that nothing of the
// framework is compiled either. It loads from the testdata module, whose
// go.sum holds the framework's dependencies, which the root module's
// doesn't.
var (
	load             = sync.OnceValues(func() ([]*packages.Package, error) { return loadFrom(testdata(), "go.laravel.com/model") })
	loadFactory      = sync.OnceValues(func() ([]*packages.Package, error) { return loadFrom(testdata(), "go.laravel.com/factory") })
	loadSchedule     = sync.OnceValues(func() ([]*packages.Package, error) { return loadFrom(testdata(), "go.laravel.com/schedule") })
	loadTask         = sync.OnceValues(func() ([]*packages.Package, error) { return loadFrom(testdata(), "go.laravel.com/task") })
	loadAuth         = sync.OnceValues(func() ([]*packages.Package, error) { return loadFrom(testdata(), "go.laravel.com/auth") })
	loadRule         = sync.OnceValues(func() ([]*packages.Package, error) { return loadFrom(testdata(), "go.laravel.com/validation/rule") })
	loadRouting      = sync.OnceValues(func() ([]*packages.Package, error) { return loadFrom(testdata(), "go.laravel.com/routing") })
	loadMiddleware   = sync.OnceValues(func() ([]*packages.Package, error) { return loadFrom(testdata(), "go.laravel.com/middleware") })
	loadQueue        = sync.OnceValues(func() ([]*packages.Package, error) { return loadFrom(testdata(), "go.laravel.com/queue") })
	loadWorkflow     = sync.OnceValues(func() ([]*packages.Package, error) { return loadFrom(testdata(), "go.laravel.com/workflow") })
	loadNotification = sync.OnceValues(func() ([]*packages.Package, error) { return loadFrom(testdata(), "go.laravel.com/notification") })
	loadSMS          = sync.OnceValues(func() ([]*packages.Package, error) { return loadFrom(testdata(), "go.laravel.com/sms") })
	loadSlack        = sync.OnceValues(func() ([]*packages.Package, error) { return loadFrom(testdata(), "go.laravel.com/slack") })
	loadConsole      = sync.OnceValues(func() ([]*packages.Package, error) { return loadFrom(testdata(), "go.laravel.com/console") })
	loadSearch       = sync.OnceValues(func() ([]*packages.Package, error) { return loadFrom(testdata(), "go.laravel.com/search") })
	loadAll          = sync.OnceValues(func() ([]*packages.Package, error) { return loadFrom(testdata(), "go.laravel.com/...") })
	loadRoot         = sync.OnceValues(func() ([]*packages.Package, error) {
		return packages.Load(&packages.Config{Mode: packages.NeedName | packages.NeedFiles | packages.NeedSyntax | packages.NeedImports | packages.NeedDeps, Dir: testdata()}, "go.laravel.com")
	})
)

func testdata() string {
	_, file, _, _ := runtime.Caller(0)

	return filepath.Join(filepath.Dir(file), "..", "..", "testdata")
}

func loadFrom(dir, path string) ([]*packages.Package, error) {
	mode := packages.NeedName | packages.NeedFiles | packages.NeedSyntax | packages.NeedTypes | packages.NeedTypesInfo | packages.NeedImports | packages.NeedDeps

	return packages.Load(&packages.Config{Mode: mode, Dir: dir}, path)
}

// Model returns the model package, parsed and type-checked, with the
// packages it imports, such as go.laravel.com/db.
func Model(t testing.TB) *packages.Package {
	t.Helper()

	return model(t, load)
}

// Factory returns the factory package, parsed and type-checked.
func Factory(t testing.TB) *packages.Package {
	t.Helper()

	return model(t, loadFactory)
}

// Schedule returns the schedule package, parsed and type-checked.
func Schedule(t testing.TB) *packages.Package {
	t.Helper()

	return model(t, loadSchedule)
}

// Task returns the task package, parsed and type-checked.
func Task(t testing.TB) *packages.Package {
	t.Helper()

	return model(t, loadTask)
}

// Auth returns the auth package, parsed and type-checked.
func Auth(t testing.TB) *packages.Package {
	t.Helper()

	return model(t, loadAuth)
}

// Rule returns the validation/rule package, parsed and type-checked.
func Rule(t testing.TB) *packages.Package {
	t.Helper()

	return model(t, loadRule)
}

// Routing returns the routing package, parsed and type-checked.
func Routing(t testing.TB) *packages.Package {
	t.Helper()

	return model(t, loadRouting)
}

// Middleware returns the middleware package, parsed and type-checked.
func Middleware(t testing.TB) *packages.Package {
	t.Helper()

	return model(t, loadMiddleware)
}

// Queue returns the queue package, parsed and type-checked.
func Queue(t testing.TB) *packages.Package {
	t.Helper()

	return model(t, loadQueue)
}

// Workflow returns the workflow package, parsed and type-checked.
func Workflow(t testing.TB) *packages.Package {
	t.Helper()

	return model(t, loadWorkflow)
}

// Notification returns the notification package, parsed and type-checked.
func Notification(t testing.TB) *packages.Package {
	t.Helper()

	return model(t, loadNotification)
}

// SMS returns the sms package, parsed and type-checked.
func SMS(t testing.TB) *packages.Package {
	t.Helper()

	return model(t, loadSMS)
}

// Slack returns the slack package, parsed and type-checked.
func Slack(t testing.TB) *packages.Package {
	t.Helper()

	return model(t, loadSlack)
}

// Console returns the console package, parsed and type-checked.
func Console(t testing.TB) *packages.Package {
	t.Helper()

	return model(t, loadConsole)
}

// Search returns the search package, parsed and type-checked.
func Search(t testing.TB) *packages.Package {
	t.Helper()

	return model(t, loadSearch)
}

// Root returns the root package, go.laravel.com, parsed but not
// type-checked, since only its source is read.
func Root(t testing.TB) *packages.Package {
	t.Helper()

	return model(t, loadRoot)
}

// All returns every package of the framework, parsed and type-checked.
func All(t testing.TB) []*packages.Package {
	t.Helper()

	return loaded(t, loadAll)
}

func model(t testing.TB, load func() ([]*packages.Package, error)) *packages.Package {
	t.Helper()

	return loaded(t, load)[0]
}

func loaded(t testing.TB, load func() ([]*packages.Package, error)) []*packages.Package {
	t.Helper()
	pkgs, err := load()
	if err != nil {
		t.Fatal(err)
	}
	for _, pkg := range pkgs {
		if len(pkg.Errors) > 0 {
			t.Fatalf("loading %s: %v", pkg.PkgPath, pkg.Errors)
		}
	}

	return pkgs
}

// Builders returns the packages that declare the two query builders: db,
// and model, which imports it.
func Builders(t testing.TB) []*packages.Package {
	t.Helper()
	model := Model(t)

	return []*packages.Package{model.Imports["go.laravel.com/db"], model}
}

// Declared returns each function and method that pkgs declare.
func Declared(pkgs []*packages.Package) map[*types.Func]*ast.FuncDecl {
	out := map[*types.Func]*ast.FuncDecl{}
	for _, pkg := range pkgs {
		for _, f := range pkg.Syntax {
			for _, decl := range f.Decls {
				if fd, ok := decl.(*ast.FuncDecl); ok {
					out[pkg.TypesInfo.Defs[fd.Name].(*types.Func)] = fd
				}
			}
		}
	}

	return out
}

// Sources returns the source of each function that pkg declares, without its
// comments, by its name, with the receiver's type as it is written, such as
// *DB.Exec.
func Sources(pkg *packages.Package) map[string]string {
	out := map[string]string{}
	for _, f := range pkg.Syntax {
		for _, decl := range f.Decls {
			fd, ok := decl.(*ast.FuncDecl)
			if !ok {
				continue
			}
			name := fd.Name.Name
			if fd.Recv != nil {
				name = types.ExprString(fd.Recv.List[0].Type) + "." + name
			}
			var b strings.Builder
			// A strings.Builder takes every write, and the parser made the node.
			_ = format.Node(&b, pkg.Fset, &ast.FuncDecl{Recv: fd.Recv, Name: fd.Name, Type: fd.Type, Body: fd.Body})
			out[name] = b.String()
		}
	}

	return out
}

// Handed follows an argument of the function called name, by its place, back
// through the calls of pkgs. It returns the place of each parameter that a
// function hands on, as it is, to that function or to one that does.
func Handed(pkgs []*packages.Package, name string, place int) map[*types.Func]map[int]bool {
	decls := Declared(pkgs)
	places := map[*types.Func]map[int]bool{}
	for fn := range decls {
		if fn.FullName() == name {
			places[fn] = map[int]bool{place: true}
		}
	}
	for grew := true; grew; {
		grew = false
		for _, pkg := range pkgs {
			for fn, fd := range decls {
				if fn.Pkg() != pkg.Types || fd.Body == nil {
					continue
				}
				params := fn.Signature().Params()
				ast.Inspect(fd.Body, func(n ast.Node) bool {
					call, ok := n.(*ast.CallExpr)
					if !ok {
						return true
					}
					callee := typeutil.StaticCallee(pkg.TypesInfo, call)
					if callee == nil {
						return true
					}
					for place := range places[callee.Origin()] {
						// A call may leave out variadic arguments.
						if place >= len(call.Args) {
							continue
						}
						id, ok := ast.Unparen(call.Args[place]).(*ast.Ident)
						if !ok {
							continue
						}
						for i := range params.Len() {
							if pkg.TypesInfo.Uses[id] == params.At(i) && !places[fn][i] {
								if places[fn] == nil {
									places[fn] = map[int]bool{}
								}
								places[fn][i], grew = true, true
							}
						}
					}

					return true
				})
			}
		}
	}

	return places
}

// StringMap returns the entries of the model package's variable name, a
// map literal whose keys and values are string literals.
func StringMap(t testing.TB, name string) map[string]string {
	t.Helper()

	return stringMap(t, Model(t).Syntax, name)
}

func stringMap(t testing.TB, files []*ast.File, name string) map[string]string {
	t.Helper()
	var value ast.Expr
	for _, f := range files {
		for _, decl := range f.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok || gen.Tok != token.VAR {
				continue
			}
			for _, spec := range gen.Specs {
				vs := spec.(*ast.ValueSpec)
				for i, id := range vs.Names {
					if id.Name == name && i < len(vs.Values) {
						value = vs.Values[i]
					}
				}
			}
		}
	}
	if value == nil {
		t.Fatalf("the model package declares no variable %s", name)
	}

	return entries(t, name, value)
}

func entries(t testing.TB, name string, e ast.Expr) map[string]string {
	t.Helper()
	lit, ok := e.(*ast.CompositeLit)
	if !ok {
		t.Fatalf("%s isn't a map literal", name)
	}
	m := map[string]string{}
	for _, elt := range lit.Elts {
		kv, ok := elt.(*ast.KeyValueExpr)
		if !ok {
			t.Fatalf("%s has an element without a key", name)
		}
		m[unquote(t, name, kv.Key)] = unquote(t, name, kv.Value)
	}

	return m
}

func unquote(t testing.TB, name string, e ast.Expr) string {
	t.Helper()
	lit, ok := e.(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		t.Fatalf("%s holds a key or a value that isn't a string literal", name)
	}
	// The parser gives a string literal only in a form Unquote reads.
	s, _ := strconv.Unquote(lit.Value)

	return s
}
