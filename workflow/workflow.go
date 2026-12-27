// Package workflow defines an analyzer that reports the values given to
// go.laravel.com/workflow as workflows that it can't run, the methods of one that it
// refuses, and the steps of one that fail each run. A value has no method with a pointer
// receiver, so one whose Handle has such a receiver stops the boot, and so does an
// optional method, such as WorkflowOptions, with one or with another signature. One that
// is listed as a value isn't known when it is started as a pointer. A run that reaches
// one step twice fails, and so does one that sleeps without a name while a task is
// outstanding, or that gives workflow.CurrentStep the run, not the context of a step. A
// field tagged queue:"model" is stored as any other, since only a job's tag is read. It
// reports too the operations that Handle leaves to a goroutine of a go statement or a
// WaitGroup, when it does nothing more with the run: the run is completed, and never
// tries them again. And it reports the mail and the texts that Handle sends outside a
// step and before a sleep, which the run sends again when it goes on, and the links to a workflow
// that have expired when they are made.
package workflow

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/queue/bare"
	"github.com/mpyw/laravel-go-lint/internal/queue/boot"
	"github.com/mpyw/laravel-go-lint/internal/queue/dispatch"
	"github.com/mpyw/laravel-go-lint/internal/queue/expired"
	"github.com/mpyw/laravel-go-lint/internal/queue/known"
	"github.com/mpyw/laravel-go-lint/internal/queue/optional"
	"github.com/mpyw/laravel-go-lint/internal/queue/outstanding"
	"github.com/mpyw/laravel-go-lint/internal/queue/repeat"
	"github.com/mpyw/laravel-go-lint/internal/queue/replayed"
	"github.com/mpyw/laravel-go-lint/internal/queue/step"
	"github.com/mpyw/laravel-go-lint/internal/queue/wholemodel"
	check "github.com/mpyw/laravel-go-lint/internal/queue/workflow"
)

// Analyzer reports workflows that the framework can't run or doesn't know, methods of a
// workflow that it refuses, and steps, sleeps, and waits that a run reaches twice.
var Analyzer = &analysis.Analyzer{
	Name:     "workflow",
	Doc:      "report workflows that stop the boot when they are listed, and fail each time they are started, since their type has no method Handle(run *workflow.Run) error, as a value whose Handle has a pointer receiver, or has a Failed method with another signature than the framework's, workflows that are started as a pointer and listed as a value, or the other way round, which the application doesn't know, steps, sleeps, waits, and inbox reads that a run reaches twice under one name, which fails it, sleeps without a name and generated tokens that a run reaches while a task of run.Go is outstanding, which fails it too, calls of workflow.CurrentStep that are given the run and not the context of a step, which panic, steps, sleeps, and waits that a go statement or a WaitGroup's Go calls last, so that the run is completed without them, mail and texts that Handle sends outside a step before a run.Sleep, which are sent again when the run goes on, fields tagged queue:\"model\", which only a job's store by the ID of the model, and workflows that stop the boot or fail each start since an optional method, such as WorkflowOptions, has a pointer receiver or another signature than the framework's, and links with workflow.Expires of zero or less, which nobody can open",
	URL:      "https://mpyw.github.io/laravel-go-lint/latest/workflows/#workflow",
	Requires: []*analysis.Analyzer{inspect.Analyzer, boot.Analyzer, known.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		workflows := known.Forms(pass, dispatch.Workflows(pass))
		check.Run(pass, workflows)
		boot.Workflows(pass, workflows)
		repeat.Run(pass)
		outstanding.Run(pass)
		bare.Run(pass)
		step.Run(pass)
		replayed.Run(pass)
		wholemodel.Run(pass)
		expired.Run(pass)
		optional.Workflows(pass, known.Workflows(pass, workflows))

		return nil, nil
	},
}
