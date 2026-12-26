// Package run reports the values that go.laravel.com/workflow stores as JSON, and that
// can't be stored or read back: a workflow that is started, the result of a step, the
// output of a run, and the value that a run is resumed with. The framework encodes
// each as it is, also a workflow with a field tagged queue:"model". Line numbers are
// those of go.laravel.com v0.6.0.
package run

import (
	"go/ast"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/json/stored"
	"github.com/mpyw/laravel-go-lint/internal/queue/dispatch"
	"github.com/mpyw/laravel-go-lint/internal/queue/jobtype"
	"github.com/mpyw/laravel-go-lint/internal/validation/entry"
)

const path = "go.laravel.com/workflow"

// Run reports each value of a workflow that JSON can't hold.
func Run(pass *analysis.Pass) {
	if !slices.ContainsFunc(pass.Pkg.Imports(), func(pkg *types.Package) bool { return pkg.Path() == path }) {
		return
	}
	for _, flow := range dispatch.Workflows(pass) {
		// Package workflow reports one that can't run.
		if flow.How == dispatch.Listed || !runs(flow.Type) {
			continue
		}
		e := flow.At.(ast.Expr)
		stored.Report(pass, stored.Value{
			At: flow.At, Type: flow.Type, As: stored.Pointed(flow.Type, e), Expr: e,
			Act: "start of %s", Back: "a run can't read %s back", In: "Handle",
		})
	}
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.CallExpr)(nil), (*ast.FuncDecl)(nil)}, func(n ast.Node) {
		switch n := n.(type) {
		case *ast.CallExpr:
			call(pass, n)
		case *ast.FuncDecl:
			output(pass, n)
		}
	})
}

// call reports the result of a step, which is encoded once the step's work is done
// (attempt, workflow/run.go:396) and decoded each time that the run comes to the step,
// the first time too (runStep, :240), and the value of a resume (workflow/start.go:332,
// workflow/url.go:72), which the run decodes as it waits for it (receive,
// workflow/run.go:744).
func call(pass *analysis.Pass, call *ast.CallExpr) {
	fn := typeutil.StaticCallee(pass.TypesInfo, call)
	if fn == nil {
		return
	}
	switch fn.Origin().FullName() {
	case "(*" + path + ".Run).Step", "(*" + path + ".Run).Go":
		// The work comes before the options.
		params := pass.TypesInfo.TypeOf(call.Fun).(*types.Signature).Params()
		result := params.At(params.Len() - 2).Type().(*types.Signature).Results().At(0).Type()
		stored.Report(pass, stored.Value{
			At: call, Type: result, As: result,
			Act: "step that returns %s", Back: "a run can't read the %s of a step back",
		})
	case path + ".Resume", path + ".ResumeURL":
		args := entry.Args(pass.TypesInfo, call)
		// One call may give all the arguments.
		if len(args) < 3 {
			return
		}
		value := pass.TypesInfo.TypeOf(call.Fun).(*types.Signature).Params().At(2).Type()
		stored.Report(pass, stored.Value{
			At: args[2], Type: value, As: stored.Pointed(value, args[2]), Expr: args[2],
			Act: "resume with %s", Back: "a run can't read the %s of a resume back", In: "the workflow",
		})
	}
}

// output reports the type that a workflow's Handle returns beside its error, which is
// encoded as the run ends (drive, workflow/advance.go:194). The run fails after its
// last step. The framework never decodes it. An error alone is an interface, which has
// no report.
func output(pass *analysis.Pass, decl *ast.FuncDecl) {
	if decl.Recv == nil || decl.Name.Name != jobtype.Handle {
		return
	}
	sig := pass.TypesInfo.Defs[decl.Name].Type().(*types.Signature)
	if !runs(sig.Recv().Type()) {
		return
	}
	result := sig.Results().At(0).Type()
	stored.Report(pass, stored.Value{At: decl.Type.Results.List[0].Type, Type: result, As: result, Act: "run that returns %s"})
}

// runs reports whether the framework can run a workflow of type t, but for its name and
// its options, which package workflow reports.
func runs(t types.Type) bool {
	failed := jobtype.Signature(t, jobtype.Failed)

	return jobtype.IsWorkflow(t) && (failed == "" || failed == jobtype.FailedSignature)
}
