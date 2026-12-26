// Package flowsignature holds the cases of a workflow's options that have another signature
// than the framework's. Each notes its call.
package flowsignature

import (
	"context"

	"go.laravel.com/queue"
	"go.laravel.com/workflow"

	"example.com/app/queue/shared"
)

// Order has the options of a job.
type Order struct{}

// Handle runs the workflow.
func (Order) Handle(*workflow.Run) error { return nil }

// WorkflowOptions names a queue.
func (Order) WorkflowOptions() queue.Options {
	shared.Call("WorkflowOptions")

	return queue.Options{Queue: "slow"}
}

// Refund takes a context.
type Refund struct{}

// Handle runs the workflow.
func (Refund) Handle(*workflow.Run) (int, error) { return 0, nil }

// WorkflowOptions names a queue.
func (*Refund) WorkflowOptions(context.Context) workflow.Options {
	shared.Call("WorkflowOptions")

	return workflow.Options{Queue: "slow"}
}

// Named has a name that takes a language.
type Named struct{}

// Handle runs the workflow.
func (Named) Handle(*workflow.Run) error { return nil }

// WorkflowName names the workflow for a reader.
func (Named) WorkflowName(language string) string { return language }

// WorkflowOptions lists what a reader can choose.
func (Named) WorkflowOptions() []string { return nil }

// Kept has the framework's signature.
type Kept struct{}

// Handle runs the workflow.
func (Kept) Handle(*workflow.Run) error { return nil }

// WorkflowOptions names a queue.
func (Kept) WorkflowOptions() workflow.Options {
	shared.Call("WorkflowOptions")

	return workflow.Options{Queue: "slow"}
}

// A Case starts a workflow.
type Case struct {
	// Workflow is what laravel.Options.Workflows has.
	Workflow any
	Run      func(ctx context.Context) error
}

// Starts are the cases of the workflows that are started. Each of those with a report
// fails on an application that doesn't know the workflow, and none that lists it boots.
var Starts = []Case{
	{Order{}, func(ctx context.Context) error {
		_, err := workflow.Start(ctx, Order{}) // want `every start of flowsignature\.Order fails, since its WorkflowOptions method has the wrong signature: declare it as WorkflowOptions\(\) workflow\.Options$`
		return err
	}},
	{Refund{}, func(ctx context.Context) error {
		_, err := workflow.Start(ctx, Refund{}) // want `every start of flowsignature\.Refund fails, since its WorkflowOptions method has a pointer receiver and the workflow is a value: declare it as WorkflowOptions\(\) workflow\.Options, with a value receiver$`
		return err
	}},
	{Named{}, func(ctx context.Context) error {
		_, err := workflow.Start(ctx, Named{}) // want `every start of flowsignature\.Named fails, since its WorkflowName method has the wrong signature: declare it as WorkflowName\(\) string$` `every start of flowsignature\.Named fails, since its WorkflowOptions method has the wrong signature: declare it as WorkflowOptions\(\) workflow\.Options$`
		return err
	}},

	// The framework calls the methods of this one.
	{Kept{}, func(ctx context.Context) error {
		_, err := workflow.Start(ctx, Kept{})
		return err
	}},
}
