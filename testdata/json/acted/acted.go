// Package acted holds the cases of the actions of Slack buttons and menus.
package acted

import (
	"context"
	"errors"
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

// A Vote sends its choice in its name, which the element reads before it is stored.
type Vote struct {
	ID     int64
	choice string
}

// ActionName names the action.
func (v Vote) ActionName() string { return "vote." + v.choice }

// Handle runs the action.
func (Vote) Handle(context.Context, *slack.Interaction) error { return nil }

// A Mute loses its reason, which its name doesn't have.
type Mute struct {
	ID     int64
	reason string
}

// ActionName names the action.
func (Mute) ActionName() string { return "mute" }

// Handle runs the action.
func (m Mute) Handle(context.Context, *slack.Interaction) error {
	if m.reason == "" {
		return errors.New("the click lost the reason")
	}

	return nil
}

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
	{Fails: "the click lost the reason", Run: func(r *web.Request) (*web.Response, error) {
		return carried(r, slack.Button{Label: "Mute", Action: Mute{ID: 1, reason: "noise"}}, Mute{ID: 1, reason: "noise"}) // want `this message with the action acted\.Mute loses a value, since encoding/json/v2 leaves out its field reason of type string, which isn't exported: export the field, or set it in Handle$`
	}},
	{Run: func(r *web.Request) (*web.Response, error) {
		return carried(r, slack.Button{Label: "Yes", Action: Vote{ID: 1, choice: "yes"}}, Vote{choice: "yes"})
	}},
	{Run: func(r *web.Request) (*web.Response, error) {
		action := Approve{1}

		return carried(r, slack.Button{Label: "Approve", Action: action}, action)
	}},
}
