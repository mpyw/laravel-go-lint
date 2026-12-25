// Package empty gives an application no actions.
package empty

import (
	"go.laravel.com"
	"go.laravel.com/slack"

	"example.com/app/event/clicked/actions"
)

// Elements are the buttons.
func Elements() []slack.Element {
	return []slack.Element{
		slack.Button{Label: "Refund", Action: actions.Refund{ID: 1}}, // want `^a click on this button or menu does nothing, since no list of the application has actions\.Refund`
	}
}

// Options lists nothing.
func Options(routes laravel.Routes) laravel.Options {
	return laravel.Options{SlackActions: nil, Routes: routes}
}
