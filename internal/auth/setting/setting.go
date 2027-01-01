// Package setting reports the constant settings of go.laravel.com/hash and
// go.laravel.com/crypt that the framework refuses each time. Line numbers are those of
// go.laravel.com 37b0a07c. It reads no test, since a test may give one to see it refused.
//
//declscope:core

package setting

import (
	"go/ast"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

// Run reports each setting of the package that the framework refuses.
func Run(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	for c := range in.Root().Preorder((*ast.CallExpr)(nil)) {
		call := c.Node().(*ast.CallExpr)
		if strings.HasSuffix(pass.Fset.Position(call.Pos()).Filename, "_test.go") {
			continue
		}
		roundsCheck(pass, c, call)
		keyCheck(pass, call)
	}
}
