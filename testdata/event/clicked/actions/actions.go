// Package actions declares the Slack actions of an application.
package actions

import (
	"context"

	"go.laravel.com/slack"
)

// Ran holds the names of the actions that ran.
var Ran []string

func run(name string) error {
	Ran = append(Ran, name)

	return nil
}

// All are the actions that the application lists.
var All = []slack.Action{Approve{}, &Assign{}, Renamed{}}

// Changed is a list that init adds to.
var Changed = []slack.Action{Approve{}}

func init() { Changed = append(Changed, Refund{}) }

// Mixed holds an action whose type isn't known.
var Mixed = []slack.Action{slack.Action(Approve{})}

// Approve is listed.
type Approve struct{ ID int64 }

// Handle runs the action.
func (Approve) Handle(context.Context, *slack.Interaction) error { return run("Approve") }

// Assign is listed as a pointer.
type Assign struct{ ID int64 }

// Handle runs the action.
func (*Assign) Handle(context.Context, *slack.Interaction) error { return run("Assign") }

// Refund isn't listed.
type Refund struct{ ID int64 }

// Handle runs the action.
func (Refund) Handle(context.Context, *slack.Interaction) error { return run("Refund") }

// Close isn't listed, and only its pointer is an action.
type Close struct{ ID int64 }

// Handle runs the action.
func (*Close) Handle(context.Context, *slack.Interaction) error { return run("Close") }

// Level isn't listed, and is no struct.
type Level int

// Handle runs the action.
func (Level) Handle(context.Context, *slack.Interaction) error { return run("Level") }

// Renamed is listed, and runs the buttons of the type Old too.
type Renamed struct{ ID int64 }

// Handle runs the action.
func (Renamed) Handle(context.Context, *slack.Interaction) error { return run("Renamed") }

// ActionName is the name of Old.
func (Renamed) ActionName() string { return "example.com/app/event/clicked/actions.Old" }

// Old isn't listed, but its name is that of Renamed.
type Old struct{ ID int64 }

// Handle runs the action.
func (Old) Handle(context.Context, *slack.Interaction) error { return run("Old") }

// Snooze isn't listed, and has a name of its own.
type Snooze struct{ ID int64 }

// Handle runs the action.
func (Snooze) Handle(context.Context, *slack.Interaction) error { return run("Snooze") }

// ActionName is a constant.
func (Snooze) ActionName() string { return "snooze" }

var name = "computed"

// Computed isn't listed, and its name isn't known.
type Computed struct{ ID int64 }

// Handle runs the action.
func (Computed) Handle(context.Context, *slack.Interaction) error { return run("Computed") }

// ActionName is no constant.
func (Computed) ActionName() string { return name }

// Counted isn't listed, and its name takes a statement.
type Counted struct{ ID int64 }

// Handle runs the action.
func (Counted) Handle(context.Context, *slack.Interaction) error { return run("Counted") }

// ActionName does more than return.
func (Counted) ActionName() string {
	n := "counted"

	return n
}

// Quiet and Numbered are no actions, and their methods are the application's own.
type (
	Quiet    struct{}
	Numbered struct{}
)

// ActionName does nothing.
func (Quiet) ActionName() {}

// ActionName is no text.
func (Numbered) ActionName() int { return 1 }

// Chosen isn't listed, and its ActionName isn't the framework's.
type Chosen struct{ ID int64 }

// Handle runs the action.
func (Chosen) Handle(context.Context, *slack.Interaction) error { return run("Chosen") }

// ActionName takes an argument.
func (Chosen) ActionName(string) (name string) { return }
