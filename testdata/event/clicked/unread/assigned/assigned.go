// Package assigned adds to the list later.
package assigned

import (
	"go.laravel.com"

	"example.com/app/event/clicked/actions"
	_ "example.com/app/event/clicked/billing"
)

// Options adds to the list.
func Options() laravel.Options {
	options := laravel.Options{SlackActions: actions.All}
	options.SlackActions = append(options.SlackActions, actions.Refund{})

	return options
}
