// Package base holds what the commands of the packages ignored and misdeclared embed from
// another package.
package base

import (
	"context"

	"go.laravel.com/console"
)

// A Runs is what makes a type a command.
type Runs struct{}

// Name names the command.
func (Runs) Name() string { return "case:run" }

// Description describes the command.
func (Runs) Description() string { return "Run the case" }

// Run does nothing.
func (Runs) Run(context.Context, *console.Console) error { return nil }

// A Listed lists its arguments, and uses the list itself.
type Listed struct{}

// Arguments names the arguments.
func (Listed) Arguments() []string { return []string{"team"} }

// Usage shows the arguments.
func (l Listed) Usage() string { return l.Arguments()[0] }

// A Ticking asks for ticks.
type Ticking struct{}

// WithTicks asks for the application's ticks.
func (Ticking) WithTicks() bool { return true }

// A Working is listed as a value, and has a method with a pointer receiver.
type Working struct{}

// LongRunning says that the command runs until it is stopped.
func (*Working) LongRunning() bool { return true }
