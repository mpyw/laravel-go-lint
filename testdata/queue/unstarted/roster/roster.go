// Package roster lists the workflow that the package starter starts.
package roster

import (
	"go.laravel.com"

	"example.com/app/queue/unstarted/starter"
)

// Options has the application's workflows.
func Options() laravel.Options {
	return laravel.Options{Workflows: []any{starter.Trial{}}} // want `\*starter\.Trial isn't a workflow the application knows: add \*starter\.Trial\{\} to laravel\.Options\.Workflows(?<hint> \(the list has starter\.Trial\{\}, and can't have both: start that at example\.com/app/queue/unstarted/starter/starter\.go:18\))$`
}
