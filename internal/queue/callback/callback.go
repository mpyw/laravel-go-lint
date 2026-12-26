// Package callback reports the callbacks of a chain or a batch without the method that
// their place calls, such as a job given to a chain's Catch. A chain says nothing and
// never runs the callback, and a batch fails each dispatch. When only the pointer of the
// callback has the method, or it has another signature, a dispatch of either fails. Line numbers are those of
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
// that has no such method in any form, and is no job and no callback, has no report here.
func Run(pass *analysis.Pass, callbacks []dispatch.Value) {
	for _, value := range callbacks {
		owner, method, _ := strings.Cut(strings.TrimPrefix(value.Taker, "(*go.laravel.com/queue."), ").")
		signature := jobtype.Signature(value.Type, method)
		if slices.Contains(handle.Callbacks[method], signature) {
			continue
		}
		pointer := jobtype.PointerSignature(value.Type, method)
		job := jobtype.IsJob(value.Type)
		words := ""
		switch {
		case signature != "" || pointer != "":
			// The boot stops for the type, or the application doesn't know it.
			words = begin("every dispatch with the callback %s fails, since ", value.Type, refused(pass, value, method, signature, pointer, job))
		case !job && !handle.IsCallback(value.Type):
			continue
		case owner == "Chain":
			words = begin("the chain never runs %s when a job fails, since ", value.Type, missing(pass, value, method, job))
		default:
			why := missing(pass, value, method, job)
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

// apart is the fix for a job, which can't have method beside its Handle: that would stop
// the boot (queue/job.go:370).
func apart(method, source string) string {
	return "give " + method + " a type of its own, with the method " + source
}

// missing says why the framework finds no method on value, which has none in any form, with
// the fix. A type of a function can't declare one, and a generic one isn't the type that
// the call names.
func missing(pass *analysis.Pass, value dispatch.Value, method string, job bool) string {
	source := jobtype.Source(method, handle.Callbacks[method][0])
	if job {
		return jobtype.Because("it is a job, not a callback", apart(method, source))
	}
	fix := ""
	if t := declared(value.Type); hint.Editable(pass, t) && jobtype.Name(t) != "" {
		fix = "declare " + source + " on " + jobtype.Text(t)
	}

	return jobtype.Because(none+method+" method", fix)
}

// refused says why the framework refuses the method of value, with the fix. The signature
// is the method's Signature, or "" when only the pointer has it, whose Signature is pointer.
func refused(pass *analysis.Pass, value dispatch.Value, method, signature, pointer string, job bool) string {
	cause := jobtype.PointerReceiver(method, "callback")
	if signature != "" {
		cause = jobtype.WrongSignature(method)
	}
	allowed := handle.Callbacks[method]
	source := jobtype.Source(method, allowed[0])
	if strings.Contains(signature+pointer, "go.laravel.com/queue.Batch") {
		source = jobtype.Source(method, allowed[1])
	}
	fix := ""
	switch {
	case job:
		fix = apart(method, source)
	case signature != "":
		fix = jobtype.Fix(pass, value.Type, method, source, "it", "declare %s as "+source)
	case slices.Contains(allowed, pointer):
		fix = value.Fix(pass, method, source, "list and give a pointer")
	default:
		// A value receiver alone would leave the signature.
		fix = jobtype.Fix(pass, value.Type, method, source, "it", "declare %s as "+source+", with a value receiver")
	}

	return jobtype.Because(cause, fix)
}

// declared is t, or what it points to.
func declared(t types.Type) types.Type {
	if pointer, ok := types.Unalias(t).(*types.Pointer); ok {
		return pointer.Elem()
	}

	return t
}
