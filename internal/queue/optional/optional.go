// Package optional reports the jobs and the workflows that a program dispatches or starts
// and that fail each time for an optional method, such as JobOptions: only a pointer has it
// and the job or the workflow is a value, or it has another signature than the framework's.
// Line numbers are those of go.laravel.com v0.7.0.
package optional

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/model/schema"
	"github.com/mpyw/laravel-go-lint/internal/queue/dispatch"
	"github.com/mpyw/laravel-go-lint/internal/queue/jobtype"
)

// A method is an optional method of a job or a workflow.
type method struct {
	name string
	// signature is the one that the framework takes, as jobtype.Signature writes
	// it.
	signature string
}

// methods are the optional methods of a job, in the order of the framework's
// jobMethodNames (queue/job.go:262), and workflowMethods those of a workflow
// (workflowMethodNames, workflow/workflow.go:218).
var (
	methods = []method{
		{jobtype.Failed, jobtype.FailedSignature},
		{"Middleware", "() []go.laravel.com/queue.Middleware"},
		{"UniqueID", "() string"},
		{"DebounceID", "() string"},
		{"JobName", "() string"},
		{"JobOptions", "() go.laravel.com/queue.Options"},
	}
	workflowMethods = []method{
		{jobtype.Failed, jobtype.FailedSignature},
		{"WorkflowName", "() string"},
		{"WorkflowOptions", "() go.laravel.com/workflow.Options"},
	}
)

// Jobs reports each method for which every dispatch of one of jobs fails. A value that
// isn't a job itself is package handle's to report.
func Jobs(pass *analysis.Pass, jobs []dispatch.Value) {
	report(pass, jobs, jobtype.IsJob, methods, "job", "dispatch")
}

// Workflows does the same for a start of one of workflows. A value that isn't a workflow
// itself is package workflow's to report.
func Workflows(pass *analysis.Pass, workflows []dispatch.Value) {
	report(pass, workflows, jobtype.IsWorkflow, workflowMethods, "workflow", "start")
}

// report reports the mistakes in methods once for each type of values, but for one that
// needs a pointer: at the first one that is given to be run, and that runs says can run. The error depends on
// laravel.Options: a type that isn't there is unknown to each dispatch, and one that is
// there stops the boot. So the report says in our words what is true of both. When the
// package lists the type itself, package boot has the framework's words. The what says
// what the values are, and use what the program does with them.
func report(pass *analysis.Pass, values []dispatch.Value, runs func(types.Type) bool, methods []method, what, use string) {
	var seen typeutil.Map
	for _, value := range values {
		if value.InList() {
			seen.Set(value.Type, true)
		}
	}
	for _, value := range values {
		if value.How == dispatch.Listed || !runs(value.Type) {
			continue
		}
		again := seen.Set(value.Type, true) != nil
		for _, m := range methods {
			// A pointer is the fix at each dispatch, and for all such methods at once.
			pointer := value.OnlyPointer && jobtype.PointerSignature(value.Type, m.name) == m.signature
			if again && !pointer {
				continue
			}
			cause, fix := m.mistake(pass, value, what, use)
			if cause == "" {
				continue
			}
			if words := schema.TypeWords("every "+use+" of %s fails, since "+cause, value.Type); words != "" {
				pass.ReportRangef(value.At, "%s", jobtype.Because(words, fix))
			}
			if pointer {
				break
			}
		}
	}
}

// Options says why the framework doesn't take the JobOptions of t for its own, with the fix, or
// returns "" when it does, or when t has none. The what says what a value of t is. It is for
// what a dispatch or a list of jobs doesn't hold, such as a Slack action.
func Options(pass *analysis.Pass, t types.Type, what string) (cause, fix string) {
	m := methods[len(methods)-1]

	return m.mistake(pass, dispatch.Value{Type: t, How: dispatch.Heard}, what, "")
}

// mistake says why the framework refuses m of value, with the fix, or returns "" when
// it doesn't.
func (m method) mistake(pass *analysis.Pass, value dispatch.Value, what, use string) (cause, fix string) {
	t, source := value.Type, jobtype.Source(m.name, m.signature)
	switch jobtype.Signature(t, m.name) {
	case "":
	case m.signature:
		return "", ""
	default:
		return jobtype.WrongSignature(m.name), jobtype.Redeclare(pass, t, m.name, m.signature)
	}
	switch jobtype.PointerSignature(t, m.name) {
	case "":
		return "", ""
	case m.signature:
		return jobtype.PointerReceiver(m.name, what), value.Fix(pass, m.name, source, use)
	}

	// A value receiver alone would leave the signature.
	return jobtype.PointerReceiver(m.name, what), jobtype.Fix(pass, t, m.name, source, "it", "declare %s as "+source+", with a value receiver")
}

// Returned gives the literal that method returns, or nil when it does anything
// else, or when another package declares it. A return without a value gives the
// zero value, as an empty literal does. The method has a result, so its body isn't empty.
func Returned(pass *analysis.Pass, method *types.Func) *ast.CompositeLit {
	fd := Declared(pass, method)
	if fd == nil {
		return nil
	}
	result, ok := fd.Body.List[0].(*ast.ReturnStmt)
	if !ok {
		return nil
	}
	if len(result.Results) == 0 {
		return &ast.CompositeLit{}
	}
	literal, _ := ast.Unparen(result.Results[0]).(*ast.CompositeLit)

	return literal
}

// Declared gives the declaration of function, or nil when another package has it, or
// when it has no body.
func Declared(pass *analysis.Pass, function *types.Func) *ast.FuncDecl {
	for _, file := range pass.Files {
		for _, decl := range file.Decls {
			if fd, ok := decl.(*ast.FuncDecl); ok && pass.TypesInfo.Defs[fd.Name] == function && fd.Body != nil {
				return fd
			}
		}
	}

	return nil
}
