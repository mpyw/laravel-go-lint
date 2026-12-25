// Package bare reports the operations of a run that a go statement calls on a goroutine of
// its own. The run counts only the tasks of run.Go (workflow/run.go:547-555), and it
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
	call = "call it without go"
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

// Run reports each such operation of a go statement: the call that it starts, or one in
// the function literal that it starts, but not in a literal inside that one, which may
// be the work of run.Go.
func Run(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.GoStmt)(nil)}, func(n ast.Node) {
		started := n.(*ast.GoStmt).Call
		lit, ok := ast.Unparen(started.Fun).(*ast.FuncLit)
		if !ok {
			check(pass, started)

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
