// Package listing lists the jobs that the package sender dispatches, as the package of
// an application does.
package listing

import (
	"slices"

	"go.laravel.com"

	"example.com/app/queue/unknown/sender"
)

// Options has two lists of the application's jobs.
func Options() laravel.Options {
	known := laravel.Options{Jobs: sender.All}            // want `^\*sender\.Digest isn't a job the application knows: add \*sender\.Digest\{\} to laravel\.Options\.Jobs, in the dispatch at example\.com/app/queue/unknown/sender/sender\.go:40, and at example\.com/app/queue/unknown/sender/sender\.go:41$`
	more := laravel.Options{Jobs: []any{&sender.Alert{}}} // want `^sender\.Alert isn't a job the application knows: add sender\.Alert\{\} to laravel\.Options\.Jobs, in the dispatch at example\.com/app/queue/unknown/sender/sender\.go:42$`

	return laravel.Options{Jobs: slices.Concat(known.Jobs, more.Jobs)}
}

// Others are two applications, each of which knows one form.
var Others = []laravel.Options{{Jobs: []any{sender.Mixed{}, sender.Shared{}}}, {Jobs: []any{&sender.Mixed{}}}}
