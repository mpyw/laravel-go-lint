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
	known := laravel.Options{Jobs: sender.All}            // want `\*sender\.Digest isn't a job the application knows: add \*sender\.Digest\{\} to laravel\.Options\.Jobs(?<hint> \(the list has sender\.Digest\{\}, and can't have both: dispatch that at example\.com/app/queue/unknown/sender/sender\.go:44 and example\.com/app/queue/unknown/sender/sender\.go:45\))$`
	more := laravel.Options{Jobs: []any{&sender.Alert{}}} // want `sender\.Alert isn't a job the application knows: add sender\.Alert\{\} to laravel\.Options\.Jobs(?<hint> \(the list has &sender\.Alert\{\}, and can't have both: dispatch that at example\.com/app/queue/unknown/sender/sender\.go:46\))$`
	often := laravel.Options{Jobs: []any{sender.Often{}}} // want `\*sender\.Often isn't a job the application knows: add \*sender\.Often\{\} to laravel\.Options\.Jobs(?<hint> \(the list has sender\.Often\{\}, and can't have both: dispatch that at example\.com/app/queue/unknown/sender/sender\.go:48, example\.com/app/queue/unknown/sender/sender\.go:49, example\.com/app/queue/unknown/sender/sender\.go:50 and 2 more\))$`

	return laravel.Options{Jobs: slices.Concat(known.Jobs, more.Jobs, often.Jobs)}
}

// Others are two applications, each of which knows one form.
var Others = []laravel.Options{{Jobs: []any{sender.Mixed{}, sender.Shared{}}}, {Jobs: []any{&sender.Mixed{}}}}
