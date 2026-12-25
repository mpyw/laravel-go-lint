// Package hashed declares Slack actions whose names hold a "#". The oracle
// clicks a button of each action of Actions, which the application lists.
package hashed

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

const version = "#2"

// Refund has a "#" in its name.
type Refund struct{}

// ActionName names the action.
func (Refund) ActionName() string {
	return "refund#v2" // want `a click never runs hashed.Refund, since the framework cuts an action's name at its first "#": take the "#" out of the name`
}

// Handle runs the action.
func (Refund) Handle(context.Context, *slack.Interaction) error { return run("Refund") }

// Assign has its methods on a pointer.
type Assign struct{}

// ActionName names the action.
func (*Assign) ActionName() string {
	return "assign" + version // want `a click never runs hashed.Assign, since the framework cuts an action's name at its first "#": take the "#" out of the name`
}

// Handle runs the action.
func (*Assign) Handle(context.Context, *slack.Interaction) error { return run("Assign") }

// Close has no "#" in its name.
type Close struct{}

// ActionName names the action.
func (Close) ActionName() string { return "close:v2" }

// Handle runs the action.
func (Close) Handle(context.Context, *slack.Interaction) error { return run("Close") }

// Reopen is a value that is an action, and only its pointer has the name. The
// value goes by the name of its type.
type Reopen struct{}

// ActionName names the pointer alone.
func (*Reopen) ActionName() string { return "reopen#v2" }

// Handle runs the action.
func (Reopen) Handle(context.Context, *slack.Interaction) error { return run("Reopen") }

// Actions are the actions that the application lists.
var Actions = []slack.Action{Refund{}, &Assign{}, Close{}, Reopen{}}

// Anchor is no action, so its name is its own.
type Anchor struct{}

// ActionName names an anchor.
func (Anchor) ActionName() string { return "#top" }
