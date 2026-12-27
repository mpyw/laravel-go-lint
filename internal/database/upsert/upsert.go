// Package upsert reports the upserts of go.laravel.com/db that name no unique column,
// such as db.Table("users").Upsert(ctx, rows, nil, []string{"name"}). The framework
// refuses one before it writes a row, on every database.
package upsert

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/mpyw/laravel-go-lint/internal/database/call"
)

// words are the framework's (db/write.go:138). TestCheckIsTheFrameworks reads them from
// its source.
const words = "an upsert needs at least one unique column"

// Run reports each upsert whose unique columns are written as nil or as an empty list.
// One of no rows returns before the check (db/write.go:134).
func Run(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		c := call.Of(pass.TypesInfo, n.(*ast.CallExpr))
		if c.Owner != call.Query || c.Name != "Upsert" && c.Name != "UpsertSet" {
			return
		}
		// The arguments are the context, the rows, the unique columns, and what to
		// update. They may be one call of several results.
		if len(c.Args) != 4 || !empty(pass.TypesInfo, c.Args[2]) || empty(pass.TypesInfo, c.Args[1]) {
			return
		}
		pass.ReportRangef(c.Args[2], words)
	})
}

// empty reports whether e is written as a slice without elements: nil, a literal, or a
// conversion of one.
func empty(info *types.Info, e ast.Expr) bool {
	e = ast.Unparen(e)
	switch e := e.(type) {
	case *ast.CompositeLit:
		return len(e.Elts) == 0
	case *ast.CallExpr:
		return info.Types[e.Fun].IsType() && empty(info, e.Args[0])
	}

	return info.Types[e].IsNil()
}
