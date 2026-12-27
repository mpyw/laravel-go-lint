package enforce

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"

	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/typename"
)

// attempted reports whether call confirms the password that auth.Attempt has just checked
// for the same request, so that it can't be wrong. The code before the last node of stack must
// leave when the error of that isn't nil:
//
//	if err := auth.Attempt(r, email, password, false); err != nil {
//		return web.Fail(err)
//	}
//	_ = auth.ConfirmPassword(r, password)
func attempted(info *types.Info, stack []ast.Node, call *ast.CallExpr) bool {
	block, ok := stack[len(stack)-2].(*ast.BlockStmt)
	if !ok || len(call.Args) != 2 || !calls(info, call, "ConfirmPassword") {
		return false
	}
	before := block.List[:slices.Index(block.List, stack[len(stack)-1].(ast.Stmt))]
	if len(before) == 0 {
		return false
	}
	guard, ok := before[len(before)-1].(*ast.IfStmt)
	if !ok || !leaves(guard) {
		return false
	}
	from := guard.Init
	if from == nil && len(before) > 1 {
		from = before[len(before)-2]
	}
	set, ok := from.(*ast.AssignStmt)
	if !ok || len(set.Rhs) != 1 || !isNotNil(info, guard.Cond, set.Lhs[0]) {
		return false
	}
	attempt, ok := ast.Unparen(set.Rhs[0]).(*ast.CallExpr)

	return ok && len(attempt.Args) >= 4 && calls(info, attempt, "Attempt", "AttemptThrottled") &&
		types.ExprString(attempt.Args[0]) == types.ExprString(call.Args[0]) && types.ExprString(attempt.Args[2]) == types.ExprString(call.Args[1])
}

// calls reports whether call calls one of the functions of auth called names.
func calls(info *types.Info, call *ast.CallExpr, names ...string) bool {
	fn := typeutil.StaticCallee(info, call)

	return fn != nil && slices.ContainsFunc(names, func(name string) bool { return typename.Function(fn) == "go.laravel.com/auth."+name })
}

// leaves reports whether the function ends where the condition of guard holds.
func leaves(guard *ast.IfStmt) bool {
	if guard.Else != nil || len(guard.Body.List) == 0 {
		return false
	}
	_, ok := guard.Body.List[len(guard.Body.List)-1].(*ast.ReturnStmt)

	return ok
}

// isNotNil reports whether cond compares the variable that name names with nil, as in
// err != nil.
func isNotNil(info *types.Info, cond, name ast.Expr) bool {
	compare, ok := ast.Unparen(cond).(*ast.BinaryExpr)
	if !ok || compare.Op != token.NEQ || !info.Types[compare.Y].IsNil() {
		return false
	}
	read, ok := ast.Unparen(compare.X).(*ast.Ident)
	written, also := name.(*ast.Ident)

	return ok && also && info.ObjectOf(read) == info.ObjectOf(written)
}
