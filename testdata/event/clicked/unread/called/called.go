// Package called lists what a function returns.
package called

import (
	"go.laravel.com"
	"go.laravel.com/slack"

	"example.com/app/event/clicked/actions"
	_ "example.com/app/event/clicked/billing"
)

func list() []slack.Action { return []slack.Action{actions.Refund{}} }

// Options lists them.
func Options() laravel.Options { return laravel.Options{SlackActions: list()} }
