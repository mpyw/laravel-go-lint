// Package workflow reports the values that a program lists or starts as workflows
// and that the framework can't run, such as a value whose Handle has a pointer
// receiver.
package workflow

import (
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/mpyw/laravel-go-lint/internal/model/schema"
	"github.com/mpyw/laravel-go-lint/internal/queue/dispatch"
	"github.com/mpyw/laravel-go-lint/internal/queue/jobtype"
)

// Run reports each of workflows that the framework refuses. A listed one stops the
// boot, and the report is its error. A start of one fails too, but the error depends
// on laravel.Options.Workflows: a type that isn't there is unknown to the start
// (definitionOf, workflow/workflow.go:274), and one that is there stops the boot. So
// that report says in our words what is true of both.
func Run(pass *analysis.Pass, workflows []dispatch.Value) {
	for _, workflow := range workflows {
		if workflow.Type == types.Typ[types.UntypedNil] {
			pass.ReportRangef(workflow.At, "a workflow is nil: list a value of each workflow type, such as workflows.OnboardUser{}")
			continue
		}
		boot, start := refusal(workflow)
		if boot == "" {
			continue
		}
		format := "every start of %s fails, since " + start
		if workflow.How == dispatch.Listed {
			format = boot
		}
		if words := schema.TypeWords(format, workflow.Type); words != "" {
			pass.ReportRangef(workflow.At, "%s", words)
		}
	}
}

const (
	none      = "isn't a workflow: give it a method Handle(run *workflow.Run) error"
	badHandle = "has the wrong signature: it takes (run *workflow.Run) and returns an error, or a value and an error"
	badFailed = "has the wrong signature: it takes (ctx context.Context, err error) and returns an error"
)

// refusal gives the first of the errors that define returns for a workflow, with %s
// for its type (workflow/workflow.go:219), and the reason in our words. Both are ""
// for one that the framework can run. An empty WorkflowName comes before these, and
// isn't read: these errors hold with another name too.
func refusal(workflow dispatch.Value) (boot, start string) {
	t := workflow.Type
	switch {
	case jobtype.Method(t, jobtype.Handle) != nil && !jobtype.IsWorkflow(t):
		return "the method %s.Handle " + badHandle, "its Handle method " + badHandle
	case jobtype.IsWorkflow(t):
		if failed := jobtype.Signature(t, jobtype.Failed); failed != "" && failed != jobtype.FailedSignature {
			return "the method %s.Failed " + badFailed, "its Failed method " + badFailed
		}

		return "", ""
	case jobtype.IsWorkflow(types.NewPointer(t)):
		return "%s " + none, "its Handle method has a pointer receiver and the workflow is a value: " + workflow.Fix("start")
	}

	return "%s " + none, "it " + none
}
