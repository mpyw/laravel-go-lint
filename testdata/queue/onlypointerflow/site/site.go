// Package site gives an application the list of the package flows. It has no report on what
// the package onlypointerflow starts, which has one of its own.
package site

import (
	"go.laravel.com"

	_ "example.com/app/queue/onlypointerflow" // It starts the workflows.
	"example.com/app/queue/onlypointerflow/flows"
)

// Options are those of the application.
func Options() laravel.Options { return laravel.Options{Workflows: flows.All} }
