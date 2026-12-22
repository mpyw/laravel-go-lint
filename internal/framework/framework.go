// Package framework loads go.laravel.com/model, go.laravel.com/factory,
// go.laravel.com/schedule, go.laravel.com/task, go.laravel.com/auth,
// go.laravel.com/validation/rule, and go.laravel.com/routing, at the version
// go.mod pins, for the tests that compare the analyzers' tables with the
// framework's, and the root package go.laravel.com for the site list. It
// parses and type-checks the framework's source, and runs none of it.
package framework

import (
	"go/ast"
	"go/token"
	"path/filepath"
	"runtime"
	"strconv"
	"sync"
	"testing"

	"golang.org/x/tools/go/packages"
)

// load type-checks every package from source, so that nothing of the
// framework is compiled either. It loads from the testdata module, whose
// go.sum holds the framework's dependencies, which the root module's
// doesn't.
var (
	load         = sync.OnceValues(func() ([]*packages.Package, error) { return loadFrom(testdata(), "go.laravel.com/model") })
	loadFactory  = sync.OnceValues(func() ([]*packages.Package, error) { return loadFrom(testdata(), "go.laravel.com/factory") })
	loadSchedule = sync.OnceValues(func() ([]*packages.Package, error) { return loadFrom(testdata(), "go.laravel.com/schedule") })
	loadTask     = sync.OnceValues(func() ([]*packages.Package, error) { return loadFrom(testdata(), "go.laravel.com/task") })
	loadAuth     = sync.OnceValues(func() ([]*packages.Package, error) { return loadFrom(testdata(), "go.laravel.com/auth") })
	loadRule     = sync.OnceValues(func() ([]*packages.Package, error) { return loadFrom(testdata(), "go.laravel.com/validation/rule") })
	loadRouting  = sync.OnceValues(func() ([]*packages.Package, error) { return loadFrom(testdata(), "go.laravel.com/routing") })
	loadRoot     = sync.OnceValues(func() ([]*packages.Package, error) {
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

// Root returns the root package, go.laravel.com, parsed but not
// type-checked, since only its source is read.
func Root(t testing.TB) *packages.Package {
	t.Helper()

	return model(t, loadRoot)
}

func model(t testing.TB, load func() ([]*packages.Package, error)) *packages.Package {
	t.Helper()
	pkgs, err := load()
	if err != nil {
		t.Fatal(err)
	}
	if len(pkgs[0].Errors) > 0 {
		t.Fatalf("loading %s: %v", pkgs[0].PkgPath, pkgs[0].Errors)
	}

	return pkgs[0]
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
