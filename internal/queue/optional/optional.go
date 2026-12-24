// Package optional reports the optional methods of a job, such as JobOptions, and
// of a workflow, such as WorkflowOptions, that the framework never calls, since
// they have a pointer receiver and the job or the workflow is a value. The
// framework says nothing.
package optional

import (
	"go/ast"
	"go/types"
	"slices"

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
	// without is what the framework does without the method.
	without string
	// fields are those of queue.Options of which the job must set one for the
	// method to do anything, or none for a method that always counts.
	fields []string
}

const options = "JobOptions"

// methods are the optional methods of a job, which define looks up in the job's
// type, or in its value (queue/job.go:264), and encode in its value
// (queue/queue.go:601). The ID methods matter only to a job whose options make it
// unique or debounced.
var methods = []method{
	{options, "() go.laravel.com/queue.Options", "the job gets the default options, such as a single try", nil},
	{"Middleware", "() []go.laravel.com/queue.Middleware", "the job runs without its middleware", nil},
	{jobtype.Failed, jobtype.FailedSignature, "nothing runs when the job fails for good", nil},
	{"JobName", "() string", "the job is stored under the name of its type", nil},
	{"UniqueID", "() string", "a unique job has one lock for all its values", []string{"Unique", "UniqueFor"}},
	{"DebounceID", "() string", "a debounced job gives way to the next one with any values", []string{"DebounceFor"}},
}

// workflowMethods are those of a workflow, which define looks up in the workflow's
// type, or in its value (workflow/workflow.go:225).
var workflowMethods = []method{
	{"WorkflowName", "() string", "its runs are stored under the name of its type", nil},
	{"WorkflowOptions", "() go.laravel.com/workflow.Options", "the workflow gets the default options, without a queue of its own", nil},
	{jobtype.Failed, jobtype.FailedSignature, "nothing of its own runs when a run fails for good", nil},
}

// Jobs reports each method that the queue never calls on one of jobs. A value that
// isn't a job itself fails, and package handle reports it when it is dispatched.
func Jobs(pass *analysis.Pass, jobs []dispatch.Value) {
	report(pass, jobs, jobtype.IsJob, methods, "the queue never calls the %s method of %s, since it has a pointer receiver and the job is a value, so %s", "dispatch")
}

// Workflows reports each method that the framework never calls on one of
// workflows. A value that isn't a workflow itself is package workflow's to report.
func Workflows(pass *analysis.Pass, workflows []dispatch.Value) {
	report(pass, workflows, jobtype.IsWorkflow, workflowMethods, "the framework never calls the %s method of %s, since it has a pointer receiver and the workflow is a value, so %s", "start")
}

// report reports each of methods that the framework never calls on one of values,
// once: at the first of the values of that type that runs says can run. The format
// takes the method's name, the type, and what the framework does without the method. In
// the fix after it, use is what the program does with the value.
func report(pass *analysis.Pass, values []dispatch.Value, runs func(types.Type) bool, methods []method, format, use string) {
	var seen typeutil.Map
	for _, value := range values {
		if !runs(value.Type) || seen.Set(value.Type, true) != nil {
			continue
		}
		for _, m := range methods {
			if jobtype.PointerSignature(value.Type, m.name) != m.signature || m.fields != nil && lacks(pass, value.Type, m.fields) {
				continue
			}
			words := schema.TypeWords(format, m.name, value.Type, m.without)
			if words != "" {
				pass.ReportRangef(value.At, "%s", jobtype.Because(words, value.Fix(pass, m.name, jobtype.Source(m.name, m.signature), "list and "+use+" a pointer")))
			}
		}
	}
}

// lacks reports whether the options of a job of type t are known to set none of
// fields: it has no JobOptions method that the framework calls, or one of this
// package that does nothing but return a literal without them.
func lacks(pass *analysis.Pass, t types.Type, fields []string) bool {
	method := jobtype.Method(t, options)
	if method == nil {
		return true
	}
	literal := Returned(pass, method.Origin())
	// The framework never calls one with another signature.
	if jobtype.Signature(t, options) != methods[0].signature {
		return true
	}
	if literal == nil {
		return false
	}
	for _, element := range literal.Elts {
		field, ok := element.(*ast.KeyValueExpr)
		if !ok || slices.Contains(fields, field.Key.(*ast.Ident).Name) {
			return false
		}
	}

	return true
}

// Returned gives the literal that method returns, or nil when it does anything
// else, or when another package declares it. A return without a value gives the
// zero value, as an empty literal does.
func Returned(pass *analysis.Pass, method *types.Func) *ast.CompositeLit {
	fd := Declared(pass, method)
	// A method with another signature than the framework's may have an empty body.
	if fd == nil || len(fd.Body.List) == 0 {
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
