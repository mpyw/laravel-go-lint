// Package slackaction defines an analyzer of the actions that the buttons and menus of a
// Slack message run. It reports one that the application doesn't list, so that a click
// on it does nothing. It also reports an action whose ActionName holds a "#",
// which no click runs, and a listed action whose JobOptions the framework ignores.
package slackaction

import (
	"golang.org/x/tools/go/analysis"

	"github.com/mpyw/laravel-go-lint/internal/event/action"
)

// Analyzer reports the Slack actions that a click never runs, or runs without their options.
var Analyzer = &analysis.Analyzer{
	Name:     "slackaction",
	Doc:      "report a button or a menu of a Slack message whose action isn't in laravel.Options.SlackActions, so that a click on it does nothing, and an ActionName that holds a \"#\", with which no click runs the action, and a listed action that runs with the default options, since its JobOptions method has a pointer receiver or another signature than the framework's",
	URL:      "https://mpyw.github.io/laravel-go-lint/latest/mail/#slackaction",
	Requires: []*analysis.Analyzer{action.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		action.Run(pass)

		return nil, nil
	},
}
