// Package destination reports the values that go.laravel.com/db can't scan
// rows into, such as a slice in q.GetInto(ctx, users), whose pointer it needs.
// The framework panics on one before the query runs. Line numbers are those of
// go.laravel.com v0.6.0.
package destination

import (
	"go/ast"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/mpyw/laravel-go-lint/internal/database/call"
	"github.com/mpyw/laravel-go-lint/internal/hint"
	"github.com/mpyw/laravel-go-lint/internal/model/schema"
	"github.com/mpyw/laravel-go-lint/internal/variable"
)

// A need is what a function or a method does with its destination, which
// decides the values it panics on, and its words.
type need int

const (
	// rows reads every row, and needs a pointer to a slice.
	rows need = iota
	// sets reads each result set as rows does, into an element of a slice.
	sets
	// sole reads one row, in SoleInto, and needs a pointer.
	sole
	// row reads the first row, or what a write returns, and needs a pointer.
	row
)

// needs holds each exported function and method that takes a destination.
// TestNeedsAreTheFrameworks reads them from the framework's source.
var needs = map[string]map[string]need{
	call.DB:   {"SelectInto": rows, "SelectOneInto": row, "SelectSets": sets},
	call.Conn: {"SelectInto": rows, "SelectOneInto": row, "SelectSets": sets},
	call.Query: {
		"GetInto": rows, "FirstInto": row, "FindInto": row, "SoleInto": sole,
		"InsertReturningInto": row, "UpdateReturningInto": row, "DeleteReturningInto": row,
	},
}

// place is the place of the destination among the arguments of each, after
// the context.
const place = 1

// says holds the framework's words for a destination of another type than it
// needs, and for a nil one of the right type, with the type that its %T prints.
type says struct{ other, null string }

// panics holds the words of each need but sets (checkSlicePointer and
// checkRowPointer, db/scan.go:613-637). TestCheckIsTheFrameworks reads them from
// the framework's source.
var panics = map[need]says{
	rows: {
		"scanning rows needs a pointer to a slice, but it was given %s",
		"scanning rows needs a non-nil pointer to a slice, but it was given a nil %s",
	},
	sole: {"Sole needs a pointer, but it was given %s", "Sole needs a non-nil pointer, but it was given a nil %s"},
	row: {
		"scanning a row needs a pointer, but it was given %s",
		"scanning a row needs a non-nil pointer, but it was given a nil %s",
	},
}

// Run reports each destination that the framework panics on. Of the
// destinations of SelectSets, it reads those that a literal in the call holds.
func Run(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		c := call.Of(pass.TypesInfo, n.(*ast.CallExpr))
		needed, ok := needs[c.Owner][c.Name]
		if !ok || place >= len(c.Args) {
			return
		}
		values := []ast.Expr{c.Args[place]}
		if needed == sets {
			needed, values = rows, elements(c.Args[place])
		}
		for _, value := range values {
			if words := refused(pass, needed, value); words != "" {
				change := fix(pass.TypesInfo.TypeOf(value), c.Name)
				if v := unset(pass, value); v != nil && change == "" {
					change = v.Name() + " is nil here: set it with new first"
				}
				pass.ReportRangef(value, "%s", hint.Add(words, change))
			}
		}
	})
}

// every holds the function or method that reads every row, for each that reads one of the
// rows that its query finds. FindInto reads the row of one ID, and SoleInto the only one.
var every = map[string]string{"FirstInto": "GetInto", "SelectOneInto": "SelectInto"}

// single holds the function or method that reads one row, for each that reads every row
// into its one destination.
var single = map[string]string{"GetInto": "FirstInto", "SelectInto": "SelectOneInto"}

// fix is the hint for a destination of type t, which the function or method name refuses.
// The words say that it needs a pointer. They don't say that a pointer to a slice of rows
// fails in the driver where one row is read, nor how to read one row into a pointer to a
// struct. It is "" when the words show what to change, or when no fix is certain.
func fix(t types.Type, name string) string {
	switch u := t.Underlying().(type) {
	case *types.Slice:
		if every[name] != "" && !types.Identical(u.Elem().Underlying(), types.Typ[types.Uint8]) {
			return "to read every row, use " + every[name] + " with a pointer to the slice"
		}
	case *types.Pointer:
		if _, ok := u.Elem().Underlying().(*types.Struct); ok && single[name] != "" {
			return "for one row, use " + single[name]
		}
	}

	return ""
}

// elements gives the elements of a composite literal of a slice, and none of
// any other expression.
func elements(e ast.Expr) []ast.Expr {
	lit, ok := ast.Unparen(e).(*ast.CompositeLit)
	if !ok {
		return nil
	}
	var out []ast.Expr
	for _, elt := range lit.Elts {
		if kv, ok := elt.(*ast.KeyValueExpr); ok {
			elt = kv.Value
		}
		out = append(out, elt)
	}

	return out
}

// refused gives the words of the panic that value raises where needed says,
// or "" when the framework takes it, or when that isn't known: its type is an
// interface's or a type parameter's, it is a pointer that isn't known to be nil, or the
// words name a type that %T prints in a way schema.TypeString doesn't follow.
func refused(pass *analysis.Pass, needed need, value ast.Expr) string {
	words := panics[needed]
	t := pass.TypesInfo.TypeOf(value)
	// A type parameter's underlying type is its constraint, an interface.
	switch u := t.Underlying().(type) {
	case *types.Interface:
		return ""
	case *types.Pointer:
		if _, ok := u.Elem().Underlying().(*types.Slice); !ok && needed == rows {
			break
		}
		if !convertsNil(pass.TypesInfo, value) && unset(pass, value) == nil {
			return ""
		}

		return schema.TypeWords(words.null, t)
	}

	return schema.TypeWords(words.other, t)
}

// unset gives the variable that e names when it is nil on every run: a function
// declares it without a value, or with a nil one, and no code of the file
// assigns it or takes its address. It is nil for any other expression.
func unset(pass *analysis.Pass, e ast.Expr) *types.Var {
	id, ok := ast.Unparen(e).(*ast.Ident)
	if !ok {
		return nil
	}
	v, ok := pass.TypesInfo.Uses[id].(*types.Var)
	if !ok || v.Parent() == pass.Pkg.Scope() {
		return nil
	}
	in := slices.IndexFunc(pass.Files, func(f *ast.File) bool { return f.FileStart <= id.Pos() && id.Pos() < f.FileEnd })
	file, null := pass.Files[in], false
	ast.Inspect(file, func(n ast.Node) bool {
		if spec, ok := n.(*ast.ValueSpec); ok {
			i := slices.IndexFunc(spec.Names, func(name *ast.Ident) bool { return pass.TypesInfo.Defs[name] == v })
			null = null || i >= 0 && (len(spec.Values) == 0 || i < len(spec.Values) && isNil(pass.TypesInfo, spec.Values[i]))
		}

		return !null
	})
	if !null || variable.Changed(pass.TypesInfo, file, v) {
		return nil
	}

	return v
}

// isNil reports whether e is nil, or a conversion of it.
func isNil(info *types.Info, e ast.Expr) bool {
	return info.Types[ast.Unparen(e)].IsNil() || convertsNil(info, e)
}

// convertsNil reports whether e is a conversion of nil, as (*User)(nil).
func convertsNil(info *types.Info, e ast.Expr) bool {
	c, ok := ast.Unparen(e).(*ast.CallExpr)

	return ok && info.Types[c.Fun].IsType() && info.Types[c.Args[0]].IsNil()
}
