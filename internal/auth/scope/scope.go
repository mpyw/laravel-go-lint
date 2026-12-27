// Package scope reads the middleware of go.laravel.com/auth that checks the scopes of a
// token, and reports one without a scope, which refuses no token or everyone.
// Line numbers are those of go.laravel.com v0.7.0.
package scope

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/testfile"
	"github.com/mpyw/laravel-go-lint/internal/typename"
)

// checks are the functions that make such a middleware, and what one without a scope does
// (auth/scopes.go:79-89, :122-133). Another one of the route may still refuse a token, so the
// words are of this one alone.
var checks = map[string]string{
	"go.laravel.com/auth.RequireScopes":   "auth.RequireScopes() refuses no token, since it names no scope: name the scopes that a token needs",
	"go.laravel.com/auth.RequireAnyScope": "auth.RequireAnyScope() refuses everyone, since it names no scope: name the scopes, any of which is enough",
}

// adders are the methods that add middleware. One without a scope that is given to another,
// such as Without, may stand for its type.
var adders = map[string]bool{
	"(*go.laravel.com/routing.Router).Middleware": true,
	"(*go.laravel.com/routing.Route).Middleware":  true,
	"(*go.laravel.com/web.Stack).Append":          true,
	"(*go.laravel.com/web.Stack).Prepend":         true,
}

// Check is the full name of the function that e calls to make a check of scopes, and the
// call, or "" for any other expression.
func Check(info *types.Info, e ast.Expr) (name string, call *ast.CallExpr) {
	call, ok := ast.Unparen(e).(*ast.CallExpr)
	if !ok {
		return "", nil
	}
	fn := typeutil.StaticCallee(info, call)
	if fn == nil || checks[typename.Function(fn)] == "" {
		return "", nil
	}

	return typename.Function(fn), call
}

// Run reports each check without a scope that a route or a stack gets. A test may show what
// one does.
func Run(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	tests := testfile.Of(pass)
	for n := range in.PreorderSeq((*ast.CallExpr)(nil)) {
		add := n.(*ast.CallExpr)
		fn := typeutil.StaticCallee(pass.TypesInfo, add)
		if fn == nil || !adders[typename.Function(fn)] || tests.Has(add.Pos()) {
			continue
		}
		for _, arg := range add.Args {
			if name, check := Check(pass.TypesInfo, arg); name != "" && len(check.Args) == 0 {
				pass.ReportRangef(check, "%s", checks[name])
			}
		}
	}
}
