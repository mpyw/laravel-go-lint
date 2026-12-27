// Package callback reports the callbacks of a chain or a batch without the method that
// their place calls, such as a job given to a chain's Catch. A chain says nothing and
// never runs the callback, and a batch fails each dispatch. When only the pointer of the
// callback has the method, a dispatch of either fails. Line numbers are those of
// go.laravel.com v0.6.0.
package callback

import (
	"go/types"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/mpyw/laravel-go-lint/internal/hint"
	"github.com/mpyw/laravel-go-lint/internal/model/schema"
	"github.com/mpyw/laravel-go-lint/internal/queue/dispatch"
	"github.com/mpyw/laravel-go-lint/internal/queue/handle"
	"github.com/mpyw/laravel-go-lint/internal/queue/jobtype"
)

// Run reports each of callbacks whose type lacks the method that its place calls. A
// batch looks it up when it is dispatched (build, queue/batch.go:257). A chain doesn't,
// and calls nothing when a job fails (callbackMethod.call, queue/job.go:390). A value
// that is no job and no callback stops the boot, or isn't known, so it has no report here.
func Run(pass *analysis.Pass, callbacks []dispatch.Value) {
	for _, value := range callbacks {
		owner, method, _ := strings.Cut(strings.TrimPrefix(value.Taker, "(*go.laravel.com/queue."), ").")
		job := jobtype.IsJob(value.Type)
		if !job && !handle.IsCallback(value.Type) || jobtype.Signature(value.Type, method) != "" {
			continue
		}
		pointer := jobtype.PointerSignature(value.Type, method)
		why, known := missing(pass, value, method, pointer, job)
		if !known {
			continue
		}
		words := ""
		switch {
		case pointer != "":
			// The boot stops for the type, or the application doesn't know it.
			words = begin("every dispatch with the callback %s fails, since ", value.Type, why)
		case owner == "Chain":
			words = begin("the chain never runs %s when a job fails, since ", value.Type, why)
		default:
			if strings.HasPrefix(why, none) {
				// The framework's words say so.
				why = ""
			}
			words = hint.Add(schema.TypeWords("the batch's "+method+" callback %s has no "+method+" method", value.Type), why)
		}
		if words != "" {
			pass.ReportRangef(value.At, "%s", words)
		}
	}
}

// begin is format, which names t, and then why, or "" when the text of t isn't known.
func begin(format string, t types.Type, why string) string {
	words := schema.TypeWords(format, t)
	if words == "" {
		return ""
	}

	return words + why
}

const none = "it has no "

// missing says why the framework finds no method on value, with the fix. A job can't have
// one beside its Handle, which would stop the boot (queue/job.go:370), so it needs a type
// beside it. A type of a function can't declare one, and a generic one isn't the type that
// the call names. The pointer is the Signature of the method that only a pointer has, or "".
// With another signature than the framework's, it is two mistakes, and not known.
func missing(pass *analysis.Pass, value dispatch.Value, method, pointer string, job bool) (why string, known bool) {
	signatures := handle.Callbacks[method]
	source := jobtype.Source(method, signatures[0])
	switch {
	case job && pointer != "":
		return jobtype.PointerReceiver(method, "callback") + ": give " + method + " a type of its own, with the method " + source, true
	case job:
		return "it is a job, not a callback: give " + method + " a type of its own, with the method " + source, true
	case pointer == "":
		fix := ""
		if t := declared(value.Type); hint.Editable(pass, t) && jobtype.Name(t) != "" {
			fix = "declare " + source + " on " + jobtype.Text(t)
		}

		return jobtype.Because(none+method+" method", fix), true
	case slices.Contains(signatures, pointer):
		return jobtype.Because(jobtype.PointerReceiver(method, "callback"), value.Fix(pass, method, source, "list and give a pointer")), true
	}

	return "", false
}

// declared is t, or what it points to.
func declared(t types.Type) types.Type {
	if pointer, ok := types.Unalias(t).(*types.Pointer); ok {
		return pointer.Elem()
	}

	return t
}
