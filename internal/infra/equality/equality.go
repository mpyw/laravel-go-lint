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
	"slices"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/typename"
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
	c := checker{pass: pass, starts: map[*types.Var]ast.Expr{}, copies: map[copied][]ast.Node{}, kept: map[[2]types.Object]bool{}}
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.ValueSpec)(nil), (*ast.AssignStmt)(nil), (*ast.FuncDecl)(nil), (*ast.FuncLit)(nil), (*ast.ForStmt)(nil), (*ast.RangeStmt)(nil)}, func(n ast.Node) {
		var names []ast.Expr
		var values []ast.Expr
		switch n := n.(type) {
		case *ast.FuncDecl, *ast.FuncLit:
			c.functions = append(c.functions, n)
		case *ast.ForStmt, *ast.RangeStmt:
			c.loops = append(c.loops, n)
		case *ast.ValueSpec:
			for _, name := range n.Names {
				names = append(names, name)
			}
			values = n.Values
		case *ast.AssignStmt:
			names, values = n.Lhs, n.Rhs
		}
		for i, name := range names {
			if len(values) == len(names) {
				c.keep(n, name, values[i])
			}
			id, ok := name.(*ast.Ident)
			if !ok {
				continue
			}
			// An assignment defines only the names that are new.
			v, ok := pass.TypesInfo.Defs[id].(*types.Var)
			switch {
			case !ok:
			case len(values) == 0:
				c.starts[v] = nil
			case len(values) == len(names):
				c.starts[v] = values[i]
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
	// starts has the value that each variable is declared with, or nil for one that is
	// declared without a value.
	starts map[*types.Var]ast.Expr
	// copies has the assignments of each copy.
	copies map[copied][]ast.Node
	// kept has the pairs of fields of one value of which one gets the other, as a method Save
	// does. Another method, such as Dirty, has another name for that value.
	kept map[[2]types.Object]bool
	// functions and loops are those of the package, each after the one around it.
	functions, loops []ast.Node
}

// A copied is an assignment of the value of from to to, a variable or a part of one. The code of
// each says which one it is.
type copied struct {
	of       types.Object
	to, from string
}

func (c checker) copy(to, from ast.Expr) copied {
	return copied{c.root(to), types.ExprString(ast.Unparen(to)), types.ExprString(ast.Unparen(from))}
}

// keep notes that n assigns from to to. An element of a list is no copy, since the code of its
// index says nothing about which one it is.
func (c checker) keep(n ast.Node, to, from ast.Expr) {
	made := c.copy(to, from)
	if made.of == nil {
		return
	}
	c.copies[made] = append(c.copies[made], n)
	if fields, ok := c.fields(to, from); ok {
		c.kept[fields] = true
	}
}

// fields are the fields that x and y are, when both are of one variable.
func (c checker) fields(x, y ast.Expr) (fields [2]types.Object, ok bool) {
	for i, e := range []ast.Expr{x, y} {
		sel, ok := ast.Unparen(e).(*ast.SelectorExpr)
		if !ok {
			return fields, false
		}
		fields[i] = c.pass.TypesInfo.ObjectOf(sel.Sel)
	}
	of := c.root(x)

	return fields, of != nil && of == c.root(y)
}

// root is the variable that e is, or is a field of, or points to, or nil.
func (c checker) root(e ast.Expr) types.Object {
	switch e := ast.Unparen(e).(type) {
	case *ast.Ident:
		return c.pass.TypesInfo.ObjectOf(e)
	case *ast.SelectorExpr:
		return c.root(e.X)
	case *ast.StarExpr:
		return c.root(e.X)
	}

	return nil
}

// copyOf reports whether to may be a copy of from where at compares them.
func (c checker) copyOf(at ast.Node, to, from ast.Expr) bool {
	of := c.root(from)
	for _, assign := range c.copies[c.copy(to, from)] {
		// Nobody knows which of two functions runs first.
		if assign.End() <= at.Pos() || c.function(assign) != c.function(at) {
			return true
		}
		// The next round of a loop compares them after the assignment. That asks whether
		// anything was assigned only for a value that the round before had too, and not for
		// the next one of a list.
		if of != nil && slices.ContainsFunc(c.loops, func(loop ast.Node) bool {
			return within(loop, assign.Pos()) && within(loop, at.Pos()) && !within(loop, of.Pos())
		}) {
			return true
		}
	}
	fields, ok := c.fields(to, from)

	return ok && len(c.copies[c.copy(to, from)]) == 0 && c.kept[fields]
}

// function is the innermost function around n, or nil.
func (c checker) function(n ast.Node) (around ast.Node) {
	for _, f := range c.functions {
		if within(f, n.Pos()) {
			around = f
		}
	}

	return around
}

func within(n ast.Node, pos token.Pos) bool { return n.Pos() <= pos && pos < n.End() }

// compare reports at the code that compares x with y, which what names. There is no
// report where == may be meant: a comparison with the zero value asks whether anything was
// ever set, and one of a struct with a copy that was made of it, whether anything was
// assigned since.
func (c checker) compare(at ast.Node, what string, x, y ast.Expr) {
	if c.zero(x) || c.zero(y) {
		return
	}
	t, other := c.pass.TypesInfo.TypeOf(x), c.pass.TypesInfo.TypeOf(y)
	if types.IsInterface(t) {
		t = other
	}
	if path, _ := find(t); path != "" && (c.copyOf(at, x, y) || c.copyOf(at, y, x)) {
		return
	}
	fix := ""
	if isDecimal(c.pass.TypesInfo.TypeOf(x)) && isDecimal(other) {
		call := operand(x) + ".Equal(" + types.ExprString(ast.Unparen(y)) + ")"
		switch {
		case what == "==":
			fix = "write " + call
		case what == "!=":
			fix = "write !" + call
		case !runs(x):
			fix = "write " + call + " as a case of a switch without a value"
		}
	}
	c.report(at, what, t, fix)
}

// runs reports whether e calls a function or receives from a chan. A switch does that
// once, and a call in each case would do it again.
func runs(e ast.Expr) bool {
	found := false
	ast.Inspect(e, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.CallExpr:
			found = true
		case *ast.UnaryExpr:
			found = found || n.Op == token.ARROW
		}

		return !found
	})

	return found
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

// misses say what a comparison does with two equal amounts, or with values that hold them.
var misses = map[string]string{
	"==":             "can be false for two equal %s",
	"!=":             "can be true for two equal %s",
	"this map":       "can hold two entries for equal %s",
	"slices.Equal":   "can be false for lists of equal %s",
	"slices.Compact": "can keep two equal %s",
}

// report says that what doesn't take two equal values of t for equal ones, when t holds
// a Decimal.
func (c checker) report(at ast.Node, what string, t types.Type, fix string) {
	path, holds := find(t)
	if !holds {
		return
	}
	many, one, why := "amounts", "amount", "pointers, not amounts"
	if path != "" {
		one = types.TypeString(t, (*types.Package).Name)
		many, why = "values of "+one, "the pointer in "+path+", not its amount"
	}
	missed := "can miss an equal " + one
	if format := misses[what]; format != "" {
		missed = fmt.Sprintf(format, many)
	}
	words := what + " " + missed + ", since it compares " + why
	if fix != "" {
		words += ": " + fix
	}
	c.pass.ReportRangef(at, "%s", words)
}

// zero reports whether e is certain to be the zero value of its type: a literal without
// a field, or a variable that is declared without a value and never gets one.
func (c checker) zero(e ast.Expr) bool {
	switch e := ast.Unparen(e).(type) {
	case *ast.CompositeLit:
		return len(e.Elts) == 0
	case *ast.Ident:
		v, ok := c.pass.TypesInfo.Uses[e].(*types.Var)
		if !ok {
			return false
		}
		start, ok := c.starts[v]

		return ok && start == nil && !c.set(v)
	}

	return false
}

// set reports whether anything may give v a value: the package, by an assignment, its
// address, or a method that takes its address, such as Scan, or another package that sees
// it.
func (c checker) set(v *types.Var) bool {
	if v.Exported() && v.Parent() == v.Pkg().Scope() {
		return true
	}
	for _, file := range c.pass.Files {
		if variable.Changed(c.pass.TypesInfo, file, v) || c.pointed(file, v) {
			return true
		}
	}

	return false
}

// pointed reports whether file calls a method of v that has a pointer receiver.
func (c checker) pointed(file *ast.File, v *types.Var) bool {
	found := false
	ast.Inspect(file, func(n ast.Node) bool {
		sel, ok := n.(*ast.SelectorExpr)
		if !ok {
			return !found
		}
		id, ok := ast.Unparen(sel.X).(*ast.Ident)
		if ok && c.pass.TypesInfo.Uses[id] == v {
			method, ok := c.pass.TypesInfo.Uses[sel.Sel].(*types.Func)
			if ok {
				_, pointer := types.Unalias(method.Signature().Recv().Type()).(*types.Pointer)
				found = found || pointer
			}
		}

		return !found
	})

	return found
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
	return typename.Is(t, "go.laravel.com/numeric.Decimal")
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
