// Package seeders reports a seeder that never runs, since an earlier one of its
// list has its name, such as the second of
//
//	[]laravel.Seeder{{Name: "users", Run: users}, {Name: "users", Run: teams}}
//
// A run of db:seed runs each name once, and laravel.CallSeeder and App.Seed find
// the first of a name (laravel/seed.go:135, :236). The framework says nothing.
package seeders

import (
	"go/ast"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/mpyw/laravel-go-lint/internal/database/call"
)

// The report, with the seeder's name and what to do, and the two things to do.
const (
	format = "this seeder never runs, since an earlier one in the list has the name `%s` too: %s"

	rename = "give it a name of its own"
	remove = "remove it, as the earlier one runs the same function"
)

// Run reports the seeders of each list that is written out as the value of a
// variable of the package, or as the Seeders of a laravel.Options or a
// laravel.Package.
func Run(pass *analysis.Pass) {
	used := used(pass)
	for _, set := range pass.TypesInfo.InitOrder {
		// The rest of the package may change the list, or choose from it.
		if !used[set.Lhs[0]] {
			list(pass, set.Rhs)
		}
	}
	for _, file := range pass.Files {
		ast.Inspect(file, func(n ast.Node) bool {
			if kv, ok := n.(*ast.KeyValueExpr); ok {
				if id, ok := kv.Key.(*ast.Ident); ok && id.Name == "Seeders" {
					list(pass, kv.Value)
				}
			}

			return true
		})
	}
}

// used gives what the package uses outside its tests.
func used(pass *analysis.Pass) map[types.Object]bool {
	used := map[types.Object]bool{}
	for id, obj := range pass.TypesInfo.Uses {
		if !strings.HasSuffix(pass.Fset.File(id.Pos()).Name(), "_test.go") {
			used[obj] = true
		}
	}

	return used
}

// list reports the seeders of e that have the name of an earlier one, when e is a
// []laravel.Seeder that is written out.
func list(pass *analysis.Pass, e ast.Expr) {
	lit, ok := ast.Unparen(e).(*ast.CompositeLit)
	if !ok || types.TypeString(pass.TypesInfo.TypeOf(lit).Underlying(), nil) != "[]go.laravel.com.Seeder" {
		return
	}
	runs := map[string]ast.Expr{}
	for _, elt := range lit.Elts {
		// An element with an index, or in a variable, isn't read.
		entry, ok := elt.(*ast.CompositeLit)
		if !ok {
			continue
		}
		name, run := seeder(pass, entry)
		if run == nil {
			continue
		}
		earlier := runs[name]
		if earlier == nil {
			runs[name] = run
			continue
		}
		fix := rename
		if fn := function(pass, run); fn != nil && fn == function(pass, earlier) {
			fix = remove
		}
		pass.ReportRangef(entry, format, name, fix)
	}
}

// seeder gives the name and the function of a laravel.Seeder whose fields have
// keys. It gives no function when the name isn't a constant.
func seeder(pass *analysis.Pass, lit *ast.CompositeLit) (name string, run ast.Expr) {
	named := false
	for _, elt := range lit.Elts {
		kv, ok := elt.(*ast.KeyValueExpr)
		if !ok {
			return "", nil
		}
		switch kv.Key.(*ast.Ident).Name {
		case "Name":
			name, named = call.Text(pass.TypesInfo, kv.Value)
		case "Run":
			run = kv.Value
		}
	}
	if !named {
		return "", nil
	}

	return name, run
}

// function gives the function that e names, or nil. A method runs with its value,
// so its name doesn't say what runs.
func function(pass *analysis.Pass, e ast.Expr) *types.Func {
	e = ast.Unparen(e)
	if sel, ok := e.(*ast.SelectorExpr); ok {
		e = sel.Sel
	}
	id, ok := e.(*ast.Ident)
	if !ok {
		return nil
	}
	fn, ok := pass.TypesInfo.Uses[id].(*types.Func)
	if !ok || fn.Signature().Recv() != nil {
		return nil
	}

	return fn
}
