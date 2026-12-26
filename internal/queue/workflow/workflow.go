// Package workflow reports the values that a program starts as workflows and that the
// framework can't run, such as a value whose Handle has a pointer receiver. It gives
// the errors for a listed one to package boot.
package workflow

import (
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/mpyw/laravel-go-lint/internal/model/schema"
	"github.com/mpyw/laravel-go-lint/internal/queue/dispatch"
	"github.com/mpyw/laravel-go-lint/internal/queue/jobtype"
	"github.com/mpyw/laravel-go-lint/internal/typename"
)

// Run reports each start of a workflow that the framework refuses. The error depends
// on laravel.Options.Workflows: a type that isn't there is unknown to the start
// (definitionOf, workflow/workflow.go:274), and one that is there stops the boot. So
// the report says in our words what is true of both.
func Run(pass *analysis.Pass, workflows []dispatch.Value) {
	for _, workflow := range workflows {
		if workflow.How == dispatch.Listed || Runs(workflow.Type) {
			continue
		}
		if words := schema.TypeWords("every start of %s fails, since ", workflow.Type); words != "" {
			pass.ReportRangef(workflow.At, "%s", words+Refuse(pass, workflow).start)
		}
	}
}

// Runs reports whether the framework can run a workflow of type t.
func Runs(t types.Type) bool {
	failed := jobtype.Signature(t, jobtype.Failed)

	return jobtype.IsWorkflow(t) && (failed == "" || failed == jobtype.FailedSignature)
}

// A Refusal is why the framework can't run a workflow.
type Refusal struct {
	// Boot is the error that stops the boot when the workflow is listed, with %s for its
	// type, and Hint what to add to it, or "".
	Boot, Hint string
	// start is the reason in our words, with the fix.
	start string
}

const (
	none      = "isn't a workflow: give it a method Handle(run *workflow.Run) error"
	badHandle = "has the wrong signature: it takes (run *workflow.Run) and returns an error, or a value and an error"
	badFailed = "has the wrong signature: it takes (ctx context.Context, err error) and returns an error"
	another   = "has another signature than the framework's"
)

// Refuse gives the first of the errors that define returns for a workflow that doesn't
// Runs (workflow/workflow.go:219). An empty WorkflowName comes before these, and isn't
// read: these errors hold with another name too.
func Refuse(pass *analysis.Pass, workflow dispatch.Value) Refusal {
	t := workflow.Type
	switch {
	case jobtype.IsWorkflow(t):
		fix := jobtype.Redeclare(pass, t, jobtype.Failed, jobtype.FailedSignature)

		return Refusal{"the method %s.Failed " + badFailed, fix, jobtype.Because("its Failed method "+another, fix)}
	case jobtype.Method(t, jobtype.Handle) != nil:
		source := handleOf(t)
		fix := jobtype.Fix(pass, t, jobtype.Handle, source, "it", "declare %s as "+source)
		// It may be a job that is given in the wrong place.
		if jobtype.IsJob(t) {
			return Refusal{"the method %s.Handle " + badHandle, jobtype.Or(fix, "list it with the jobs"), "its Handle method is a job's: " + jobtype.Or(fix, "dispatch it with queue.Dispatch")}
		}

		return Refusal{"the method %s.Handle " + badHandle, fix, jobtype.Because("its Handle method "+another, fix)}
	case jobtype.IsWorkflow(types.NewPointer(t)):
		fix := workflow.Fix(pass, jobtype.Handle, handleOf(types.NewPointer(t)), "list and start a pointer")

		return Refusal{"%s " + none, "its Handle method has a pointer receiver: " + fix, jobtype.Because("its Handle method has a pointer receiver and the workflow is a value", fix)}
	}

	return Refusal{"%s " + none, "", "it " + none}
}

// handleOf is the Handle method of a workflow as t could declare it, with the output of the
// one that t has: a first result that is no error, alone or with one more.
func handleOf(t types.Type) string {
	const source = "Handle(run *workflow.Run) "
	results := jobtype.Method(t, jobtype.Handle).Origin().Signature().Results()
	if n := results.Len(); n > 0 && n < 3 && !typename.Is(results.At(0).Type(), "error") {
		return source + "(" + types.TypeString(results.At(0).Type(), (*types.Package).Name) + ", error)"
	}

	return source + "error"
}
