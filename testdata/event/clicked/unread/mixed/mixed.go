// Package mixed lists an action whose type isn't known.
package mixed

import (
	"go.laravel.com"

	"example.com/app/event/clicked/actions"
	_ "example.com/app/event/clicked/billing"
)

// Options lists actions.Mixed.
func Options() laravel.Options { return laravel.Options{SlackActions: actions.Mixed} }
