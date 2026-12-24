// Package unstarted holds the cases of the workflows that an application lists in one
// form, a value or a pointer, and starts in another.
package unstarted

import (
	"context"

	"go.laravel.com"
	"go.laravel.com/workflow"
)

// These can run in both forms.
type (
	Onboard struct{ ID int64 }
	Approve struct{ ID int64 }
	Remind  struct{ ID int64 }
	Titled  struct{ ID int64 }
)

// Handle runs the workflow.
func (Onboard) Handle(*workflow.Run) error { return nil }

// WorkflowOptions is a method of the pointer. The report on the start is the only one.
func (*Onboard) WorkflowOptions() workflow.Options { return workflow.Options{Queue: "slow"} }

// Handle runs the workflow.
func (Approve) Handle(*workflow.Run) (int, error) { return 1, nil }

// Handle runs the workflow.
func (Remind) Handle(*workflow.Run) error { return nil }

// Handle runs the workflow.
func (Titled) Handle(*workflow.Run) error { return nil }

// WorkflowName names the pointer only, so an application may know both forms.
func (*Titled) WorkflowName() string { return "titled" }

// All is a list of a package.
var All = []any{&Approve{}, Titled{}}

func inLiteral() laravel.Options { return laravel.Options{Workflows: []any{Onboard{}, Remind{}}} }

func inVariable() laravel.Options { return laravel.Options{Workflows: All} }

// A Case starts a workflow on an application with Options. Workflow is the one in the
// form that the application doesn't know, or nil.
type Case struct {
	Options  func() laravel.Options
	Workflow any
	Run      func(ctx context.Context) error
}

// Cases are the starts.
var Cases = []Case{
	{inLiteral, &Onboard{}, func(ctx context.Context) error {
		_, err := workflow.Start(ctx, &Onboard{ID: 1}) // want `\*unstarted\.Onboard isn't a workflow the application knows: add \*unstarted\.Onboard\{\} to laravel\.Options\.Workflows(?<hint> \(the list has unstarted\.Onboard\{\}, and can't have both: start that\))$`
		return err
	}},
	{inVariable, Approve{}, func(ctx context.Context) error {
		_, err := workflow.OnQueue("slow").StartOnce(ctx, "approve.1", Approve{ID: 1}) // want `unstarted\.Approve isn't a workflow the application knows: add unstarted\.Approve\{\} to laravel\.Options\.Workflows(?<hint> \(the list has &unstarted\.Approve\{\}, and can't have both: start that\))$`
		return err
	}},

	// The application knows these.
	{inLiteral, nil, func(ctx context.Context) error {
		_, err := workflow.Start(ctx, Remind{ID: 1})
		return err
	}},
	{inVariable, nil, func(ctx context.Context) error {
		_, err := workflow.Start(ctx, &Approve{ID: 1})
		return err
	}},
}

// Unsure starts a workflow that another application may know so.
func Unsure(ctx context.Context) error {
	_, err := workflow.Start(ctx, &Titled{ID: 1})

	return err
}
