// Package queueworkflow defines an analyzer that reports the values given to
// go.laravel.com/workflow as workflows that it can't run, and the methods of one
// that it never calls. A value has no method with a pointer receiver, so one whose
// Handle has such a receiver stops the boot, and an optional method, such as
// WorkflowOptions, is never called.
package queueworkflow

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/queue/dispatch"
	"github.com/mpyw/laravel-go-lint/internal/queue/optional"
	"github.com/mpyw/laravel-go-lint/internal/queue/workflow"
)

// Analyzer reports workflows that the framework can't run, and methods of a
// workflow that it never calls.
var Analyzer = &analysis.Analyzer{
	Name:     "queueworkflow",
	Doc:      "report workflows that stop the boot when they are listed, and fail each time they are started, since their type has no method Handle(run *workflow.Run) error, as a value whose Handle has a pointer receiver, or has a Failed method with another signature than the framework's, and optional methods of a workflow, such as WorkflowOptions, that the framework never calls since they have a pointer receiver",
	URL:      "https://mpyw.github.io/laravel-go-lint/queues/#queueworkflow",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		workflows := dispatch.Workflows(pass)
		workflow.Run(pass, workflows)
		optional.Workflows(pass, workflows)

		return nil, nil
	},
}
