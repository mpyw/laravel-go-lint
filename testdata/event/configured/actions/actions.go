// Package actions declares Slack actions with a JobOptions method each. The framework
// ignores some of them.
package actions

import (
	"context"

	"go.laravel.com/queue"
	"go.laravel.com/slack"
)

// An Action is what the others embed for its Handle.
type Action struct{ ID int64 }

// Handle runs the action.
func (Action) Handle(context.Context, *slack.Interaction) error { return nil }

func slow() queue.Options { return queue.Options{Queue: "slow", Tries: 3} }

// These have a JobOptions with a pointer receiver.
type (
	Refund struct{ Action }
	Assign struct{ Action }
	Close  struct{ Refund }
	Reopen struct{ Action }
)

// JobOptions has a pointer receiver.
func (*Refund) JobOptions() queue.Options { return slow() }

// JobOptions has a pointer receiver.
func (*Assign) JobOptions() queue.Options { return slow() }

// JobOptions has another result too.
func (*Reopen) JobOptions() *queue.Options { return new(slow()) }

// These have a JobOptions with another signature.
type (
	Snooze   struct{ Action }
	Escalate struct{ Action }
)

// JobOptions takes a context.
func (Snooze) JobOptions(context.Context) queue.Options { return slow() }

// JobOptions returns a pointer.
func (*Escalate) JobOptions() *queue.Options { return new(slow()) }

// Approve and Merge have the framework's.
type (
	Approve struct{ Action }
	Merge   struct{ Action }
)

// JobOptions has a value receiver.
func (Approve) JobOptions() queue.Options { return slow() }

// JobOptions has a pointer receiver, and the action is listed as one.
func (*Merge) JobOptions() queue.Options { return slow() }

// These have no options, or a method for a purpose of their own.
type (
	Plain  struct{ Action }
	Styled struct{ Action }
	Shared struct{ Action }
)

// JobOptions gives no options of a queue.
func (Styled) JobOptions() []string { return nil }

// JobOptions is for other code of the package.
func (Shared) JobOptions(name string) queue.Options { return queue.Options{Queue: name} }

// Mail gives the options of another job.
func Mail(s Shared) queue.Options { return s.JobOptions("mail") }

// Used is for other code of the package, and is listed there.
var Used = []slack.Action{Shared{}}

// All is a list with a mistake.
var All = []slack.Action{0: Assign{}, 1: Approve{}}

// These start with a mistake that other code takes out.
var (
	Swapped  = []slack.Action{Assign{}}
	Replaced = []slack.Action{Assign{}}
)

// Correct gives Swapped an action whose options the framework finds.
func Correct() { Swapped[0] = &Assign{} }
