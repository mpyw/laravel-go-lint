// Package optional reports the optional methods of a job, such as JobOptions, that
// the queue never calls, since they have a pointer receiver and the job is a
// value. The framework says nothing.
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

// A method is an optional method of a job.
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

// methods are the optional methods, which define looks up in the job's type, or
// in its value (queue/job.go:264), and encode in its value (queue/queue.go:601).
// The ID methods matter only to a job whose options make it unique or
// debounced.
var methods = []method{
	{options, "() go.laravel.com/queue.Options", "the job gets the default options, such as a single try", nil},
	{"Middleware", "() []go.laravel.com/queue.Middleware", "the job runs without its middleware", nil},
	{"Failed", "(context.Context, error) error", "nothing runs when the job fails for good", nil},
	{"JobName", "() string", "the job is stored under the name of its type", nil},
	{"UniqueID", "() string", "a unique job has one lock for all its values", []string{"Unique", "UniqueFor"}},
	{"DebounceID", "() string", "a debounced job gives way to the next one with any values", []string{"DebounceFor"}},
}

// Run reports each method that the queue never calls on one of jobs, once: at the
// first of the values of that type. A value that isn't a job itself fails, and
// package handle reports it when it is dispatched.
func Run(pass *analysis.Pass, jobs []dispatch.Value) {
	var seen typeutil.Map
	for _, job := range jobs {
		if !jobtype.IsJob(job.Type) || seen.Set(job.Type, true) != nil {
			continue
		}
		for _, m := range methods {
			if jobtype.PointerSignature(job.Type, m.name) != m.signature || m.fields != nil && lacks(pass, job.Type, m.fields) {
				continue
			}
			words := schema.TypeWords("the queue never calls the %s method of %s, since it has a pointer receiver and the job is a value, so %s: %s", m.name, job.Type, m.without, job.Fix("dispatch"))
			if words != "" {
				pass.ReportRangef(job.At, "%s", words)
			}
		}
	}
}

// lacks reports whether the options of a job of type t are known to set none of
// fields: it has no JobOptions method, or one of this package that does nothing
// but return a literal without them.
func lacks(pass *analysis.Pass, t types.Type, fields []string) bool {
	method := jobtype.Method(t, options)
	if method == nil {
		return true
	}
	literal := returned(pass, method.Origin())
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

// returned gives the literal that method returns, or nil when it does anything
// else, or when another package declares it. A return without a value gives the
// zero value, as an empty literal does.
func returned(pass *analysis.Pass, method *types.Func) *ast.CompositeLit {
	for _, file := range pass.Files {
		for _, decl := range file.Decls {
			fd, ok := decl.(*ast.FuncDecl)
			if !ok || pass.TypesInfo.Defs[fd.Name] != method || fd.Body == nil {
				continue
			}
			if result, ok := fd.Body.List[0].(*ast.ReturnStmt); ok {
				if len(result.Results) == 0 {
					return &ast.CompositeLit{}
				}
				literal, _ := ast.Unparen(result.Results[0]).(*ast.CompositeLit)

				return literal
			}
		}
	}

	return nil
}
