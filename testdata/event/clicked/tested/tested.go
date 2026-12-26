// Package tested is imported only by a test of package empty, so it is no part of the
// program. Its list hides no report there, and its button gives none.
package tested

import (
	"go.laravel.com"
	"go.laravel.com/slack"

	"example.com/app/event/clicked/actions"
)

// Register lists Refund.
func Register(app *laravel.Registrar) { app.SlackActions(actions.Refund{}) }

// Old is a button of an action that no list has.
var Old = slack.Button{Label: "Old", Action: actions.Old{ID: 1}}
