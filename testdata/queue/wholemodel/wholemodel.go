// Package wholemodel holds the cases of the workflows with a field tagged queue:"model",
// which a run stores whole, as any other.
package wholemodel

import (
	"context"

	"go.laravel.com/workflow"
)

// A User is a model.
type User struct {
	ID   int64
	Name string
}

// Names are the names that the cases read of their user.
var Names []string

// A Case makes a job or a workflow with the user.
type Case struct {
	Make func(u User) any
	// Ignored is whether the tag does nothing.
	Ignored bool
}

// Cases are the workflows and a job. Each reads the name of its user after another program
// has changed the row.
var Cases = []Case{
	{func(u User) any { return Onboard{User: u} }, true},
	{func(u User) any { return &Remind{User: &u} }, true},
	{func(u User) any { return Greet{User: u} }, false},
}

// Onboard is a workflow.
type Onboard struct {
	User User `queue:"model"` // want `^the tag queue:"model" of User does nothing in the workflow wholemodel\.Onboard, since only a job's is read, and the run stores the whole model as JSON: give the workflow the ID of the model instead, and read the model in each step that needs it$`
}

// Handle runs the workflow.
func (w Onboard) Handle(*workflow.Run) error {
	Names = append(Names, w.User.Name)

	return nil
}

// Remind is one whose pointer runs, with fields of other kinds.
type Remind struct {
	Queue, Path string `queue:"name"`
	Note        string
	User        *User `queue:"model,connection=archive"` // want `^the tag queue:"model" of User does nothing in the workflow wholemodel\.Remind, since .*`
}

// Handle runs the workflow.
func (w *Remind) Handle(*workflow.Run) error {
	Names = append(Names, w.User.Name)

	return nil
}

// Embedding embeds its user.
type Embedding struct {
	*User `queue:"model"` // want `^the tag queue:"model" of \*User does nothing in the workflow wholemodel\.Embedding, since .*`
}

// Handle runs the workflow.
func (Embedding) Handle(*workflow.Run) error { return nil }

// Greet is a job, whose tag is read.
type Greet struct {
	User User `queue:"model"`
}

// Handle runs the job.
func (j Greet) Handle(context.Context) error {
	Names = append(Names, j.User.Name)

	return nil
}

// Other types have no report.
type (
	Alias  = struct{ User User }
	Number int
)

// Handle runs the workflow.
func (Number) Handle(*workflow.Run) error { return nil }
