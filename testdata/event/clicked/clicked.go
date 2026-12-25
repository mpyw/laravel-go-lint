// Package clicked gives an application its Slack actions.
package clicked

import (
	"go.laravel.com"
	"go.laravel.com/slack"

	"example.com/app/event/clicked/actions"
	"example.com/app/event/clicked/notifications"
)

// Escalate isn't listed.
type Escalate struct{ actions.Approve }

// Elements are the buttons and menus.
func Elements() []slack.Element {
	return append(notifications.Elements,
		slack.Button{Label: "Escalate", Action: Escalate{}}, // want `^a click on this button or menu does nothing, since no list of the application has clicked\.Escalate: add clicked\.Escalate{} to laravel\.Options\.SlackActions$`
		slack.Button{Label: "Again", Action: Escalate{}})
}

// Options lists some of the actions.
func Options(routes laravel.Routes) laravel.Options {
	return laravel.Options{
		Routes:       routes,
		SlackActions: actions.All, // want `^a click on the button or menu of example\.com/app/event/clicked/notifications/notifications\.go:15 does nothing, since no list of the application has actions\.Refund: add actions\.Refund{} to laravel\.Options\.SlackActions$` `^a click on the button or menu of example\.com/app/event/clicked/notifications/notifications\.go:18 does nothing, since no list of the application has actions\.Close: add &actions\.Close{} to laravel\.Options\.SlackActions$` `^a click on the button or menu of example\.com/app/event/clicked/notifications/notifications\.go:19 does nothing, since no list of the application has actions\.Level: add a value of that type to laravel\.Options\.SlackActions$` `^a click on the button or menu of example\.com/app/event/clicked/notifications/notifications\.go:21 does nothing, since no list of the application has actions\.Snooze: add actions\.Snooze{} to laravel\.Options\.SlackActions$` `^a click on the button or menu of example\.com/app/event/clicked/notifications/notifications\.go:24 does nothing, since no list of the application has actions\.Chosen: add actions\.Chosen{} to laravel\.Options\.SlackActions$` `^a click on the button or menu of example\.com/app/event/clicked/notifications/notifications\.go:25 does nothing, since no list of the application has notifications\.hidden: add a value of that type to laravel\.Options\.SlackActions$`
	}
}

// Command has options of its own, and answers no click.
func Command() laravel.Options { return laravel.Options{Packages: nil} }
