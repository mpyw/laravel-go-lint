// Package task reports the calls of go.laravel.com/task that panic for
// their arguments: Map and Each given a constant limit below 1, and First
// given no functions. Each function checks its arguments before it does
// anything else, so a report needs nothing but the call.
package task

import (
	"go/ast"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/schedule/boot"
)

const pkgPath = "go.laravel.com/task"

// The framework's words (task/task.go:184, :221, :242), which
// TestMessagesAreTheFrameworks reads from its source. limitFormat takes
// the function's name first.
const (
	limitFormat = "task.%s: the limit is %d, but it must be at least 1, such as 5"
	noFunctions = "task.First: pass at least one function"
)

// limitArg is the place of the limit in Map's and Each's arguments.
const limitArg = 2

// Run reports each call that names Map, Each, or First, and panics
// whatever its other arguments are.
func Run(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		call := n.(*ast.CallExpr)
		fn := typeutil.StaticCallee(pass.TypesInfo, call)
		if fn == nil || boot.Spread(pass.TypesInfo, call) {
			return
		}
		switch fn.FullName() {
		case pkgPath + ".Map", pkgPath + ".Each":
			if limit, ok := boot.Int(pass.TypesInfo, call.Args[limitArg]); ok && limit < 1 {
				pass.ReportRangef(call.Args[limitArg], limitFormat, fn.Name(), limit)
			}
		case pkgPath + ".First":
			if len(call.Args) == 1 {
				pass.ReportRangef(call, noFunctions)
			}
		}
	})
}
