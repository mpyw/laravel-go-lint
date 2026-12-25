// Package slackaction defines an analyzer of the actions that the buttons and menus of a
// Slack message run. It reports one that the application doesn't list, so that a click
// on it does nothing.
package slackaction

import (
	"golang.org/x/tools/go/analysis"

	"github.com/mpyw/laravel-go-lint/internal/event/action"
)

// Analyzer reports the Slack actions that a click never runs.
var Analyzer = &analysis.Analyzer{
	Name:     "slackaction",
	Doc:      "report a button or a menu of a Slack message whose action isn't in laravel.Options.SlackActions, so that a click on it does nothing",
	URL:      "https://mpyw.github.io/laravel-go-lint/events/#slackaction",
	Requires: []*analysis.Analyzer{action.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		action.Run(pass)

		return nil, nil
	},
}
