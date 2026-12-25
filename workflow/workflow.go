// Package workflow defines an analyzer that reports the values given to
// go.laravel.com/workflow as workflows that it can't run, the methods of one that it
// never calls, and the steps of one that fail each run. A value has no method with a
// pointer receiver, so one whose Handle has such a receiver stops the boot, and an
// optional method, such as WorkflowOptions, is never called. One that is listed as a
// value isn't known when it is started as a pointer. A run that reaches one step twice
// fails, and so does one that sleeps without a name while a task is outstanding.
package workflow

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/queue/boot"
	"github.com/mpyw/laravel-go-lint/internal/queue/dispatch"
	"github.com/mpyw/laravel-go-lint/internal/queue/known"
	"github.com/mpyw/laravel-go-lint/internal/queue/optional"
	"github.com/mpyw/laravel-go-lint/internal/queue/outstanding"
	"github.com/mpyw/laravel-go-lint/internal/queue/repeat"
	check "github.com/mpyw/laravel-go-lint/internal/queue/workflow"
)

// Analyzer reports workflows that the framework can't run or doesn't know, methods of a
// workflow that it never calls, and steps, sleeps, and waits that a run reaches twice.
var Analyzer = &analysis.Analyzer{
	Name:     "workflow",
	Doc:      "report workflows that stop the boot when they are listed, and fail each time they are started, since their type has no method Handle(run *workflow.Run) error, as a value whose Handle has a pointer receiver, or has a Failed method with another signature than the framework's, workflows that are started as a pointer and listed as a value, or the other way round, which the application doesn't know, steps, sleeps, waits, and inbox reads that a run reaches twice under one name, which fails it, sleeps without a name and generated tokens that a run reaches while a task of run.Go is outstanding, which fails it too, and optional methods of a workflow, such as WorkflowOptions, that the framework never calls since they have a pointer receiver or another signature than the framework's",
	URL:      "https://mpyw.github.io/laravel-go-lint/queues/#workflow",
	Requires: []*analysis.Analyzer{inspect.Analyzer, boot.Analyzer, known.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		workflows := dispatch.Workflows(pass)
		check.Run(pass, workflows)
		boot.Workflows(pass, workflows)
		repeat.Run(pass)
		outstanding.Run(pass)
		optional.Workflows(pass, known.Workflows(pass, workflows))

		return nil, nil
	},
}
