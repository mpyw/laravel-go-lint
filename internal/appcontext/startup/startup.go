// Package startup tells whether a call is given the context that ViewFuncs has while
// the application starts, which has no application. Line numbers are those of
// go.laravel.com v0.5.0.
//
// laravel.New parses the views, and calls every ViewFuncs with context.Background()
// for the names of the functions (views.go:88, internal/viewset/viewset.go:238). A
// later render calls it again with its own context. So a call that runs each time
// ViewFuncs does panics when the application starts. When the views are read from
// disk, as in debug mode, it panics at the first render (views.go:31).
package startup

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/ast/edge"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/variable"
)

const pkg = "go.laravel.com"

// Hint says why the context of ViewFuncs has no application, and where the call goes.
const Hint = "ViewFuncs runs at startup without the app: call it in a returned function"

// Empty reports whether arg, given to the call at cur, is the context of a function
// literal that is a ViewFuncs, and every run of the literal gets to the call.
func Empty(pass *analysis.Pass, cur inspector.Cursor, arg ast.Expr) bool {
	id, ok := ast.Unparen(arg).(*ast.Ident)
	if !ok {
		return false
	}
	var lit inspector.Cursor
	for at := range cur.Enclosing((*ast.FuncLit)(nil)) {
		lit = at

		break
	}
	if lit.Inspector() == nil || !given(pass.TypesInfo, lit) {
		return false
	}
	fn := lit.Node().(*ast.FuncLit)
	params := fn.Type.Params.List[0].Names
	if len(params) == 0 {
		return false
	}

	return variable.Names(pass, fn.Body, params[0], arg.Pos()) && pass.TypesInfo.Uses[id] == pass.TypesInfo.Defs[params[0]] && reached(cur, lit)
}

// given reports whether the literal at lit is written as a ViewFuncs of laravel.Options
// or of a laravel.Registrar.
func given(info *types.Info, lit inspector.Cursor) bool {
	parent := lit.Parent()
	for {
		if _, ok := parent.Node().(*ast.ParenExpr); !ok {
			break
		}
		lit, parent = parent, parent.Parent()
	}
	switch n := parent.Node().(type) {
	case *ast.KeyValueExpr:
		key, ok := n.Key.(*ast.Ident)

		return ok && options(info.Uses[key])
	case *ast.AssignStmt:
		// A literal is a value that is assigned, and nothing that takes one.
		_, i := lit.ParentEdge()
		sel, ok := ast.Unparen(n.Lhs[i]).(*ast.SelectorExpr)

		return ok && options(info.Uses[sel.Sel])
	case *ast.CallExpr:
		fn := typeutil.StaticCallee(info, n)

		return fn != nil && fn.FullName() == "(*"+pkg+".Registrar).ViewFuncs"
	}

	return false
}

// options reports whether o is the field ViewFuncs, which laravel.Options alone has.
func options(o types.Object) bool {
	v, ok := o.(*types.Var)

	return ok && v.IsField() && v.Name() == "ViewFuncs" && v.Pkg() != nil && v.Pkg().Path() == pkg
}

// reached reports whether every run of the literal at lit gets to the call at cur:
// nothing around it chooses whether it runs, and nothing before it returns, or
// recovers from its panic.
func reached(cur, lit inspector.Cursor) bool {
	for at := cur; at != lit; at = at.Parent() {
		switch n := at.Parent().Node().(type) {
		case *ast.ExprStmt, *ast.AssignStmt, *ast.DeclStmt, *ast.GenDecl, *ast.ValueSpec, *ast.ReturnStmt,
			*ast.CallExpr, *ast.CompositeLit, *ast.KeyValueExpr, *ast.SelectorExpr, *ast.ParenExpr,
			*ast.UnaryExpr, *ast.StarExpr, *ast.IndexExpr, *ast.BlockStmt, *ast.FuncLit:
		case *ast.BinaryExpr:
			if kind, _ := at.ParentEdge(); kind == edge.BinaryExpr_Y && (n.Op == token.LAND || n.Op == token.LOR) {
				return false
			}
		case *ast.IfStmt:
			if kind, _ := at.ParentEdge(); kind != edge.IfStmt_Init && kind != edge.IfStmt_Cond {
				return false
			}
		default:
			return false
		}
	}
	leaves := false
	ast.Inspect(lit.Node().(*ast.FuncLit).Body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.ReturnStmt:
			leaves = leaves || n.End() <= cur.Node().Pos()
		case *ast.DeferStmt, *ast.BranchStmt:
			leaves = leaves || n.Pos() < cur.Node().Pos()
		}

		return !leaves
	})

	return !leaves
}
