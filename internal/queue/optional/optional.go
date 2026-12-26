// Package optional reports the optional methods of a job, such as JobOptions, and
// of a workflow, such as WorkflowOptions, that the framework never calls, since
// they have a pointer receiver and the job or the workflow is a value, or another
// signature than the framework's. The framework says nothing. Line numbers are those of
// go.laravel.com v0.5.0.
package optional

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/model/schema"
	"github.com/mpyw/laravel-go-lint/internal/queue/dispatch"
	"github.com/mpyw/laravel-go-lint/internal/queue/jobtype"
	"github.com/mpyw/laravel-go-lint/internal/typename"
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
	// mistaken reports whether a method of this name, with another signature, was meant
	// for the framework, and not for a purpose of its own. It is nil for one that stops
	// the boot with another signature, which package boot reports, and for a name, which
	// may be one of the application's own.
	mistaken func(sig *types.Signature) bool
}

// givesOptions reports whether sig is that of a method made for the framework's options:
// it takes or gives those of a job or a workflow, or a pointer or a list of them.
func givesOptions(sig *types.Signature) bool {
	for _, vars := range []*types.Tuple{sig.Params(), sig.Results()} {
		for v := range vars.Variables() {
			switch strings.TrimLeft(typename.Of(v.Type()), "*[]") {
			case "go.laravel.com/queue.Options", "go.laravel.com/workflow.Options":
				return true
			}
		}
	}

	return false
}

// anySignature is for a method whose name has no other purpose on a job whose options may
// ask for it.
func anySignature(*types.Signature) bool { return true }

const options = "JobOptions"

// methods are the optional methods of a job, which define looks up in the job's
// type, or in its value (queue/job.go:264), and encode in its value
// (queue/queue.go:601). The ID methods matter only to a job whose options make it
// unique or debounced.
var methods = []method{
	{options, "() go.laravel.com/queue.Options", "the job gets the default options, such as a single try", nil, givesOptions},
	{"Middleware", "() []go.laravel.com/queue.Middleware", "the job runs without its middleware", nil, nil},
	{jobtype.Failed, jobtype.FailedSignature, "nothing runs when the job fails for good", nil, nil},
	{"JobName", "() string", "the job is stored under the name of its type", nil, nil},
	{"UniqueID", "() string", "a unique job has one lock for all its values", []string{"Unique", "UniqueFor"}, nil},
	{"DebounceID", "() string", "a debounced job gives way to the next one with any values", []string{"DebounceFor"}, anySignature},
}

// workflowMethods are those of a workflow, which define looks up in the workflow's
// type, or in its value (workflow/workflow.go:225).
var workflowMethods = []method{
	{"WorkflowName", "() string", "its runs are stored under the name of its type", nil, nil},
	{"WorkflowOptions", "() go.laravel.com/workflow.Options", "the workflow gets the default options, without a queue of its own", nil, givesOptions},
	{jobtype.Failed, jobtype.FailedSignature, "nothing of its own runs when a run fails for good", nil, nil},
}

// Jobs reports each method that the queue never calls on one of jobs. A value that
// isn't a job itself fails, and package handle reports it when it is dispatched.
func Jobs(pass *analysis.Pass, jobs []dispatch.Value) {
	report(pass, jobs, jobtype.IsJob, methods, "the queue never calls the %s method of %s, since it has a pointer receiver and the job is a value, so %s", "dispatch")
	declared(pass, jobtype.IsJob, methods, "queue")
}

// Workflows reports each method that the framework never calls on one of
// workflows. A value that isn't a workflow itself is package workflow's to report.
func Workflows(pass *analysis.Pass, workflows []dispatch.Value) {
	report(pass, workflows, jobtype.IsWorkflow, workflowMethods, "the framework never calls the %s method of %s, since it has a pointer receiver and the workflow is a value, so %s", "start")
	declared(pass, jobtype.IsWorkflow, workflowMethods, "framework")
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

// declared reports each of methods that the package declares with another signature than
// the framework's, by mistake, on a type that runs says can run as a value or a pointer.
// Nothing makes the framework call one, so the report needs no use of the type, and is
// where the method is. A method that the package calls itself has a purpose of its own
// (jobtype.Called). One of another package is left out, and a type of a test is no reason
// to report code outside the tests.
func declared(pass *analysis.Pass, runs func(types.Type) bool, methods []method, who string) {
	reported := map[*types.Func]bool{}
	scope := pass.Pkg.Scope()
	for _, name := range scope.Names() {
		typ, ok := scope.Lookup(name).(*types.TypeName)
		if !ok || typ.IsAlias() || !runs(types.NewPointer(typ.Type())) {
			continue
		}
		t := types.NewPointer(typ.Type())
		for _, m := range methods {
			fn := jobtype.Method(t, m.name)
			if m.mistaken == nil || fn == nil || jobtype.Signature(t, m.name) == m.signature || !m.mistaken(fn.Signature()) {
				continue
			}
			fn = fn.Origin()
			if fn.Pkg() != pass.Pkg || dispatch.InTest(pass, typ.Pos()) && !dispatch.InTest(pass, fn.Pos()) || reported[fn] {
				continue
			}
			if m.fields != nil && lacks(pass, t, m.fields) || jobtype.Called(pass, fn) {
				continue
			}
			reported[fn] = true
			source := jobtype.Source(m.name, m.signature)
			change := "declare %s as " + source
			if runs(typ.Type()) && jobtype.Method(typ.Type(), m.name) == nil {
				// A value of the type would lack the method still.
				change += ", with a value receiver"
			}
			words := fmt.Sprintf("the %s never calls the %s method of %s, since it has another signature, so %s", who, m.name, jobtype.Text(typ.Type()), m.without)
			pass.Report(analysis.Diagnostic{
				Pos: fn.Pos(), End: fn.Pos() + token.Pos(len(m.name)),
				Message: jobtype.Because(words, jobtype.Fix(pass, t, m.name, source, "it", change)),
			})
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
