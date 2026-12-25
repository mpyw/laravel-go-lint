// Package flowsignature holds the cases of a workflow's options that have another signature
// than the framework's. Each notes its call.
package flowsignature

import (
	"context"

	"go.laravel.com/queue"
	"go.laravel.com/workflow"

	"example.com/app/queue/shared"
)

// Workflows are those that the oracle starts.
func Workflows() []any { return []any{Order{}, Refund{}, Kept{}} }

// Order has the options of a job.
type Order struct{}

// Handle runs the workflow.
func (Order) Handle(*workflow.Run) error { return nil }

// WorkflowOptions names a queue.
func (Order) WorkflowOptions() queue.Options { // want `the framework never calls the WorkflowOptions method of flowsignature\.Order, since it has another signature, so the workflow gets the default options, without a queue of its own: declare it as WorkflowOptions\(\) workflow\.Options$`
	shared.Call("WorkflowOptions")

	return queue.Options{Queue: "slow"}
}

// Refund takes a context.
type Refund struct{}

// Handle runs the workflow.
func (Refund) Handle(*workflow.Run) (int, error) { return 0, nil }

// WorkflowOptions names a queue.
func (*Refund) WorkflowOptions(context.Context) workflow.Options { // want `the framework never calls the WorkflowOptions method of flowsignature\.Refund, since it has another signature, so the workflow gets the default options, without a queue of its own: declare it as WorkflowOptions\(\) workflow\.Options, with a value receiver$`
	shared.Call("WorkflowOptions")

	return workflow.Options{Queue: "slow"}
}

// Kept has the framework's signature.
type Kept struct{}

// Handle runs the workflow.
func (Kept) Handle(*workflow.Run) error { return nil }

// WorkflowOptions names a queue.
func (Kept) WorkflowOptions() workflow.Options {
	shared.Call("WorkflowOptions")

	return workflow.Options{Queue: "slow"}
}
