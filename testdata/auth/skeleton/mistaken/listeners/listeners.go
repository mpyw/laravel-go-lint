// Package listeners holds the listeners.
package listeners

import (
	"context"

	"go.laravel.com"

	"example.com/app/auth/skeleton/mistaken/events"
)

// All lists the listeners.
var All = []laravel.Listener{laravel.Listen(HandleExample)}

// HandleExample hears of an example.
func HandleExample(context.Context, events.ExampleEvent) error { return nil }
