// Package base holds what the commands of package ignored embed from another package.
package base

import "example.com/app/app/ignored/called"

// A Listed lists its arguments.
type Listed struct{}

// Arguments names the arguments.
func (Listed) Arguments() []string {
	called.Note("Arguments")

	return []string{"team"}
}

// A Ticking asks for ticks.
type Ticking struct{}

// WithTicks asks for the application's ticks.
func (Ticking) WithTicks() bool { return true }
