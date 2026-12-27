// Package workflow reports the values that a program starts as workflows and that the
// framework can't run for their Handle, such as a value whose Handle has a pointer
// receiver.
package workflow

import (
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/mpyw/laravel-go-lint/internal/model/schema"
	"github.com/mpyw/laravel-go-lint/internal/queue/dispatch"
	"github.com/mpyw/laravel-go-lint/internal/queue/jobtype"
	"github.com/mpyw/laravel-go-lint/internal/typename"
)

// Run reports each start of a value that is no workflow. The error depends on
// laravel.Options.Workflows: a type that isn't there is unknown to the start
// (definitionOf, workflow/workflow.go:309), and one that is there stops the boot. So
// the report says in our words what is true of both.
func Run(pass *analysis.Pass, workflows []dispatch.Value) {
	for _, workflow := range workflows {
		if workflow.How == dispatch.Listed || jobtype.IsWorkflow(workflow.Type) {
			continue
		}
		if words := schema.TypeWords("every start of %s fails, since ", workflow.Type); words != "" {
			pass.ReportRangef(workflow.At, "%s", words+reason(pass, workflow))
		}
	}
}

// reason says why the framework can't run workflow, and the fix.
func reason(pass *analysis.Pass, workflow dispatch.Value) string {
	t := workflow.Type
	switch {
	// It may be a job that is given in the wrong place.
	case jobtype.IsJob(t):
		return "it is a job: dispatch it with queue.Dispatch"
	case jobtype.Method(t, jobtype.Handle) != nil:
		return jobtype.Because(jobtype.WrongSignature(jobtype.Handle), Redeclare(pass, t))
	case jobtype.IsWorkflow(types.NewPointer(t)):
		fix := workflow.Fix(pass, jobtype.Handle, handleOf(types.NewPointer(t)), "list and start a pointer")

		return jobtype.Because(jobtype.PointerReceiver(jobtype.Handle, "workflow"), fix)
	}

	return "it isn't a workflow: give it a method Handle(run *workflow.Run) error"
}

// Redeclare is the fix of the Handle method of t, whose signature isn't a workflow's.
func Redeclare(pass *analysis.Pass, t types.Type) string {
	source := handleOf(t)

	return jobtype.Fix(pass, t, jobtype.Handle, source, "it", "declare %s as "+source)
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
