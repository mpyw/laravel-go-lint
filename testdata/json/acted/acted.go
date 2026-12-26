// Package acted holds the cases of the actions of Slack buttons and menus.
package acted

import (
	"context"
	"strconv"
	"time"

	"go.laravel.com/slack"
	"go.laravel.com/web"

	"example.com/app/json/cases"
)

// A Snooze is an action.
type Snooze struct{ For time.Duration }

// Handle runs the action.
func (Snooze) Handle(context.Context, *slack.Interaction) error { return nil }

// A Level encodes itself as text, and has no method to decode itself.
type Level int

// MarshalText writes the number.
func (l Level) MarshalText() ([]byte, error) { return []byte(strconv.Itoa(int(l))), nil }

// An Escalate has a level.
type Escalate struct{ To Level }

// Handle runs the action.
func (Escalate) Handle(context.Context, *slack.Interaction) error { return nil }

// An Approve is one that works.
type Approve struct{ ID int64 }

// Handle runs the action.
func (Approve) Handle(context.Context, *slack.Interaction) error { return nil }

// carried checks the message that carries the element, as a send does, and then runs
// the action as a click does.
func carried(r *web.Request, element slack.Element, action slack.Action) (*web.Response, error) {
	message := slack.Message{Text: "a", Blocks: []slack.Block{slack.Actions{Elements: []slack.Element{element}}}}
	if err := message.Validate(); err != nil {
		return nil, err
	}

	return nil, clicked(r, action)
}

// clicked is set by the oracle, which knows how the framework queues a click.
var clicked func(ctx context.Context, action slack.Action) error

// Clicks sets what a click does.
func Clicks(run func(ctx context.Context, action slack.Action) error) { clicked = run }

// Cases are what the oracle runs.
var Cases = []cases.Case{
	{Fails: "that couldn't be encoded", Run: func(r *web.Request) (*web.Response, error) {
		action := Snooze{}

		return carried(r, slack.Button{Label: "Later", Action: action}, action) // want `every message with the action acted\.Snooze fails, since encoding/json/v2 can't encode its field For of type time\.Duration: use an int64 instead, such as a number of seconds$`
	}},
	{Fails: "doesn't decode", Run: func(r *web.Request) (*web.Response, error) {
		action := Escalate{1}

		return carried(r, &slack.Button{Label: "Up", Action: action}, action) // want `a click can't read the action acted\.Escalate back, since encoding/json/v2 can't decode its field To of type acted\.Level from the text that its own method writes: give acted\.Level an UnmarshalText method$`
	}},
	{Run: func(r *web.Request) (*web.Response, error) {
		action := Approve{1}

		return carried(r, slack.Button{Label: "Approve", Action: action}, action)
	}},
}
