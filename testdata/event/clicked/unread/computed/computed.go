// Package computed lists an action whose name isn't known.
package computed

import (
	"go.laravel.com"
	"go.laravel.com/slack"

	"example.com/app/event/clicked/actions"
	_ "example.com/app/event/clicked/billing"
)

// Options lists actions.Computed.
func Options() laravel.Options {
	return laravel.Options{SlackActions: []slack.Action{actions.Computed{}}}
}
