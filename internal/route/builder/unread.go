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
//
//declscope:shared // Run of builder.go starts with it
func runUnread(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	// changed are the calls that give a variable its own changed copy, and own are the
	// names in them that stand for the variable.
	changed := map[*types.Var][]*ast.CallExpr{}
	own := map[*ast.Ident]bool{}
	in.WithStack([]ast.Node{(*ast.AssignStmt)(nil)}, func(n ast.Node, push bool, stack []ast.Node) bool {
		assign := n.(*ast.AssignStmt)
		if !push || assign.Tok != token.ASSIGN || len(assign.Lhs) != len(assign.Rhs) {
			return true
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
				if !checked(pass, call, stack) {
					changed[v] = append(changed[v], call)
				}
				own[id], own[from] = true, true
			}
		}

		return true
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
			fn, _, _ := called(pass, call)
			pass.ReportRangef(call, "this %s changes nothing, since nothing uses the new %s", fn.Name(), v.Name())
		}
	}
}
