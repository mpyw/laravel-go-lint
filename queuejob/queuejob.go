// Package queuejob defines an analyzer that reports the values given to
// go.laravel.com/queue as jobs whose methods it can't find. A value has no method
// with a pointer receiver, so a dispatch of one whose Handle has such a receiver
// fails, and an optional method, such as JobOptions, is never called. A listed job
// that the framework refuses stops the boot.
package queuejob

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/queue/boot"
	"github.com/mpyw/laravel-go-lint/internal/queue/dispatch"
	"github.com/mpyw/laravel-go-lint/internal/queue/handle"
	"github.com/mpyw/laravel-go-lint/internal/queue/optional"
)

// Analyzer reports jobs that the queue can't run, listed jobs that stop the boot, and
// methods of a job that the queue never calls.
var Analyzer = &analysis.Analyzer{
	Name:     "queuejob",
	Doc:      "report jobs that fail each time they are dispatched, since their type has no method Handle(ctx context.Context) error, as a value whose Handle has a pointer receiver, listed jobs that stop the boot, as one whose Failed method has another signature than the framework's, and optional methods of a job, such as JobOptions, that the queue never calls for the same reason",
	URL:      "https://mpyw.github.io/laravel-go-lint/queues/#queuejob",
	Requires: []*analysis.Analyzer{inspect.Analyzer, boot.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		jobs := dispatch.Jobs(pass)
		handle.Run(pass, jobs)
		boot.Jobs(pass, jobs)
		optional.Jobs(pass, jobs)

		return nil, nil
	},
}
