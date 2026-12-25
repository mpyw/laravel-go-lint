// Package notifications has the buttons and menus of an application.
package notifications

import (
	"go.laravel.com/slack"

	"example.com/app/event/clicked/actions"
)

type hidden struct{ actions.Approve }

// Elements are the buttons and menus.
var Elements = []slack.Element{
	slack.Button{Label: "Approve", Action: actions.Approve{ID: 1}},
	slack.Button{Label: "Refund", Action: actions.Refund{ID: 1}},
	slack.Button{Label: "Refund twice", Action: actions.Refund{ID: 2}},
	slack.UsersSelect{Placeholder: "Assign", Action: &actions.Assign{ID: 1}},
	slack.ConversationsSelect{Placeholder: "Close", Action: &actions.Close{ID: 1}},
	slack.Select{Placeholder: "Level", Options: []slack.Option{{Label: "Low", Action: actions.Level(1)}, {Label: "High", Action: actions.Level(2)}}},
	slack.Button{Label: "Old", Action: actions.Old{ID: 1}},
	slack.Button{Label: "Snooze", Action: actions.Snooze{ID: 1}},
	slack.Button{Label: "Computed", Action: actions.Computed{ID: 1}},
	slack.Button{Label: "Counted", Action: actions.Counted{ID: 1}},
	slack.Button{Label: "Chosen", Action: actions.Chosen{ID: 1}},
	slack.Button{Label: "Hidden", Action: hidden{}},
	slack.Button{Label: "Docs", URL: "https://example.com"},
	slack.Button{Label: "Approve by pointer", Action: &actions.Approve{ID: 1}},
}

// Embedded has an action whose type has no name. It has that of Snooze.
var Embedded = slack.Button{Label: "Snooze", Action: struct{ actions.Snooze }{}}

// Unnamed has an action whose type isn't known.
func Unnamed(action slack.Action) slack.Button { return slack.Button{Label: "Any", Action: action} }
