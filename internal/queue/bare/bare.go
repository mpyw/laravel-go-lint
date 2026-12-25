// Package bare reports the operations of a run that a go statement, or a WaitGroup's Go,
// calls on a goroutine of its own. The run counts only the tasks of run.Go (workflow/run.go:547-555), and it
// suspends by ending the goroutine that reached the operation (:890-898): Handle goes on
// as if it had succeeded. Line numbers are those of go.laravel.com v0.5.0.
package bare

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"
)

const (
	workflow = "go.laravel.com/workflow"
	run      = "(*" + workflow + ".Run)."

	step = "start the step with run.Go"
	call = "call it outside the goroutine"
)

// suspending are the operations that may suspend the run, each with what to do instead.
var suspending = map[string]string{
	run + "Step":                        step,
	run + "Do":                          step,
	run + "Sleep":                       call,
	run + "SleepUntil":                  call,
	run + "WaitFor":                     call,
	run + "WaitWithin":                  call,
	"(*" + workflow + ".Inbox[T]).Next": call,
	"(*" + workflow + ".Inbox[T]).NextWithin": call,
	"(*" + workflow + ".Task[T]).Wait":        call,
}

// Run reports each such operation on a goroutine: the call that a go statement starts, or
// one in the function literal that a go statement or (*sync.WaitGroup).Go starts, but not
// in a literal inside that one, which may be the work of run.Go.
func Run(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.GoStmt)(nil), (*ast.CallExpr)(nil)}, func(n ast.Node) {
		var started ast.Expr
		switch n := n.(type) {
		case *ast.GoStmt:
			check(pass, n.Call)
			started = n.Call.Fun
		case *ast.CallExpr:
			fn, _ := typeutil.Callee(pass.TypesInfo, n).(*types.Func)
			if fn == nil || fn.FullName() != "(*sync.WaitGroup).Go" {
				return
			}
			started = n.Args[len(n.Args)-1]
		}
		lit, ok := ast.Unparen(started).(*ast.FuncLit)
		if !ok {
			return
		}
		ast.Inspect(lit.Body, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.FuncLit, *ast.GoStmt:
				return false
			case *ast.CallExpr:
				check(pass, n)
			}

			return true
		})
	})
}

func check(pass *analysis.Pass, c *ast.CallExpr) {
	fn, _ := typeutil.Callee(pass.TypesInfo, c).(*types.Func)
	if fn == nil {
		return
	}
	if instead := suspending[fn.Origin().FullName()]; instead != "" {
		pass.ReportRangef(c, "the run can't suspend at this %s, since it runs on a goroutine of its own: %s", fn.Name(), instead)
	}
}
