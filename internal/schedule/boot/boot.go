// Package boot reads what the schedule analyzer's checks share: the calls
// that the functions laravel.New calls make on what it gives them, constants,
// and calls whose arguments are one call.
package boot

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"slices"
	"unicode/utf8"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

// Calls visits each call that is a statement, or is deferred, of each
// function that param finds a parameter of, with that parameter. param
// takes a function's shape as the sign that laravel.New calls it: whether
// the function is registered can't be seen from its package.
//
// laravel.New calls such a function once, then checks what it registered.
// So the check sees what the function adds before it returns: its own
// statements, and the calls it defers, which run as it returns. A closure
// in it, such as a task's run function, a hook, or a goroutine, may run
// after the check, which then never sees what it adds, so Calls visits no
// statement inside one. A parameter the function assigns, or takes the
// address of, may be another value by the time a call uses it, so Calls
// leaves the function out.
func Calls(pass *analysis.Pass, param func(*types.Signature) *types.Var, visit func(*types.Var, *ast.CallExpr)) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.FuncDecl)(nil), (*ast.FuncLit)(nil)}, func(n ast.Node) {
		var typ types.Type
		var body *ast.BlockStmt
		switch f := n.(type) {
		case *ast.FuncDecl:
			typ, body = pass.TypesInfo.Defs[f.Name].Type(), f.Body
		case *ast.FuncLit:
			typ, body = pass.TypesInfo.TypeOf(f), f.Body
		}
		v := param(typ.(*types.Signature))
		if v == nil || body == nil || changes(pass.TypesInfo, body, v) {
			return
		}
		ast.Inspect(body, func(n ast.Node) bool {
			var call *ast.CallExpr
			switch n := n.(type) {
			case *ast.FuncLit:
				return false
			case *ast.ExprStmt:
				call, _ = ast.Unparen(n.X).(*ast.CallExpr)
			case *ast.DeferStmt:
				call = n.Call
			}
			if call != nil {
				visit(v, call)
			}

			return true
		})
	})
}

// IsNamed reports whether t is the type path.name.
func IsNamed(t types.Type, path, name string) bool {
	named, ok := types.Unalias(t).(*types.Named)

	return ok && named.Obj().Pkg() != nil && named.Obj().Pkg().Path() == path && named.Obj().Name() == name
}

// IsPointerTo reports whether t is a pointer to the type path.name.
func IsPointerTo(t types.Type, path, name string) bool {
	ptr, ok := types.Unalias(t).(*types.Pointer)

	return ok && IsNamed(ptr.Elem(), path, name)
}

// String is the string constant e, when it is valid UTF-8, which every
// string of the Lean models is.
func String(info *types.Info, e ast.Expr) (string, bool) {
	tv := info.Types[e]
	if tv.Value == nil || tv.Value.Kind() != constant.String {
		return "", false
	}
	s := constant.StringVal(tv.Value)

	return s, utf8.ValidString(s)
}

// Int is the constant e of an integer type, such as an int or a
// time.Duration. A constant that compiles is then a whole number that fits
// in an int64.
func Int(info *types.Info, e ast.Expr) (int64, bool) {
	tv := info.Types[e]
	if tv.Value == nil {
		return 0, false
	}
	n, _ := constant.Int64Val(constant.ToInt(tv.Value))

	return n, true
}

// Spread reports whether call's arguments are one call of several
// results, as in Between(two()). Then call.Args doesn't hold one
// expression per parameter.
func Spread(info *types.Info, call *ast.CallExpr) bool {
	if len(call.Args) != 1 {
		return false
	}
	_, ok := info.TypeOf(call.Args[0]).(*types.Tuple)

	return ok
}

// changes reports whether body assigns v, assigns the value it points to
// (*v = ...), which drops what was added before, or takes v's address,
// which lets other code assign it.
func changes(info *types.Info, body *ast.BlockStmt, v *types.Var) bool {
	is := func(e ast.Expr) bool {
		id, ok := ast.Unparen(e).(*ast.Ident)

		return ok && info.Uses[id] == v
	}
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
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
