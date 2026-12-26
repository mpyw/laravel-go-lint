// Package handle reports the values that are dispatched as jobs, and that the
// queue can't run, since their type has no method Handle(ctx context.Context)
// error, such as a value whose Handle has a pointer receiver.
package handle

import (
	"go/types"
	"slices"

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
	switch {
	case jobtype.IsWorkflow(t):
		return "it is a workflow: start it with workflow.Start"
	case jobtype.Signature(t, jobtype.Handle) != "":
		return jobtype.Because(jobtype.WrongSignature(jobtype.Handle), jobtype.Fix(pass, t, jobtype.Handle, source, "it", "declare %s as "+source))
	case jobtype.PointerSignature(t, jobtype.Handle) == jobtype.HandleSignature:
		return jobtype.Because(jobtype.PointerReceiver(jobtype.Handle, "job"), job.Fix(pass, jobtype.Handle, source, "list and dispatch a pointer"))
	case IsCallback(t):
		return "it is a callback, not a job: give it to " + place(t)
	case !unnamed && !holdsJobs(t):
		return "it isn't a job: give it a method Handle(ctx context.Context) error"
	case job.How == dispatch.Several:
		return "the queue doesn't look into a slice whose type has a name: convert it to " + types.TypeString(t.Underlying(), (*types.Package).Name)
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
func IsCallback(t types.Type) bool { return len(ends(t)) > 0 }

// ends returns the names of those methods of t.
func ends(t types.Type) (names []string) {
	for name, signatures := range Callbacks {
		if slices.Contains(signatures, jobtype.Signature(t, name)) {
			names = append(names, name)
		}
	}

	return names
}

// place is where a program gives the callback t to a batch or a chain.
func place(t types.Type) string {
	names := ends(t)
	switch {
	case len(names) > 1:
		return "a batch's Then, Catch, or Finally, or a chain's Catch"
	case names[0] == "Catch":
		return "the Catch of a batch or a chain"
	}

	return "a batch's " + names[0]
}
