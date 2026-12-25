// Package changed lists a variable that its package changes.
package changed

import (
	"go.laravel.com"

	"example.com/app/event/clicked/actions"
	_ "example.com/app/event/clicked/billing"
)

// Options lists actions.Changed.
func Options() laravel.Options { return laravel.Options{SlackActions: actions.Changed} }
