// Package onlypointerflow starts workflows as values that a list has as pointers.
package onlypointerflow

import (
	"context"

	"go.laravel.com/workflow"

	"example.com/app/queue/onlypointerflow/flows"
)

// Cases are the starts, on an application that knows flows.All.
var Cases = []func(ctx context.Context) error{
	func(ctx context.Context) error {
		_, err := workflow.Start(ctx, flows.Onboard{}) // want `every start of flows\.Onboard fails, since its Handle method has a pointer receiver and the workflow is a value: start a \*flows\.Onboard$`
		return err
	},
	func(ctx context.Context) error {
		_, err := workflow.Start(ctx, flows.Renew{}) // want `every start of flows\.Renew fails, since its WorkflowOptions method has a pointer receiver and the workflow is a value: start a \*flows\.Renew$`
		return err
	},

	// The application knows these.
	func(ctx context.Context) error {
		_, err := workflow.Start(ctx, &flows.Onboard{})
		return err
	},
	func(ctx context.Context) error {
		_, err := workflow.Start(ctx, &flows.Renew{})
		return err
	},
}
