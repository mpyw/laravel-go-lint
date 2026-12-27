// Package variable tells whether a function may change a variable that a check
// takes for the value it started with, what that value is, and whether a constant has a name
// that code may compare.
package variable

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/ast/inspector"
)

// Changed reports whether code, such as a function's body, assigns v, assigns
// the value it points to (*v = ...), which drops what was added before, or takes
// v's address, which lets other code assign it. It doesn't read the statements of but.
func Changed(info *types.Info, code ast.Node, v *types.Var, but ...ast.Node) bool {
	is := func(e ast.Expr) bool { return names(info, e, v) }
	found := false
	ast.Inspect(code, func(n ast.Node) bool {
		if slices.Contains(but, n) {
			return false
		}
		switch n := n.(type) {
		case *ast.AssignStmt:
			found = found || slices.ContainsFunc(n.Lhs, func(e ast.Expr) bool {
				if star, ok := ast.Unparen(e).(*ast.StarExpr); ok {
					e = star.X
				}

				return is(e)
			})
		case *ast.RangeStmt:
			found = found || n.Tok == token.ASSIGN && (n.Key != nil && is(n.Key) || n.Value != nil && is(n.Value))
		case *ast.UnaryExpr:
			found = found || n.Op == token.AND && is(n.X)
		}

		return !found
	})

	return found
}

// ChangedElement reports whether code assigns an element of the list v, as in
// All[0] = jobs.Ping{}, or takes the address of one.
func ChangedElement(info *types.Info, code ast.Node, v *types.Var) bool {
	element := func(e ast.Expr) bool {
		index, ok := ast.Unparen(e).(*ast.IndexExpr)

		return ok && names(info, index.X, v)
	}
	found := false
	ast.Inspect(code, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.AssignStmt:
			found = found || slices.ContainsFunc(n.Lhs, element)
		case *ast.UnaryExpr:
			found = found || n.Op == token.AND && element(n.X)
		}

		return !found
	})

	return found
}

// names reports whether e is the name of v, with that of its package or without.
func names(info *types.Info, e ast.Expr, v *types.Var) bool {
	e = ast.Unparen(e)
	if selector, ok := e.(*ast.SelectorExpr); ok {
		e = selector.Sel
	}
	id, ok := e.(*ast.Ident)

	return ok && info.Uses[id] == v
}

// Literal reports whether e is a value written out, without a name in it. A constant with a
// name may have another value in another build, so code may compare it before it uses it, as
// in if key == "" { return nil }.
func Literal(e ast.Expr) bool {
	named := false
	ast.Inspect(e, func(n ast.Node) bool {
		_, ok := n.(*ast.Ident)
		named = named || ok

		return !named
	})

	return !named
}

// Text returns the constant string that e is. An empty one counts only when it is written
// out: code compares a named one with "" before it uses it.
func Text(info *types.Info, e ast.Expr) (string, bool) {
	value := info.Types[e].Value
	if value == nil || value.Kind() != constant.String {
		return "", false
	}
	text := constant.StringVal(value)

	return text, text != "" || Literal(e)
}

// Seen reports whether the name of v, written at pos, stands for v.
func Seen(pass *analysis.Pass, v *types.Var, pos token.Pos) bool {
	_, seen := pass.Pkg.Scope().Innermost(pos).LookupParent(v.Name(), pos)

	return seen == v
}

// Names reports whether the name of the parameter id, written at pos in code, stands for
// what the parameter was given: it has a name that can be used, no other variable has
// that name there, and code doesn't change it.
func Names(pass *analysis.Pass, code ast.Node, id *ast.Ident, pos token.Pos) bool {
	v := pass.TypesInfo.Defs[id].(*types.Var)

	return Seen(pass, v, pos) && !Changed(pass.TypesInfo, code, v)
}

// Start returns the value that the local variable named by id is declared with, or nil for one
// that starts as the zero value of its type. It reports false when the variable is declared in
// another way, such as a parameter, or when the function that declares it uses it for anything
// but to select what keeps allows. in is a node of that function.
func Start(info *types.Info, in inspector.Cursor, id *ast.Ident, keeps func(*types.Selection) bool) (value ast.Expr, ok bool) {
	v, ok := info.Uses[id].(*types.Var)
	if !ok || v.Parent() == nil || v.Parent() == v.Pkg().Scope() {
		return nil, false
	}
	// The outermost function around the name declares the variable, or holds the one that
	// does.
	function := in
	for enclosing := range in.Enclosing((*ast.FuncDecl)(nil), (*ast.FuncLit)(nil)) {
		function = enclosing
	}
	declared := false
	for c := range function.Preorder((*ast.Ident)(nil)) {
		other := c.Node().(*ast.Ident)
		switch {
		case info.Defs[other] == v:
			_, i := c.ParentEdge()
			switch parent := c.Parent().Node().(type) {
			case *ast.AssignStmt:
				if len(parent.Lhs) == len(parent.Rhs) {
					value, declared = parent.Rhs[i], true
				}
			case *ast.ValueSpec:
				if len(parent.Names) == len(parent.Values) {
					value = parent.Values[i]
				}
				declared = value != nil || len(parent.Values) == 0
			}
		case info.Uses[other] == v:
			selector, ok := c.Parent().Node().(*ast.SelectorExpr)
			if !ok || !keeps(info.Selections[selector]) {
				return nil, false
			}
		}
	}

	return value, declared
}
