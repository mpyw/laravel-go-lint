// Package decimal reports the constant texts that go.laravel.com/numeric can't
// read as a decimal number, such as "1,000.00".
package decimal

import (
	"go/ast"
	"go/constant"
	"strings"

	"go.laravel.com/numeric"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"
)

// Run reports each constant that numeric.MustParse panics on, and that
// numeric.Parse returns the same error for. It asks the framework's own Parse,
// which reads nothing but the text. The report leaves out the prefix "numeric: ".
func Run(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		call := n.(*ast.CallExpr)
		fn := typeutil.StaticCallee(pass.TypesInfo, call)
		if fn == nil {
			return
		}
		if name := fn.FullName(); name != "go.laravel.com/numeric.MustParse" && name != "go.laravel.com/numeric.Parse" {
			return
		}
		value := pass.TypesInfo.Types[call.Args[0]].Value
		if value == nil {
			return
		}
		if _, err := numeric.Parse(constant.StringVal(value)); err != nil {
			pass.ReportRangef(call.Args[0], "%s", strings.TrimPrefix(err.Error(), "numeric: "))
		}
	})
}
