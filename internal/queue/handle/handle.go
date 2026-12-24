// Package handle reports the values that are dispatched as jobs, and that the
// queue can't run, since their type has no method Handle(ctx context.Context)
// error, such as a value whose Handle has a pointer receiver.
package handle

import (
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/mpyw/laravel-go-lint/internal/model/schema"
	"github.com/mpyw/laravel-go-lint/internal/queue/dispatch"
	"github.com/mpyw/laravel-go-lint/internal/queue/jobtype"
)

// Run reports each dispatch of a value without a Handle method. The framework
// has two messages, and which one it gives depends on laravel.Options.Jobs. A
// type that isn't in it fails each dispatch, with words that say to add the type
// (definitionOf, queue/queue.go:649). When it is there, laravel.New fails (define,
// queue/job.go:334), or each dispatch does when the type is a callback
// (encode, queue/queue.go:606). A report says what is true of all three.
func Run(pass *analysis.Pass, jobs []dispatch.Job) {
	for _, job := range jobs {
		if !job.Dispatched || jobtype.IsJob(job.Type) {
			continue
		}
		if words := schema.TypeWords("every dispatch of %s fails, since "+reason(job.Type), job.Type); words != "" {
			pass.ReportRangef(job.At, "%s", words)
		}
	}
}

// callbacks are the methods of a callback, with the Signatures that the framework
// takes (queue/job.go:321).
var callbacks = map[string][]string{
	"Then":    {"(context.Context) error", "(context.Context, *go.laravel.com/queue.Batch) error"},
	"Catch":   {"(context.Context, error) error", "(context.Context, *go.laravel.com/queue.Batch, error) error"},
	"Finally": {"(context.Context) error", "(context.Context, *go.laravel.com/queue.Batch) error"},
}

// reason says why the framework can't run a value of type t, and the fix.
func reason(t types.Type) string {
	switch {
	case jobtype.Signature(t, jobtype.Handle) != "":
		return "its Handle method has the wrong signature: it takes (ctx context.Context) and returns an error"
	case jobtype.PointerSignature(t, jobtype.Handle) == jobtype.HandleSignature:
		return "its Handle method has a pointer receiver and the job is a value: give the method a value receiver, or list and dispatch a pointer"
	case isCallback(t):
		return "it is a callback, not a job: give it to a batch's Then, Catch, or Finally, or a chain's Catch"
	}
	if _, ok := types.Unalias(t).(*types.Slice); ok {
		return "a slice isn't a job: dispatch each job in it"
	}

	return "it isn't a job: give it a method Handle(ctx context.Context) error"
}

func isCallback(t types.Type) bool {
	for name, signatures := range callbacks {
		for _, signature := range signatures {
			if jobtype.Signature(t, name) == signature {
				return true
			}
		}
	}

	return false
}
