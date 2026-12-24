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
func Run(pass *analysis.Pass, jobs []dispatch.Value) {
	for _, job := range jobs {
		if job.How == dispatch.Listed || jobtype.IsJob(job.Type) {
			continue
		}
		if words := schema.TypeWords("every dispatch of %s fails, since ", job.Type); words != "" {
			pass.ReportRangef(job.At, "%s", words+reason(pass, job))
		}
	}
}

// Callbacks are the methods of a callback, with the Signatures that the framework
// takes (queue/job.go:321).
var Callbacks = map[string][]string{
	"Then":    {"(context.Context) error", "(context.Context, *go.laravel.com/queue.Batch) error"},
	"Catch":   {"(context.Context, error) error", "(context.Context, *go.laravel.com/queue.Batch, error) error"},
	"Finally": {"(context.Context) error", "(context.Context, *go.laravel.com/queue.Batch) error"},
}

// reason says why the framework can't run job, and the fix.
func reason(pass *analysis.Pass, job dispatch.Value) string {
	t := job.Type
	_, unnamed := types.Unalias(t).(*types.Slice)
	source := jobtype.Source(jobtype.Handle, jobtype.HandleSignature)
	declare := func() string { return jobtype.Fix(pass, t, jobtype.Handle, source, "it", "declare %s as "+source) }
	switch {
	case jobtype.IsWorkflow(t):
		return "its Handle method is a workflow's: " + jobtype.Or("start it with workflow.Start", declare())
	case jobtype.Signature(t, jobtype.Handle) != "":
		return jobtype.Because("its Handle method has another signature than the queue's", declare())
	case jobtype.PointerSignature(t, jobtype.Handle) == jobtype.HandleSignature:
		return jobtype.Because("its Handle method has a pointer receiver and the job is a value", job.Fix(pass, jobtype.Handle, source, "list and dispatch a pointer"))
	case IsCallback(t):
		return "it is a callback, not a job: give it to a batch's Then, Catch, or Finally, or a chain's Catch"
	case !unnamed && !holdsJobs(t):
		return "it isn't a job: give it a method Handle(ctx context.Context) error"
	case job.How == dispatch.Several:
		return "the queue takes a slice as the jobs in it only when its type has no name: convert it to " + types.TypeString(t.Underlying(), (*types.Package).Name)
	}

	return "a slice isn't a job: dispatch each job in it"
}

// holdsJobs reports whether t is a slice of jobs, or of values that may be jobs.
func holdsJobs(t types.Type) bool {
	slice, ok := t.Underlying().(*types.Slice)

	return ok && (types.IsInterface(slice.Elem()) || jobtype.IsJob(slice.Elem()))
}

// IsCallback reports whether t has a method that the queue calls when the jobs of a
// batch or a chain end.
func IsCallback(t types.Type) bool {
	for name, signatures := range Callbacks {
		for _, signature := range signatures {
			if jobtype.Signature(t, name) == signature {
				return true
			}
		}
	}

	return false
}
