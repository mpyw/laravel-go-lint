// Package optional reports the optional methods of a job, such as JobOptions, that
// the queue never calls, since they have a pointer receiver and the job is a
// value. The framework says nothing.
package optional

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/model/schema"
	"github.com/mpyw/laravel-go-lint/internal/queue/dispatch"
	"github.com/mpyw/laravel-go-lint/internal/queue/jobtype"
)

// A method is an optional method of a job.
type method struct {
	name string
	// signature is the one that the framework takes, as jobtype.Signature writes
	// it.
	signature string
	// without is what the framework does without the method.
	without string
	// needs is another method, which the job must have for this one to do
	// anything.
	needs string
}

const options = "JobOptions"

// methods are the optional methods, which define looks up in the job's type, or
// in its value (queue/job.go:264), and encode in its value (queue/queue.go:601).
// The ID methods matter only to a job whose options make it unique or
// debounced.
var methods = []method{
	{options, "() go.laravel.com/queue.Options", "the job gets the default options, such as a single try", ""},
	{"Middleware", "() []go.laravel.com/queue.Middleware", "the job runs without its middleware", ""},
	{"Failed", "(context.Context, error) error", "the job fails without it", ""},
	{"JobName", "() string", "the job is stored under the name of its type", ""},
	{"UniqueID", "() string", "a unique job has one lock for all its values", options},
	{"DebounceID", "() string", "a debounced job gives way to the next one with any values", options},
}

// Run reports each method that the queue never calls on one of jobs, once: at the
// first of the values of that type. A value that isn't a job itself fails, and
// package handle reports it when it is dispatched.
func Run(pass *analysis.Pass, jobs []dispatch.Job) {
	var seen typeutil.Map
	for _, job := range jobs {
		if !jobtype.IsJob(job.Type) || seen.Set(job.Type, true) != nil {
			continue
		}
		for _, m := range methods {
			if jobtype.PointerSignature(job.Type, m.name) != m.signature || m.needs != "" && jobtype.Signature(job.Type, m.needs) == "" {
				continue
			}
			words := schema.TypeWords("the queue never calls the %s method of %s, since it has a pointer receiver and the job is a value, so %s: give the method a value receiver, or list and dispatch a pointer", m.name, job.Type, m.without)
			if words != "" {
				pass.ReportRangef(job.At, "%s", words)
			}
		}
	}
}
