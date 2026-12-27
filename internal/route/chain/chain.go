// Package chain follows a route or a router back through the calls that made it, also over
// the function of a Group and a variable that is given one router alone.
package chain

import (
	"go/ast"
	"go/types"
	"iter"

	"golang.org/x/tools/go/ast/inspector"

	"github.com/mpyw/laravel-go-lint/internal/route/registration"
)

// A Reader reads how a package makes its routers and routes.
type Reader struct {
	info *types.Info
	// from is the router or the route that each variable holds, when it is given one alone:
	// where it is declared, or as the parameter of the function that a Group is given.
	from map[types.Object]ast.Expr
}

// New reads the variables of a package.
func New(info *types.Info, in *inspector.Inspector) Reader {
	from := map[types.Object]ast.Expr{}
	in.Preorder([]ast.Node{(*ast.CallExpr)(nil), (*ast.AssignStmt)(nil)}, func(n ast.Node) {
		switch n := n.(type) {
		case *ast.CallExpr:
			if name, on := registration.RouterMethod(info, n); name == "Group" {
				if register, ok := ast.Unparen(n.Args[0]).(*ast.FuncLit); ok && len(register.Type.Params.List[0].Names) == 1 {
					from[info.Defs[register.Type.Params.List[0].Names[0]]] = on
				}
			}
		case *ast.AssignStmt:
			for i, left := range n.Lhs {
				id, ok := left.(*ast.Ident)
				switch {
				case !ok:
				case info.Defs[id] != nil:
					if len(n.Lhs) == len(n.Rhs) {
						from[info.Defs[id]] = n.Rhs[i]
					}
				default:
					// Which of the two it holds isn't known.
					from[info.Uses[id]] = nil
				}
			}
		}
	})
	// The blank identifier has no object, and neither has what isn't a variable.
	delete(from, nil)

	return Reader{info, from}
}

// Method is the name of the method of a router or of a route that call calls, and what it
// calls it on.
func (r Reader) Method(call *ast.CallExpr) (name string, on ast.Expr) {
	if name, on = registration.RouterMethod(r.info, call); on == nil {
		name, on = registration.RouteMethod(r.info, call)
	}

	return name, on
}

// Calls are the calls that made the router or the route e, with the name of the method that
// each calls, from the last to the first.
func (r Reader) Calls(e ast.Expr) iter.Seq2[string, *ast.CallExpr] {
	return func(yield func(string, *ast.CallExpr) bool) {
		for e != nil {
			call, isCall := ast.Unparen(e).(*ast.CallExpr)
			if !isCall {
				id, _ := ast.Unparen(e).(*ast.Ident)
				e = r.from[r.info.Uses[id]]

				continue
			}
			name, on := r.Method(call)
			if on != nil && !yield(name, call) {
				return
			}
			e = on
		}
	}
}
