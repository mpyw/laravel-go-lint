package flowsignature

import (
	"context"

	"go.laravel.com/workflow"
)

// Send is a job, whose options a workflow doesn't have.
type Send struct{}

// Handle runs the job.
func (Send) Handle(context.Context) error { return nil }

// WorkflowOptions gives the options of a workflow that the job starts.
func (Send) WorkflowOptions(context.Context) workflow.Options { return workflow.Options{} }
