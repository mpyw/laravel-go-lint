// Package destination reports the values that go.laravel.com/db can't scan
// rows into, such as a slice in q.GetInto(ctx, users), whose pointer it needs.
// The framework panics on one: SoleInto before the query runs, and every other
// function and method once the query has succeeded, whether or not it found a
// row. When the query fails, it returns the query's error instead.
package destination

import (
	"fmt"
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/mpyw/laravel-go-lint/internal/database/call"
	"github.com/mpyw/laravel-go-lint/internal/hint"
	"github.com/mpyw/laravel-go-lint/internal/model/schema"
)

// A need is what a function or a method does with its destination, which
// decides the values it panics on, and its words.
type need int

const (
	// rows scans every row, in scanSet, and needs a pointer to a slice.
	rows need = iota
	// sets scans each result set as rows does, into an element of a slice.
	sets
	// sole reads one row, in SoleInto, and needs a pointer.
	sole
	// row scans the first row, in scanOne, which needs a pointer.
	row
	// returned scans what a write returns, as rows does into a pointer to a
	// slice, and as row does into anything else.
	returned
)

// needs holds each exported function and method that takes a destination.
// TestNeedsAreTheFrameworks reads them from the framework's source.
var needs = map[string]map[string]need{
	call.DB:   {"SelectInto": rows, "SelectOneInto": row, "SelectSets": sets},
	call.Conn: {"SelectInto": rows, "SelectOneInto": row, "SelectSets": sets},
	call.Query: {
		"GetInto": rows, "FirstInto": row, "FindInto": row, "SoleInto": sole,
		"InsertReturningInto": returned, "UpdateReturningInto": returned, "DeleteReturningInto": returned,
	},
}

// place is the place of the destination among the arguments of each, after
// the context.
const place = 1

// The framework's words (db/scan.go:616, db/read.go:688), with the type that
// its %T prints, and those of reflect's Value.Elem, which scanOne calls
// without a check (db/scan.go:672), with a kind. TestCheckIsTheFrameworks
// reads the framework's from its source.
const (
	rowsFormat = "scanning rows needs a pointer to a slice, but it was given %s"
	soleFormat = "Sole needs a pointer, but it was given %s"
	elemFormat = "reflect: call of reflect.Value.Elem on %s Value"
)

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
			if words := refused(needed, pass.TypesInfo.Types[value]); words != "" {
				pass.ReportRangef(value, "%s", hint.Add(words, fix(pass.TypesInfo, c.Name, needed, value)))
			}
		}
	})
}

// every holds the function or method that reads every row, for each that reads one of the
// rows that its query finds. FindInto reads the row of one ID.
var every = map[string]string{"FirstInto": "GetInto", "SelectOneInto": "SelectInto"}

// single holds the function or method that reads one row, for each that reads every row
// into its one destination.
var single = map[string]string{"GetInto": "FirstInto", "SelectInto": "SelectOneInto"}

// fix is the hint for the destination value, which the function or method name refuses.
// The words of reflect say nothing of the call, and a pointer to what can hold no column,
// such as a slice of rows, fails in the driver instead. The other words don't say how to
// read one row into a pointer to a struct. It is "" when the words show what to change, or
// when no fix is certain.
func fix(info *types.Info, name string, needed need, value ast.Expr) string {
	t := info.TypeOf(value)
	if formats[needed] == elemFormat {
		switch u := t.Underlying().(type) {
		case *types.Slice:
			if needed == row && !types.Identical(u.Elem().Underlying(), types.Typ[types.Uint8]) {
				if every[name] == "" {
					return ""
				}

				return "to read every row, use " + every[name] + " with a pointer to the slice"
			}
		case *types.Struct, *types.Basic:
		default:
			return ""
		}

		if info.Types[value].Addressable() {
			return "give " + name + " a pointer, such as &" + types.ExprString(ast.Unparen(value))
		}

		return "give " + name + " a pointer"
	}
	p, ok := t.Underlying().(*types.Pointer)
	if !ok || single[name] == "" {
		return ""
	}
	if _, ok := p.Elem().Underlying().(*types.Struct); !ok {
		return ""
	}

	return "for one row, use " + single[name]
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

// formats holds the words of the panic of each need but sets.
var formats = map[need]string{rows: rowsFormat, sole: soleFormat, row: elemFormat, returned: elemFormat}

// refused gives the words of the panic that value raises where needed says,
// or "" when the framework takes it, or when that isn't known: its type is an
// interface's or a type parameter's, or the words name a type that %T prints
// in a way schema.TypeString doesn't follow.
func refused(needed need, value types.TypeAndValue) string {
	if value.IsNil() {
		switch needed {
		case returned:
			// The framework crashes on a nil before it has words for it.
			return ""
		case row:
			return fmt.Sprintf(elemFormat, "zero")
		}

		return fmt.Sprintf(formats[needed], "<nil>")
	}
	// A type parameter's underlying type is its constraint, an interface.
	switch t := value.Type.Underlying().(type) {
	case *types.Interface:
		return ""
	case *types.Pointer:
		if _, ok := t.Elem().Underlying().(*types.Slice); ok || needed != rows {
			return ""
		}
	}
	if formats[needed] == elemFormat {
		return fmt.Sprintf(elemFormat, schema.ReadKind(value.Type))
	}

	return schema.TypeWords(formats[needed], value.Type)
}
