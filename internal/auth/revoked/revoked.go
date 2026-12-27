// Package revoked reports the Revoke of an auth.PersonalAccessToken that the code wrote
// itself. Only the framework sets the ID that Revoke reads, so it always fails
// (auth/tokens.go:46-60, of go.laravel.com v0.7.0).
package revoked

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/testfile"
	"github.com/mpyw/laravel-go-lint/internal/typename"
	"github.com/mpyw/laravel-go-lint/internal/variable"
)

const access = "go.laravel.com/auth.PersonalAccessToken"

// Run reports each such call. A test may show what one does.
func Run(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	tests := testfile.Of(pass)
	for c := range in.Root().Preorder((*ast.CallExpr)(nil)) {
		call := c.Node().(*ast.CallExpr)
		fn := typeutil.StaticCallee(pass.TypesInfo, call)
		if fn == nil || typename.Function(fn) != "("+access+").Revoke" || tests.Has(call.Pos()) {
			continue
		}
		if sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr); ok && written(pass.TypesInfo, c, sel.X) {
			pass.ReportRangef(call, "load the token with auth.FindToken before revoking it")
		}
	}
}

// written reports whether e is certain to be a token of the code's own: a literal, a new one,
// or a variable that starts as one and whose fields and methods alone are used. Code that gets
// its address may put another token there.
func written(info *types.Info, in inspector.Cursor, e ast.Expr) bool {
	id, ok := ast.Unparen(e).(*ast.Ident)
	if !ok {
		return made(info, e)
	}
	value, ok := variable.Start(info, in, id, func(*types.Selection) bool { return true })
	if ok && value == nil {
		// A nil pointer panics before Revoke runs.
		return typename.Is(info.TypeOf(id), access)
	}

	return ok && made(info, value)
}

// made reports whether e makes a token.
func made(info *types.Info, e ast.Expr) bool {
	switch e := ast.Unparen(e).(type) {
	case *ast.CompositeLit:
		return typename.Is(info.TypeOf(e), access)
	case *ast.UnaryExpr:
		return e.Op == token.AND && made(info, e.X)
	case *ast.CallExpr:
		id, ok := ast.Unparen(e.Fun).(*ast.Ident)
		if !ok || info.Uses[id] != types.Universe.Lookup("new") {
			return false
		}

		return made(info, e.Args[0]) || info.Types[e.Args[0]].IsType() && typename.Is(info.TypeOf(e.Args[0]), access)
	}

	return false
}
