// Package iterated reports the loops over a query that drop its error, such as
//
//	for user := range model.Query[User]().LazyByID(ctx, 500) {
//		send(user)
//	}
//
// The iterators of go.laravel.com/db and go.laravel.com/model give a value and an
// error. A query that fails gives the error once, and ends the loop (db/read.go:1189),
// so the body runs once more, and the loop then ends as if it were done. The value is
// most often the zero value. It is a page of real models when the query for a
// relationship of With fails (model/query.go:787). Nothing fails. Line numbers are
// those of go.laravel.com v0.5.0.
package iterated

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/database/call"
	"github.com/mpyw/laravel-go-lint/internal/typename"
)

const report = "a query that fails runs this loop's body once more and then ends the loop as if it were done, since the loop drops the error that %s gives: " +
	"take the error as the second variable, and return it"

// Run reports each range over a query's iterator that has no variable for the error.
func Run(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.RangeStmt)(nil)}, func(n ast.Node) {
		loop := n.(*ast.RangeStmt)
		if blank, ok := loop.Value.(*ast.Ident); loop.Value != nil && (!ok || blank.Name != "_") {
			return
		}
		expr, ok := ast.Unparen(loop.X).(*ast.CallExpr)
		if !ok {
			return
		}
		if fn := iterator(pass.TypesInfo, expr); fn != nil {
			pass.ReportRangef(expr, report, fn.Name())
		}
	})
}

// iterator returns the function or method of db or model that expr calls, when it
// gives an iter.Seq2, or nil. Each of those gives values and errors.
func iterator(info *types.Info, expr *ast.CallExpr) *types.Func {
	fn := typeutil.StaticCallee(info, expr)
	if fn == nil || fn.Pkg() == nil || fn.Pkg().Path() != call.DB && fn.Pkg().Path() != call.Model {
		return nil
	}
	// A range over a call takes one result.
	if !typename.Is(fn.Signature().Results().At(0).Type(), "iter.Seq2") {
		return nil
	}

	return fn
}
