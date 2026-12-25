//declscope:namespace builder
package builder

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

// runUnread reports q = q.Where("active", "=", true) when nothing else reads q, as in
// a function that is given q and doesn't return it. A caller's q stays as it was.
func runUnread(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	// changed are the calls that give a variable its own changed copy, and own are the
	// names in them that stand for the variable.
	changed := map[*types.Var][]*ast.CallExpr{}
	own := map[*ast.Ident]bool{}
	in.Preorder([]ast.Node{(*ast.AssignStmt)(nil)}, func(n ast.Node) {
		assign := n.(*ast.AssignStmt)
		if assign.Tok != token.ASSIGN || len(assign.Lhs) != len(assign.Rhs) {
			return
		}
		for i, e := range assign.Lhs {
			id, ok := e.(*ast.Ident)
			if !ok {
				continue
			}
			v, ok := pass.TypesInfo.Uses[id].(*types.Var)
			if !ok || v.Kind() != types.LocalVar && v.Kind() != types.ParamVar && v.Kind() != types.RecvVar {
				continue
			}
			call, ok := ast.Unparen(assign.Rhs[i]).(*ast.CallExpr)
			if !ok {
				continue
			}
			if from := startOf(pass, call); from != nil && pass.TypesInfo.Uses[from] == v {
				changed[v] = append(changed[v], call)
				own[id], own[from] = true, true
			}
		}
	})
	for id, obj := range pass.TypesInfo.Uses {
		if v, ok := obj.(*types.Var); ok && !own[id] {
			delete(changed, v)
		}
	}
	for v, calls := range changed {
		for _, call := range calls {
			if meant(pass, call, false) {
				continue
			}
			fn, b, _ := called(pass, call)
			pass.ReportRangef(call, "this call of %s has no effect, since nothing uses the new %s that it gives %s", fn.Name(), b.Returns, v.Name())
		}
	}
}

// startOf is the variable that a chain of builders starts from, as q in
// q.Where("id", ">", 1).Limit(5) or ctx in log.With(ctx, "tenant", id).
func startOf(pass *analysis.Pass, call *ast.CallExpr) *ast.Ident {
	for {
		fn, b, ok := called(pass, call)
		if !ok || b.Makes || !quiet(pass, call, fn, b) {
			return nil
		}
		// Each builder that isn't a method is given the value that it copies first.
		var from ast.Expr
		if sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr); ok && fn.Signature().Recv() != nil {
			from = sel.X
		} else {
			from = call.Args[0]
		}
		switch x := ast.Unparen(from).(type) {
		case *ast.Ident:
			return x
		case *ast.CallExpr:
			call = x
		default:
			return nil
		}
	}
}
