// Package billing is a package of an application, with buttons of its own.
package billing

import (
	"go.laravel.com"
	"go.laravel.com/slack"

	"example.com/app/event/clicked/actions"
)

var more = []slack.Action{0: actions.Renamed{}}

// Package lists the package's actions, but for Refund.
type Package struct{}

// Register lists them.
func (Package) Register(app *laravel.Registrar) error {
	app.SlackActions(actions.Approve{}, &actions.Assign{})
	app.SlackActions(more...)

	return nil
}

// Elements are the package's buttons.
var Elements = []slack.Element{
	slack.Button{Label: "Approve", Action: actions.Approve{ID: 1}},
	slack.UsersSelect{Placeholder: "Assign", Action: &actions.Assign{ID: 1}},
	slack.Button{Label: "Old", Action: actions.Old{ID: 1}},
	slack.Button{Label: "Refund", Action: actions.Refund{ID: 1}},
}
