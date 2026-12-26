// Package migrations reports the mistakes in a package's list of migrations,
// var All = []db.Migration{...}: an entry that go.laravel.com/db refuses to
// run, and a file of database/migrations that the list leaves out, which
// migrate skips without a word.
package migrations

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/mpyw/laravel-go-lint/internal/database/call"
	"github.com/mpyw/laravel-go-lint/internal/hint"
	"github.com/mpyw/laravel-go-lint/internal/typename"
)

// The framework's words (db/migrate.go:267, :269, :271, laravel/migrate.go:477),
// with the migration's name. TestEntriesAreTheFrameworks and
// TestFilesAreTheFrameworks read them from its source.
const (
	namelessFormat = "a migration has no name"
	runlessFormat  = "the migration `%s` has no Run function"
	repeatedFormat = "two migrations are named `%s`"
	unlistedFormat = "The migration in `" + directory + "/%s.go` isn't in `All`, so `migrate` doesn't run it."
)

// directory is where the framework looks for migration files, below the
// application's base path (laravel/migrate.go:39).
const directory = "database/migrations"

// file matches the names of migration files (laravel/migrate.go:484).
var file = regexp.MustCompile(`^\d{4}_\d{2}_\d{2}_\d{6}_\w+\.go$`)

// The places of Name and Run in db.Migration.
const (
	nameField = iota
	runField
)

// Run reports the mistakes in the package's list. It is silent on a list that
// isn't one literal, and on one that the package uses, since an init function
// may complete it.
func Run(pass *analysis.Pass) {
	all, list := declared(pass)
	if list == nil || slices.ContainsFunc(list.Elts, keyed) {
		return
	}
	used, changed := uses(pass, all)
	if changed {
		return
	}
	names, known := entries(pass, list)
	// A file that this build leaves out may use the function of one that looks
	// unused.
	if !known || slices.ContainsFunc(pass.IgnoredFiles, func(name string) bool { return !test(name) }) {
		return
	}
	run := all.Type().Underlying().(*types.Slice).Elem().Underlying().(*types.Struct).Field(runField).Type()
	// The functions of each file that an entry could run.
	holds := map[string][]string{}
	scope := pass.Pkg.Scope()
	for _, name := range scope.Names() {
		obj := scope.Lookup(name)
		at := fileAt(pass, obj.Pos())
		if fn, ok := obj.(*types.Func); ok && types.Identical(fn.Type(), run) {
			holds[at] = append(holds[at], name)
		}
		// Another package may use an exported name.
		if obj.Exported() {
			used[at] = true
		}
	}
	for _, f := range pass.Files {
		at := fileAt(pass, f.FileStart)
		dir, base := path.Split(filepath.ToSlash(at))
		name := strings.TrimSuffix(base, ".go")
		if _, listed := names[name]; listed || len(holds[at]) == 0 || used[at] || test(at) {
			continue
		}
		if strings.HasSuffix(dir, "/"+directory+"/") && file.MatchString(base) {
			pass.ReportRangef(f.Name, "%s", hint.Add(fmt.Sprintf(unlistedFormat, name), listing(name, holds[at])))
		}
	}
}

// listing is the hint that gives the entry of a file's migration, or "" when the file has
// more than one function that it could run. The framework sorts the entries by name, so
// the place in the list doesn't matter (db/migrate.go:255).
func listing(name string, functions []string) string {
	if len(functions) != 1 {
		return ""
	}

	return `to run it, add {Name: "` + name + `", Run: ` + functions[0] + "} to All"
}

// declared gives the package's variable All when it is a []db.Migration, and
// the literal that it is set to, or nil when it is set to anything else.
func declared(pass *analysis.Pass) (*types.Var, *ast.CompositeLit) {
	for _, set := range pass.TypesInfo.InitOrder {
		v := set.Lhs[0]
		if v.Name() == "All" && typename.Is(v.Type().Underlying(), "[]"+call.DB+".Migration") && !test(fileAt(pass, v.Pos())) {
			list, _ := set.Rhs.(*ast.CompositeLit)

			return v, list
		}
	}

	return nil, nil
}

// keyed reports whether an element of a literal has a key. In a list, that is
// an index, which may leave a gap or change the order.
func keyed(elt ast.Expr) bool {
	_, ok := elt.(*ast.KeyValueExpr)

	return ok
}

// entries reports each entry of list that Migrator.check refuses
// (db/migrate.go:262), once the refused ones before it are gone. It gives the
// names in the list, and false when it can't read them all.
func entries(pass *analysis.Pass, list *ast.CompositeLit) (map[string]bool, bool) {
	// The value says whether the framework gets past an entry of the name.
	names, known := map[string]bool{}, true
	for _, elt := range list.Elts {
		entry, ok := elt.(*ast.CompositeLit)
		if !ok {
			known = false
			continue
		}
		value := constant.MakeString("")
		if e := field(entry, nameField, "Name"); e != nil {
			value = pass.TypesInfo.Types[e].Value
		}
		if value == nil {
			known = false
			continue
		}
		name := constant.StringVal(value)
		run := field(entry, runField, "Run")
		runs := run != nil && !pass.TypesInfo.Types[run].IsNil()
		switch {
		case name == "":
			pass.ReportRangef(entry, namelessFormat)
		case !runs:
			pass.ReportRangef(entry, runlessFormat, name)
		case names[name]:
			pass.ReportRangef(entry, repeatedFormat, name)
		}
		names[name] = names[name] || runs
	}

	return names, known
}

// field gives the value that entry gives a field, or nil when it gives none.
func field(entry *ast.CompositeLit, place int, name string) ast.Expr {
	for i, elt := range entry.Elts {
		switch kv, ok := elt.(*ast.KeyValueExpr); {
		case !ok && i == place:
			return elt
		case ok && kv.Key.(*ast.Ident).Name == name:
			return kv.Value
		}
	}

	return nil
}

// uses gives the files that hold something the rest of the package uses, or a
// function that the file itself gives to a variable or uses in init, or an
// exported method, and whether the package uses all. It leaves the package's tests out.
func uses(pass *analysis.Pass, all *types.Var) (files map[string]bool, changed bool) {
	files = map[string]bool{}
	for _, f := range pass.Files {
		own := fileAt(pass, f.FileStart)
		if test(own) {
			continue
		}
		for _, decl := range f.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			// Another package may call an exported method, on a value that it gets.
			if ok && fn.Recv != nil && fn.Name.IsExported() {
				files[own] = true
			}
			starts := !ok || fn.Recv == nil && fn.Name.Name == "init"
			ast.Inspect(decl, func(n ast.Node) bool {
				id, ok := n.(*ast.Ident)
				if !ok {
					return true
				}
				obj := pass.TypesInfo.Uses[id]
				if obj == nil || obj.Pkg() != pass.Pkg {
					return true
				}
				changed = changed || obj == all
				_, function := obj.(*types.Func)
				if at := fileAt(pass, obj.Pos()); at != own || starts && function {
					files[at] = true
				}

				return true
			})
		}
	}

	return files, changed
}

// fileAt gives the path of the file that holds pos, whatever a line directive
// calls it.
func fileAt(pass *analysis.Pass, pos token.Pos) string {
	return pass.Fset.File(pos).Name()
}

// test reports whether Go builds the file only for tests. The framework leaves
// the same files out (laravel/migrate.go:503).
func test(name string) bool {
	return strings.HasSuffix(name, "_test.go")
}
