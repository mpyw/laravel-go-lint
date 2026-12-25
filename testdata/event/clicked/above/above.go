// Package above imports the options of an application, which can't import its action.
package above

import (
	"go.laravel.com"
	"go.laravel.com/slack"

	"example.com/app/event/clicked/actions"
	"example.com/app/event/clicked/empty"
)

// Reopen isn't listed.
type Reopen struct{ actions.Approve }

// Options are those of the package empty.
func Options(routes laravel.Routes) laravel.Options { return empty.Options(routes) }

// Elements are the buttons.
func Elements() []slack.Element {
	return []slack.Element{
		slack.Button{Label: "Reopen", Action: Reopen{}}, // want `^a click on this button or menu does nothing, since no list of the application has above\.Reopen$`
	}
}
