// Package step reports the calls of workflow.CurrentStep that are given the run in place
// of the context of a step. They panic in the worker, each time that the run gets there.
// Line numbers are those of go.laravel.com v0.5.0.
package step

import (
	"go/ast"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/hint"
	"github.com/mpyw/laravel-go-lint/internal/queue/jobtype"
	"github.com/mpyw/laravel-go-lint/internal/validation/entry"
	"github.com/mpyw/laravel-go-lint/internal/variable"
)

const (
	workflow = "go.laravel.com/workflow"
	run      = "(*" + workflow + ".Run)."

	// words are those of the panic (workflow/run.go:435).
	words = "workflow.CurrentStep needs the ctx that a step's work receives, but ctx isn't one: call it inside the work of run.Step"
)

// Run reports each call of workflow.CurrentStep whose argument is a *workflow.Run. Only the
// context of a step holds what it reads (attempt, workflow/run.go:338), and the run is the
// one around it.
func Run(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.WithStack([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node, push bool, stack []ast.Node) bool {
		call := n.(*ast.CallExpr)
		fn := typeutil.StaticCallee(pass.TypesInfo, call)
		if !push || fn == nil || fn.FullName() != workflow+".CurrentStep" {
			return true
		}
		if ctx := call.Args[0]; jobtype.Spell(pass.TypesInfo.TypeOf(ctx)) == "*"+workflow+".Run" {
			pass.ReportRangef(ctx, "%s", hint.Add(words, instead(pass, call, stack)))
		}

		return true
	})
}

// instead names the context of the step that call is in, when the work of the step is the
// innermost function around it.
func instead(pass *analysis.Pass, call *ast.CallExpr, stack []ast.Node) string {
	for i := len(stack) - 1; i > 0; i-- {
		work, ok := stack[i].(*ast.FuncLit)
		if !ok {
			continue
		}
		step, ok := stack[i-1].(*ast.CallExpr)
		if !ok {
			return ""
		}
		fn := typeutil.StaticCallee(pass.TypesInfo, step)
		if fn == nil {
			return ""
		}
		switch fn.Origin().FullName() {
		case run + "Step", run + "Do", run + "Go":
			names := work.Type.Params.List[0].Names
			if args := entry.Args(pass.TypesInfo, step); len(names) == 1 && args[1] == work && variable.Names(pass, work.Body, names[0], call.Pos()) {
				return "give it " + names[0].Name + ", the context of the step, not the run"
			}
		}

		return ""
	}

	return ""
}
