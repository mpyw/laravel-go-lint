package ended_test

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"reflect"
	"sync"
	"testing"

	"golang.org/x/tools/go/analysis"

	"github.com/mpyw/laravel-go-lint/internal/app/ended"
)

// TestAFunctionHasOneNeedForEachParameter reads functions that each call the one
// before them several times. With a need for each call, the last would have 32.
func TestAFunctionHasOneNeedForEachParameter(t *testing.T) {
	fset := token.NewFileSet()
	imports := packageImporter{"context": nil}
	var err error
	if imports["context"], err = importer.ForCompiler(fset, "source", nil).Import("context"); err != nil {
		t.Fatal(err)
	}
	load := func(path, src string) *analysis.Pass {
		file, err := parser.ParseFile(fset, path+".go", src, 0)
		if err != nil {
			t.Fatal(err)
		}
		info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{}, Selections: map[*ast.SelectorExpr]*types.Selection{}}
		pkg, err := (&types.Config{Importer: imports}).Check(path, fset, []*ast.File{file}, info)
		if err != nil {
			t.Fatal(err)
		}
		imports[path] = pkg

		return &analysis.Pass{Fset: fset, Files: []*ast.File{file}, Pkg: pkg, TypesInfo: info}
	}
	load("go.laravel.com/db", `package db

import "context"

func Exec(ctx context.Context) error { return nil }

func Exists(ctx context.Context) error { return nil }

func Select(ctx context.Context) error { return nil }
`)
	pass := load("app", `package app

import (
	"context"

	"go.laravel.com/db"
)

func a(ctx, other context.Context) { db.Exec(ctx); db.Exec(other); db.Exists(ctx); db.Exists(other) }
func b(ctx, other context.Context) { a(ctx, other); a(other, ctx) }
func c(ctx, other context.Context) { b(ctx, other); b(other, ctx) }
func d(ctx, other context.Context) { c(ctx, other); c(other, ctx) }
`)
	got := map[string][]ended.Need{}
	pass.AllObjectFacts = func() []analysis.ObjectFact { return nil }
	pass.ExportObjectFact = func(obj types.Object, fact analysis.Fact) {
		fact.AFact()
		got[obj.Name()] = fact.(*ended.Fact).Needs
	}
	result, err := ended.Analyzer.Run(pass)
	if err != nil {
		t.Fatal(err)
	}
	// Two analyzers may ask at once for a function that no function here calls.
	unused := imports["go.laravel.com/db"].Scope().Lookup("Select").(*types.Func)
	var asked sync.WaitGroup
	for range 2 {
		asked.Go(func() {
			if needs := result.(*ended.Functions).Needs(unused); len(needs) != 1 {
				t.Errorf("Select has the needs %v", needs)
			}
		})
	}
	asked.Wait()
	want := []ended.Need{{Param: 0, Call: "db.Exec", Joins: true}, {Param: 1, Call: "db.Exec", Joins: true}}
	for _, name := range []string{"a", "b", "c", "d"} {
		if !reflect.DeepEqual(got[name], want) {
			t.Errorf("%s has the needs %v, not %v", name, got[name], want)
		}
	}
}

type packageImporter map[string]*types.Package

func (p packageImporter) Import(path string) (*types.Package, error) { return p[path], nil }
