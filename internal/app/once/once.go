// Package once reports a laravel.Once or laravel.OnceFor whose function is called where it
// is made. Each call of Once makes a memo of its own (once.go:34-43, :53-58), so nothing
// finds the value again. Line numbers are those of go.laravel.com v0.5.0.
package once

import (
	"go/ast"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"
)

// makers are the functions that return a memoized function.
var makers = map[string]string{
	"go.laravel.com.Once":    "Once",
	"go.laravel.com.OnceFor": "OnceFor",
}

// Run reports each call of a function that Once or OnceFor has just returned. A test may
// call one so on purpose, so test files are left alone.
func Run(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		made, ok := ast.Unparen(n.(*ast.CallExpr).Fun).(*ast.CallExpr)
		if !ok || strings.HasSuffix(pass.Fset.Position(made.Pos()).Filename, "_test.go") {
			return
		}
		fn, _ := typeutil.Callee(pass.TypesInfo, made).(*types.Func)
		if fn == nil {
			return
		}
		if name := makers[fn.FullName()]; name != "" {
			pass.ReportRangef(made, "nothing shares this value, since each call of laravel.%s makes a memo of its own: keep what it returns in a package variable, and call that", name)
		}
	})
}
