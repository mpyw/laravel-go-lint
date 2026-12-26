// Package title reports a title template of go.laravel.com/head that fails the page that
// a handler merges it into right before it renders, such as "My App", which has no %s for
// the page's title. It gives each head that is merged there to package jsonld too.
package title

import (
	"go/ast"
	"go/constant"
	"go/types"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/typename"
	"github.com/mpyw/laravel-go-lint/internal/web/jsonld"
)

// format is the framework's words (head/render.go:109).
const format = "the title template %q must hold %%s once"

// Run reports each template that a handler merges right before it renders an
// Inertia page. A page's head has many layers, and the framework reads only the
// template of the highest one that has any. So a template in head.Config, in a
// route's WithHead, or in a middleware may never be read, and isn't reported.
// Nothing comes over the one that is merged last: next returns a response that
// has rendered (web.Next), so not even a middleware can. A view reads the head
// only when its template calls it, which the source of the handler doesn't show.
func Run(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.BlockStmt)(nil), (*ast.CaseClause)(nil), (*ast.CommClause)(nil)}, func(n ast.Node) {
		var list []ast.Stmt
		switch n := n.(type) {
		case *ast.BlockStmt:
			list = n.List
		case *ast.CaseClause:
			list = n.Body
		case *ast.CommClause:
			list = n.Body
		}
		for i, stmt := range list {
			if lit := literal(pass.TypesInfo, stmt); lit != nil && rendersNext(pass.TypesInfo, list[i+1:]) {
				jsonld.Check(pass, lit)
			}
			if template := merged(pass.TypesInfo, stmt); template != nil && rendersNext(pass.TypesInfo, list[i+1:]) {
				if text := constant.StringVal(pass.TypesInfo.Types[template].Value); text != "" && strings.Count(text, "%s") != 1 {
					pass.ReportRangef(template, format, text)
				}
			}
		}
	})
}

// merged returns the constant TitleTemplate of the literal that stmt gives
// head.Merge, or nil when it has none.
func merged(info *types.Info, stmt ast.Stmt) ast.Expr {
	lit := literal(info, stmt)
	if lit == nil {
		return nil
	}
	for _, field := range lit.Elts {
		if field, ok := field.(*ast.KeyValueExpr); ok && field.Key.(*ast.Ident).Name == "TitleTemplate" && info.Types[field.Value].Value != nil {
			return field.Value
		}
	}

	return nil
}

// literal returns the head literal that stmt gives head.Merge, or nil.
func literal(info *types.Info, stmt ast.Stmt) *ast.CompositeLit {
	expr, ok := stmt.(*ast.ExprStmt)
	if !ok {
		return nil
	}
	call, ok := ast.Unparen(expr.X).(*ast.CallExpr)
	if !ok || !calls(info, call, "go.laravel.com/head.Merge") || len(call.Args) != 2 {
		return nil
	}
	lit, _ := ast.Unparen(call.Args[1]).(*ast.CompositeLit)

	return lit
}

// rendersNext reports whether the statements after a merge return an Inertia
// page before any other call can merge a head. Any call that is given the request,
// or a context, may, and so may one of a function that may have captured it.
func rendersNext(info *types.Info, stmts []ast.Stmt) bool {
	for _, stmt := range stmts {
		if mayMerge(info, stmt) {
			return false
		}
		if result, ok := stmt.(*ast.ReturnStmt); ok {
			if len(result.Results) != 1 {
				return false
			}
			call, ok := ast.Unparen(result.Results[0]).(*ast.CallExpr)

			return ok && calls(info, call, "go.laravel.com/inertia.Render", "go.laravel.com/inertia.RenderPage")
		}
	}

	return false
}

// mayMerge reports whether n has a call that is given the request or a context, or
// one of a function in a variable or a literal. It doesn't look inside a literal
// that isn't called there, such as a prop: a prop function whose name sorts before
// head runs before the head is read, but it has no reason to merge one.
func mayMerge(info *types.Info, n ast.Node) bool {
	found := false
	ast.Inspect(n, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.CallExpr:
			_, variable := typeutil.Callee(info, n).(*types.Var)
			_, literal := ast.Unparen(n.Fun).(*ast.FuncLit)
			found = found || variable || literal || slices.ContainsFunc(n.Args, func(e ast.Expr) bool {
				t := info.TypeOf(e)

				return typename.Is(t, "*go.laravel.com/web.Request") || typename.Is(t, "context.Context")
			})
		}

		return !found
	})

	return found
}

// calls reports whether call calls one of the functions called names.
func calls(info *types.Info, call *ast.CallExpr, names ...string) bool {
	fn := typeutil.StaticCallee(info, call)

	return fn != nil && slices.Contains(names, fn.FullName())
}
