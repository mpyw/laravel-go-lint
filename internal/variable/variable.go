// Package variable tells whether a function may change a variable that a check
// takes for the value it started with, and whether a constant has a name that code may
// compare.
package variable

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"
)

// Changed reports whether code, such as a function's body, assigns v, assigns
// the value it points to (*v = ...), which drops what was added before, or takes
// v's address, which lets other code assign it. It doesn't read the statements of but.
func Changed(info *types.Info, code ast.Node, v *types.Var, but ...ast.Node) bool {
	is := func(e ast.Expr) bool {
		id, ok := ast.Unparen(e).(*ast.Ident)

		return ok && info.Uses[id] == v
	}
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
