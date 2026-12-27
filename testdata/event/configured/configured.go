// Package configured gives an application the Slack actions of package actions. The oracle
// clicks a button of each action in Listed and Package.
package configured

import (
	"go.laravel.com"
	"go.laravel.com/slack"

	"example.com/app/event/configured/actions"
)

// Options lists actions.
func Options(routes laravel.Routes) laravel.Options {
	return laravel.Options{
		Routes:   routes,
		Packages: []laravel.Package{Package{}},
		SlackActions: []slack.Action{
			actions.Refund{},    // want `^actions\.Refund runs with the default options, since its JobOptions method has a pointer receiver and the action is a value: give the method a value receiver$`
			(actions.Close{}),   // want `^actions\.Close runs with the default options, since its JobOptions method has a pointer receiver and the action is a value: give the JobOptions method of actions\.Refund a value receiver$`
			actions.Reopen{},    // want `^actions\.Reopen runs with the default options, since its JobOptions method has a pointer receiver and the action is a value: declare it as JobOptions\(\) queue\.Options, with a value receiver$`
			actions.Snooze{},    // want `^actions\.Snooze runs with the default options, since its JobOptions method has the wrong signature: declare it as JobOptions\(\) queue\.Options$`
			&actions.Escalate{}, // want `^actions\.Escalate runs with the default options, since its JobOptions method has the wrong signature: declare it as JobOptions\(\) queue\.Options$`
			&actions.Merge{},
			actions.Plain{},
			actions.Styled{},
		},
	}
}

// Package is a package of the application.
type Package struct{}

// Register lists the package's actions.
func (Package) Register(app *laravel.Registrar) error {
	app.SlackActions(actions.All...) // want `^actions\.Assign runs with the default options, since its JobOptions method has a pointer receiver and the action is a value: give the method a value receiver$`
	app.SlackActions(actions.Used...)

	return nil
}

// unknown lists an action whose type isn't known, and what a function returns.
func unknown(app *laravel.Registrar, action slack.Action, list func() []slack.Action) {
	app.SlackActions(action)
	app.SlackActions(list()...)
}

// corrected lists actions after other code took the mistakes out.
func corrected(app *laravel.Registrar) {
	actions.Correct()
	actions.Replaced = []slack.Action{&actions.Assign{}}
	app.SlackActions(actions.Swapped...)
	app.SlackActions(actions.Replaced...)
}

var _, _ = unknown, corrected
