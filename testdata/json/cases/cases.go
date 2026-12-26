// Package cases holds what the oracle runs of the fixtures of the JSON area whose
// values the framework stores or sends outside a job.
package cases

import (
	"go.laravel.com/feature"
	"go.laravel.com/web"
)

// A Case is one that the oracle runs in a handler.
type Case struct {
	Run func(r *web.Request) (*web.Response, error)
	// Fails is what the framework says of a case with a report, in a part of its
	// error, or of its panic. It is "" for one without.
	Fails string
	// At is the function that holds the wants, when Run doesn't.
	At any
	// Flags are the features that the application has for the case.
	Flags []feature.Definition
	// Again is whether the case runs in a second request too, which finds what the
	// first one left behind. Start runs before the first.
	Again bool
	Start func()
	// Jobs and Workflows are those that the application has. Queued is whether the queue
	// stores jobs for a worker, and doesn't run them at once.
	Jobs, Workflows []any
	Queued          bool
}
