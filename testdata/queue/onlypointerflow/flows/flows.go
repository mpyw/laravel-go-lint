// Package flows holds workflows that its list has as pointers.
package flows

import "go.laravel.com/workflow"

// Onboard runs as a pointer only.
type Onboard struct{}

// Handle runs the workflow.
func (*Onboard) Handle(*workflow.Run) error { return nil }

// Renew runs in both forms, and its options are those of the pointer.
type Renew struct{}

// Handle runs the workflow.
func (Renew) Handle(*workflow.Run) error { return nil }

// WorkflowOptions are those of the workflow.
func (*Renew) WorkflowOptions() workflow.Options { return workflow.Options{} }

// All is a list as make:workflow writes it.
var All = []any{&Onboard{}, &Renew{}}
