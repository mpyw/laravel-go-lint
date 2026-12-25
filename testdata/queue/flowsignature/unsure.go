package flowsignature

import (
	"context"

	"go.laravel.com/workflow"
)

// Named has a name that takes a language, which may be for something else.
type Named struct{}

// Handle runs the workflow.
func (Named) Handle(*workflow.Run) error { return nil }

// WorkflowName names the workflow for a reader.
func (Named) WorkflowName(language string) string { return language }

// WorkflowOptions lists what a reader can choose.
func (Named) WorkflowOptions() []string { return nil }

// Send is a job, whose options a workflow doesn't have.
type Send struct{}

// Handle runs the job.
func (Send) Handle(context.Context) error { return nil }

// WorkflowOptions gives the options of a workflow that the job starts.
func (Send) WorkflowOptions(context.Context) workflow.Options { return workflow.Options{} }
