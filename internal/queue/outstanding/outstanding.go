// Package outstanding reports the operations of a workflow that fail the run while a task
// of run.Go is outstanding, since no Wait has collected it: a sleep without a name, and a
// token that the run generates. Line numbers are those of go.laravel.com v0.5.0.
package outstanding

import (
	"go/ast"
	"go/constant"
	"go/types"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/queue/jobtype"
	"github.com/mpyw/laravel-go-lint/internal/queue/optional"
)

const (
	workflow = "go.laravel.com/workflow"
	run      = "(*" + workflow + ".Run)."
	start    = run + "Go"

	unnamed = "sleeps without a name while a task is outstanding: name the sleep, as in run.Sleep(d, workflow.Named(\"..\")), or wait for the task first"
)

// ordered are the operations that a run numbers in the order in which it reaches them,
// with the error for one that it reaches while a task is outstanding
// (workflow/run.go:613, :690). A sleep with an option may have a name, and then has no number.
var ordered = map[string]string{
	run + "Sleep":      unnamed,
	run + "SleepUntil": unnamed,
	run + "NewToken":   "generates a token while a task is outstanding: wait for the task first",
}

// Run reports each of the operations that the Handle method of a workflow reaches after
// it started a task, before anything that may wait for the task. The words are the
// framework's, which begin with the name of the workflow.
func Run(pass *analysis.Pass) {
	if !slices.ContainsFunc(pass.Pkg.Imports(), func(pkg *types.Package) bool { return pkg.Path() == workflow }) {
		return
	}
	for _, file := range pass.Files {
		for _, decl := range file.Decls {
			fd, ok := decl.(*ast.FuncDecl)
			if !ok || fd.Recv == nil || fd.Name.Name != jobtype.Handle || fd.Body == nil {
				continue
			}
			if name := nameOf(pass, pass.TypesInfo.Defs[fd.Name].(*types.Func)); name != "" {
				r := reader{pass, name, map[*ast.CallExpr]bool{}}
				ast.Inspect(fd.Body, r.block)
			}
		}
	}
}

// nameOf is the name that the application stores the workflow of handle under
// (define, workflow/workflow.go:223), or "" when handle isn't a workflow's, or when the
// name isn't known: when WorkflowName isn't a constant, or only a pointer has it, or when
// a type of the package embeds that of handle, and may be the workflow.
func nameOf(pass *analysis.Pass, handle *types.Func) string {
	t := handle.Signature().Recv().Type()
	if !jobtype.IsWorkflow(t) || embedded(pass, jobtype.Declarer(handle)) {
		return ""
	}
	const method = "WorkflowName"
	own := jobtype.Method(jobtype.Addressed(t), method)
	if own == nil {
		name := strings.TrimPrefix(jobtype.Name(t), "*")
		if pass.Pkg.Name() == "main" {
			// Reflect has no other path for a command.
			name = strings.Replace(name, pass.Pkg.Path(), "main", 1)
		}

		return name
	}
	fd := optional.Declared(pass, own.Origin())
	if fd == nil || jobtype.Signature(t, method) != "() string" {
		return ""
	}
	result, ok := fd.Body.List[0].(*ast.ReturnStmt)
	if !ok || len(result.Results) == 0 {
		return ""
	}
	if value := pass.TypesInfo.Types[result.Results[0]].Value; value != nil {
		return constant.StringVal(value)
	}

	return ""
}

// embedded reports whether the package has a field that embeds t, or a pointer to it.
func embedded(pass *analysis.Pass, t types.Type) bool {
	for _, obj := range pass.TypesInfo.Defs {
		if v, ok := obj.(*types.Var); ok && v.Embedded() && types.Identical(jobtype.Addressed(v.Type()), types.NewPointer(t)) {
			return true
		}
	}

	return false
}

type reader struct {
	pass *analysis.Pass
	// name is that of the workflow.
	name string
	// reported are the operations that have a report. Several tasks may be outstanding.
	reported map[*ast.CallExpr]bool
}

// block reads the statements of n after each that starts a task.
func (r reader) block(n ast.Node) bool {
	var statements []ast.Stmt
	switch n := n.(type) {
	case *ast.BlockStmt:
		statements = n.List
	case *ast.CaseClause:
		statements = n.Body
	case *ast.CommClause:
		statements = n.Body
	}
	for i, statement := range statements {
		if t, ok := r.started(statement); ok {
			r.after(t, statements[i+1:])
		}
	}

	return true
}

// A task is one that a statement starts.
type task struct {
	run *types.Var
	// v is the variable that holds it, or nil when the statement drops it, so that
	// nothing can wait for it.
	v types.Object
}

// started gives the task that statement starts: run.Go(...) alone, or as the value of
// a new variable, which nothing before it can wait for, or of _.
func (r reader) started(statement ast.Stmt) (task, bool) {
	var value ast.Expr
	var v types.Object
	switch statement := statement.(type) {
	case *ast.ExprStmt:
		value = statement.X
	case *ast.AssignStmt:
		id, ok := statement.Lhs[0].(*ast.Ident)
		if !ok || len(statement.Lhs) != 1 {
			return task{}, false
		}
		value, v = statement.Rhs[0], r.pass.TypesInfo.Defs[id]
		if v == nil && id.Name != "_" {
			return task{}, false
		}
	default:
		return task{}, false
	}
	call, ok := ast.Unparen(value).(*ast.CallExpr)
	if !ok {
		return task{}, false
	}
	on, name := r.called(call)

	return task{on, v}, name == start
}

// after reports the operations of t's run in statements, in the order of the source, up
// to the first place that may wait for t, or that code may get to without t. A loop comes
// back to what stands before, and a label is a place that a goto gets to.
func (r reader) after(t task, statements []ast.Stmt) {
	over := false
	for _, statement := range statements {
		ast.Inspect(statement, func(n ast.Node) bool {
			if over {
				return false
			}
			switch n := n.(type) {
			case *ast.LabeledStmt:
				over = true
			case *ast.FuncLit, *ast.GoStmt, *ast.DeferStmt:
				// It runs at another time.
				over = r.mentions(n, t)

				return false
			case *ast.ForStmt, *ast.RangeStmt:
				over = r.mentions(n, t)
			case *ast.Ident:
				over = r.mentions(n, t)
			case *ast.CallExpr:
				on, name := r.called(n)
				words := ordered[name]
				if words == "" || on != t.run {
					break
				}
				over = r.mentions(n, t)
				if !over && !r.reported[n] && !r.optioned(n) {
					r.reported[n] = true
					r.pass.ReportRangef(n, "the workflow %s %s", r.name, words)
				}
			}

			return !over
		})
	}
}

// mentions reports whether n names the variable of t.
func (r reader) mentions(n ast.Node, t task) bool {
	found := false
	ast.Inspect(n, func(n ast.Node) bool {
		id, ok := n.(*ast.Ident)
		found = found || ok && t.v != nil && r.pass.TypesInfo.Uses[id] == t.v

		return !found
	})

	return found
}

// optioned reports whether call has an option, or may get one from the only call that
// gives its arguments, as in run.Sleep(pause()).
func (r reader) optioned(call *ast.CallExpr) bool {
	if len(call.Args) != 1 {
		return len(call.Args) > 1
	}
	_, several := r.pass.TypesInfo.TypeOf(call.Args[0]).(*types.Tuple)

	return several
}

// called gives the variable that call calls a method on, and the method's full name. The
// variable is nil when the method is called on anything else.
func (r reader) called(call *ast.CallExpr) (*types.Var, string) {
	fn := typeutil.StaticCallee(r.pass.TypesInfo, call)
	if fn == nil {
		return nil, ""
	}
	fun := ast.Unparen(call.Fun)
	if instance, ok := fun.(*ast.IndexExpr); ok {
		fun = ast.Unparen(instance.X)
	}
	selector, ok := fun.(*ast.SelectorExpr)
	if !ok {
		return nil, ""
	}
	id, ok := ast.Unparen(selector.X).(*ast.Ident)
	if !ok {
		return nil, ""
	}
	on, _ := r.pass.TypesInfo.Uses[id].(*types.Var)

	return on, fn.Origin().FullName()
}
