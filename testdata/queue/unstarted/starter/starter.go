// Package starter starts a workflow, which the package roster lists.
package starter

import (
	"context"

	"go.laravel.com/workflow"
)

// A Trial can run in both forms.
type Trial struct{ ID int64 }

// Handle runs the workflow.
func (Trial) Handle(*workflow.Run) error { return nil }

// Start starts a trial.
func Start(ctx context.Context) error {
	_, err := workflow.Start(ctx, &Trial{ID: 1})

	return err
}
