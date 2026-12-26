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
	Named   struct{ ID int64 }
)

// Handle runs the workflow.
func (Onboard) Handle(*workflow.Run) error { return nil }

// Handle runs the workflow.
func (Approve) Handle(*workflow.Run) (int, error) { return 1, nil }

// Handle runs the workflow.
func (Remind) Handle(*workflow.Run) error { return nil }

// Handle runs the workflow.
func (Titled) Handle(*workflow.Run) error { return nil }

// WorkflowName names the pointer only, so the boot refuses the value, and says to list a
// pointer.
func (*Titled) WorkflowName() string { return "titled" }

// Handle runs the workflow.
func (Named) Handle(*workflow.Run) error { return nil }

// WorkflowName names the pointer only.
func (*Named) WorkflowName() string { return "named" }

// All is a list of a package.
var All = []any{&Approve{}}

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
		_, err := workflow.Start(ctx, &Onboard{ID: 1}) // want `\*unstarted\.Onboard isn't a workflow the application knows: add \*unstarted\.Onboard\{\} to laravel\.Options\.Workflows(?<hint> \(the list has unstarted\.Onboard\{\}: don't add this, and start that\))$`
		return err
	}},
	{inVariable, Approve{}, func(ctx context.Context) error {
		_, err := workflow.OnQueue("slow").StartOnce(ctx, "approve.1", Approve{ID: 1}) // want `unstarted\.Approve isn't a workflow the application knows: add unstarted\.Approve\{\} to laravel\.Options\.Workflows(?<hint> \(the list has &unstarted\.Approve\{\}: don't add this, and start that\))$`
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

// Unsure has a start of a value that can't be listed, for its WorkflowName. The pointer is
// listed, so the start has one report, with the fix that is enough. The other has none.
func Unsure(ctx context.Context) error {
	_ = laravel.Options{Workflows: []any{Titled{}}} // want `the method unstarted\.Titled\.WorkflowName has a pointer receiver, so workflows would ignore it: use a value receiver, or register a \*unstarted\.Titled instead$`
	_ = laravel.Options{Workflows: []any{&Named{}}}
	_, _ = workflow.Start(ctx, Named{ID: 1}) // want `unstarted\.Named isn't a workflow the application knows: add unstarted\.Named\{\} to laravel\.Options\.Workflows(?<hint> \(the list has &unstarted\.Named\{\}: don't add this, and start that\))$`
	_, err := workflow.Start(ctx, &Titled{ID: 1})

	return err
}
