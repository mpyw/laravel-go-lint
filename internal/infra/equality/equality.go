// Package equality reports the code that compares numeric.Decimal values as Go does,
// with ==. A Decimal holds a pointer to its number, so two equal amounts are the same
// for Go only when one is a copy of the other. Nothing fails: a branch isn't taken, or
// a key isn't found. Line numbers are those of go.laravel.com v0.5.0.
//
// Decimal is a struct of a *big.Int and a scale (numeric/numeric.go:41). Parse, the
// arithmetic, and a scan make a new *big.Int each time. Equal and Cmp compare the
// numbers (:254).
package equality

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/variable"
)

// A comparer is a function of the standard library that compares the elements of its
// first argument with ==.
type comparer struct {
	// with is the one that is given a function for it.
	with string
	// one reports whether that function gets one element, as d.Equal does, and not two.
	one bool
}

var comparers = map[string]comparer{
	"slices.Contains": {"slices.ContainsFunc", true},
	"slices.Index":    {"slices.IndexFunc", true},
	"slices.Equal":    {"slices.EqualFunc", false},
	"slices.Compact":  {"slices.CompactFunc", false},
}

// Run reports each comparison of two values that hold a Decimal, and each map with such
// a key.
func Run(pass *analysis.Pass) {
	c := checker{pass, map[*types.Var]bool{}}
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.ValueSpec)(nil)}, func(n ast.Node) {
		for _, name := range n.(*ast.ValueSpec).Names {
			if v, ok := pass.TypesInfo.Defs[name].(*types.Var); ok && len(n.(*ast.ValueSpec).Values) == 0 {
				c.empty[v] = true
			}
		}
	})
	in.Preorder([]ast.Node{(*ast.BinaryExpr)(nil), (*ast.SwitchStmt)(nil), (*ast.MapType)(nil), (*ast.CallExpr)(nil)}, func(n ast.Node) {
		switch n := n.(type) {
		case *ast.BinaryExpr:
			if n.Op == token.EQL || n.Op == token.NEQ {
				c.compare(n, n.Op.String(), n.X, n.Y)
			}
		case *ast.SwitchStmt:
			if n.Tag == nil {
				return
			}
			for _, clause := range n.Body.List {
				for _, value := range clause.(*ast.CaseClause).List {
					c.compare(value, "this case", n.Tag, value)
				}
			}
		case *ast.MapType:
			c.report(n, "this map", pass.TypesInfo.TypeOf(n.Key), "")
		case *ast.CallExpr:
			c.call(n)
		}
	})
}

type checker struct {
	pass *analysis.Pass
	// empty are the variables that are declared without a value.
	empty map[*types.Var]bool
}

// compare reports at the code that compares x with y, which what names.
func (c checker) compare(at ast.Node, what string, x, y ast.Expr) {
	switch {
	case c.zero(x) && c.zero(y):
		return
	case c.zero(x):
		c.unset(at, what, y)

		return
	case c.zero(y):
		c.unset(at, what, x)

		return
	}
	t, other := c.pass.TypesInfo.TypeOf(x), c.pass.TypesInfo.TypeOf(y)
	fix := ""
	if isDecimal(t) && isDecimal(other) {
		fix = write(what, operand(x)+".Equal("+types.ExprString(ast.Unparen(y))+")")
	}
	if types.IsInterface(t) {
		t = other
	}
	c.report(at, what, t, fix)
}

// unset reports the comparison of value with the zero Decimal, whose pointer is nil: no
// zero that was parsed, read, or computed has that. There is no report for a struct that
// holds a Decimal, where the comparison asks whether the struct was ever set.
func (c checker) unset(at ast.Node, what string, value ast.Expr) {
	if isDecimal(c.pass.TypesInfo.TypeOf(value)) {
		c.pass.ReportRangef(at, "%s takes an amount of zero that was parsed, read, or computed for another one than numeric.Decimal{}, since it compares the pointer that a numeric.Decimal holds: %s", what, write(what, operand(value)+".IsZero()"))
	}
}

// write is the fix of a comparison that what names, with call in its place.
func write(what, call string) string {
	switch what {
	case "==":
		return "write " + call
	case "!=":
		return "write !" + call
	}

	return "write " + call + " as a case of a switch without a value"
}

// call reports a call of one of comparers on a list of values that hold a Decimal.
func (c checker) call(call *ast.CallExpr) {
	fn := typeutil.StaticCallee(c.pass.TypesInfo, call)
	if fn == nil {
		return
	}
	to, ok := comparers[fn.FullName()]
	if !ok {
		return
	}
	// The type is read from the function, since one call may give all the arguments.
	list := c.pass.TypesInfo.TypeOf(call.Fun).(*types.Signature).Params().At(0).Type()
	slice, ok := list.Underlying().(*types.Slice)
	if !ok {
		return
	}
	fix := ""
	switch {
	case !isDecimal(slice.Elem()):
	case !to.one:
		fix = "call " + to.with + " with numeric.Decimal.Equal"
	case len(call.Args) == 2:
		fix = fmt.Sprintf("write %s(%s, %s.Equal)", to.with, types.ExprString(call.Args[0]), operand(call.Args[1]))
	}
	c.report(call, fn.FullName(), slice.Elem(), fix)
}

// report says that what doesn't take two equal values of t for equal ones, when t holds
// a Decimal.
func (c checker) report(at ast.Node, what string, t types.Type, fix string) {
	path, holds := find(t)
	if !holds {
		return
	}
	equal, holder := "amounts", "a numeric.Decimal holds"
	if name := types.TypeString(t, (*types.Package).Name); path != "" {
		equal, holder = "values of "+name, "the numeric.Decimal in "+path+" holds"
	} else if !isDecimal(t) {
		holder = "a " + name + " holds"
	}
	words := fmt.Sprintf("%s takes two equal %s for different ones, unless one is a copy of the other, since it compares the pointer that %s", what, equal, holder)
	if fix != "" {
		words += ": " + fix
	}
	c.pass.ReportRangef(at, "%s", words)
}

// zero reports whether e is certain to be the zero value of its type: a literal without
// a field, or a variable that is declared without a value and never assigned one.
func (c checker) zero(e ast.Expr) bool {
	switch e := ast.Unparen(e).(type) {
	case *ast.CompositeLit:
		return len(e.Elts) == 0
	case *ast.Ident:
		v, ok := c.pass.TypesInfo.Uses[e].(*types.Var)
		if !ok || !c.empty[v] {
			return false
		}
		for _, file := range c.pass.Files {
			if variable.Changed(c.pass.TypesInfo, file, v) {
				return false
			}
		}

		return true
	}

	return false
}

// operand writes e in front of a method's name.
func operand(e ast.Expr) string {
	e = ast.Unparen(e)
	code := types.ExprString(e)
	switch e.(type) {
	case *ast.StarExpr, *ast.UnaryExpr:
		return "(" + code + ")"
	}

	return code
}

func isDecimal(t types.Type) bool {
	return types.TypeString(types.Unalias(t), nil) == "go.laravel.com/numeric.Decimal"
}

// find finds the first Decimal that == reads in a value of t, and its place in it, such
// as Line.Price, or "" for the value itself. It doesn't look behind a pointer or in an
// interface: == doesn't, or nobody knows what it finds.
func find(t types.Type) (path string, holds bool) {
	switch u := t.Underlying().(type) {
	case *types.Array:
		if u.Len() > 0 {
			path, holds = find(u.Elem())

			return "[0]" + dotted(path), holds
		}
	case *types.Struct:
		// A type declared as numeric.Decimal has its fields.
		if u.NumFields() > 0 && u.Field(0).Pkg().Path() == "go.laravel.com/numeric" {
			return "", true
		}
		for field := range u.Fields() {
			// == skips a field without a name.
			if field.Name() == "_" {
				continue
			}
			if path, holds = find(field.Type()); holds {
				return field.Name() + dotted(path), true
			}
		}
	}

	return "", false
}

// dotted is path after the name of the field that holds it.
func dotted(path string) string {
	if path == "" || path[0] == '[' {
		return path
	}

	return "." + path
}
