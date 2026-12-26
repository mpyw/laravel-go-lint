// Package commands holds the console commands and the schedule.
package commands

import (
	"context"

	"go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/schedule"
)

// All lists the commands.
var All = []laravel.Command{&Inspire{}}

// Inspire prints a quote.
type Inspire struct{}

// Name is what the console calls it.
func (*Inspire) Name() string { return "inspire" }

// Description is its help.
func (*Inspire) Description() string { return "Print a quote" }

// Run prints it.
func (*Inspire) Run(_ context.Context, c *console.Console) error {
	c.Info("Simplicity is the ultimate sophistication.")

	return nil
}

// Schedule runs the commands.
func Schedule(_ context.Context, s *schedule.Schedule) { s.Command("inspire").Hourly() }
