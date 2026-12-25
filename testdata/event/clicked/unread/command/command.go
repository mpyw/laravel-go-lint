// Package command has the options of a command, which answers no click.
package command

import (
	"go.laravel.com"

	"example.com/app/event/clicked/billing"
)

// Options has no routes.
func Options() laravel.Options {
	return laravel.Options{Packages: []laravel.Package{billing.Package{}}}
}
