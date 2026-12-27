// Package queuejob defines an analyzer that reports the values given to
// go.laravel.com/queue as jobs whose methods it can't find. A value has no method with a
// pointer receiver, so a dispatch of one whose Handle has such a receiver fails, and so
// does one of a job whose optional method, such as JobOptions, has a pointer receiver or
// another signature. A listed job that the framework refuses stops the boot, and one that
// is listed as a value isn't known when it is dispatched as a pointer. A job that
// releases itself and has a single try never runs again, and never reads the Backoff of
// its options. A callback without the method that its place calls, such as the Catch of a
// chain, never runs. A chain or a batch in a place that takes none, such as a chain that
// a running job adds to its batch, fails that job after its work is done. A debounced job
// about one record without a DebounceID drops the dispatches for other records, and a job
// reads no user, and no scope of a token, from its context.
package queuejob

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/queue/boot"
	"github.com/mpyw/laravel-go-lint/internal/queue/callback"
	"github.com/mpyw/laravel-go-lint/internal/queue/debounce"
	"github.com/mpyw/laravel-go-lint/internal/queue/dispatch"
	"github.com/mpyw/laravel-go-lint/internal/queue/handle"
	"github.com/mpyw/laravel-go-lint/internal/queue/known"
	"github.com/mpyw/laravel-go-lint/internal/queue/nested"
	"github.com/mpyw/laravel-go-lint/internal/queue/optional"
	"github.com/mpyw/laravel-go-lint/internal/queue/release"
	"github.com/mpyw/laravel-go-lint/internal/queue/unread"
	"github.com/mpyw/laravel-go-lint/internal/queue/userless"
)

// Analyzer reports jobs that the queue can't run or doesn't know, listed jobs that stop
// the boot, methods of a job that the queue refuses, and releases after which it
// never runs the job again. It reports debounced jobs that remove each other, and
// reads of a user, or of a scope, that a job doesn't have.
var Analyzer = &analysis.Analyzer{
	Name:     "queuejob",
	Doc:      "report jobs that fail each time they are dispatched, since their type has no method Handle(ctx context.Context) error, as a value whose Handle has a pointer receiver, listed jobs that stop the boot, as one whose Failed method has a pointer receiver or another signature than the framework's, jobs that are dispatched as a pointer and listed as a value, or the other way round, which the application doesn't know, jobs that fail each dispatch since an optional method, such as JobOptions, has a pointer receiver or another signature than the framework's, callbacks of a chain or a batch without the method that their place calls, as a job given to a chain's Catch, which never runs, chains and batches where the queue takes none, as a chain that a running job adds to its batch, which fails the job after its work is done, and jobs that ask to run again with queue.Release and never do, since their options allow a single try, debounced jobs about one record without a DebounceID, whose dispatches remove each other, and auth.ID and ai.OwnerFromContext of a job's own context, which has no user, and auth.TokenCan of it, which is false for every scope",
	URL:      "https://mpyw.github.io/laravel-go-lint/latest/queues/#queuejob",
	Requires: []*analysis.Analyzer{inspect.Analyzer, boot.Analyzer, known.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		jobs := known.Forms(pass, dispatch.Jobs(pass))
		handle.Run(pass, jobs)
		boot.Jobs(pass, jobs)
		nested.Run(pass)
		callback.Run(pass, known.Forms(pass, known.Apart(pass, dispatch.Callbacks(pass))))
		unread.Run(pass, release.Run(pass, append(jobs, dispatch.Variables(pass)...)))
		optional.Jobs(pass, known.Jobs(pass, jobs))
		debounce.Run(pass)
		userless.Run(pass, append(jobs, dispatch.Variables(pass)...))

		return nil, nil
	},
}
