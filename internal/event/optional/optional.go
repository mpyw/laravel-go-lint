// Package optional reports the optional methods of an event that the framework doesn't
// take for its own: those with another signature, and those of a value that have a
// pointer receiver. A broadcaster refuses an event with such a BroadcastWith, or another of
// its methods, in the framework's words. It says nothing of BroadcastOn, of AtDispatch, and
// of the ShouldQueue method of a queued listener's job, and does what it does without the
// method.
package optional

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/event/given"
	"github.com/mpyw/laravel-go-lint/internal/model/schema"
	"github.com/mpyw/laravel-go-lint/internal/queue/jobtype"
	"github.com/mpyw/laravel-go-lint/internal/typename"
)

// A method is an optional method, none of which takes a parameter.
type method struct {
	name string
	// results are the types that it returns, as jobtype.Signature writes them.
	results string
	// without is what the framework does without the method, with %s for the event, or for
	// the job of a listener. It is "" for one whose event the framework refuses.
	without string
	// mistaken reports whether a method of this name, with another signature, is one
	// that was meant for the framework, and not for a purpose of its own. It is nil for
	// one whose event the framework refuses, whatever the method is for.
	mistaken func(sig *types.Signature) bool
}

const channel = "go.laravel.com/broadcast.Channel"

// broadcasts makes an event one that is broadcast (broadcast/broadcast.go:178).
var broadcasts = method{"BroadcastOn", "[]" + channel, "%s is never broadcast by a dispatch", func(sig *types.Signature) bool {
	return returns(sig, func(t types.Type) bool { return strings.HasSuffix(typename.Of(t), channel) })
}}

// atDispatch is read when an event is dispatched (event/event.go:297). Its name could
// be that of a time too, so another signature is a mistake only when it gives a bool,
// or takes and gives nothing.
var atDispatch = method{"AtDispatch", "bool", "in a transaction, the listeners of %s wait for the commit", func(sig *types.Signature) bool {
	return sig.Params().Len()+sig.Results().Len() == 0 || returns(sig, func(t types.Type) bool {
		basic, ok := t.Underlying().(*types.Basic)

		return ok && basic.Info() == types.IsBoolean
	})
}}

// shouldQueue is read from the job of a queued listener (laravel/listen.go:153).
var shouldQueue = method{"ShouldQueue", "bool", "%s is queued for every event", func(*types.Signature) bool { return true }}

// checked are the methods that a broadcaster checks before it broadcasts an event, in its
// order (optionalBroadcastMethods, broadcast/broadcast.go:364).
var checked = []method{
	{name: "BroadcastAs", results: "string"},
	{name: "BroadcastVia", results: "string"},
	{name: "BroadcastWith", results: "any"},
	{name: "BroadcastProps", results: "any"},
	{name: "BroadcastWhen", results: "bool"},
	{name: "BroadcastNow", results: "bool"},
	{name: "BroadcastQueue", results: "string, string"},
}

func returns(sig *types.Signature, is func(types.Type) bool) bool {
	for v := range sig.Results().Variables() {
		if is(v.Type()) {
			return true
		}
	}

	return false
}

// signature is that of m as jobtype.Signature writes it.
func (m method) signature() string { return "() " + m.results }

// source is m as an application declares it, without its receiver.
func (m method) source() string {
	results := strings.ReplaceAll(m.results, "go.laravel.com/", "")
	if strings.Contains(results, ",") {
		results = "(" + results + ")"
	}

	return m.name + "() " + results
}

// words are those of a report on m of t, with the cause, and with what jobtype.Fix makes of
// it and change.
func (m method) words(pass *analysis.Pass, t types.Type, cause, it, change string) string {
	return jobtype.Because(
		fmt.Sprintf(m.without, given.Name(t))+", since "+cause,
		jobtype.Fix(pass, t, m.name, m.source(), it, change),
	)
}

// Run reports each optional method that isn't the framework's, at the first event of its
// type that the package dispatches or broadcasts, or at the first listener.
func Run(pass *analysis.Pass, events []given.Event, listeners []given.Listener) {
	var read typeutil.Map
	// first reports whether m of t wasn't read yet. What is wrong with it is the same
	// wherever a value of type t is.
	first := func(t types.Type, m method) bool {
		names, ok := read.At(t).(map[string]bool)
		if !ok {
			names = map[string]bool{}
			read.Set(t, names)
		}
		seen := names[m.name]
		names[m.name] = true

		return !seen
	}
	for _, e := range events {
		for _, m := range checked {
			if isBroadcast(e.Type) && first(e.Type, m) {
				if words := m.refusal(e.Type); words != "" {
					pass.ReportRangef(e.At, "%s", words)
				}
			}
		}
		for _, m := range []method{broadcasts, atDispatch} {
			if e.Dispatched && first(e.Type, m) {
				reportReceiver(pass, e.Type, m, "event", e.At)
				reportSignature(pass, e.Type, m, e.At)
			}
		}
	}
	for _, l := range listeners {
		if l.Job != nil && first(l.Job, shouldQueue) {
			reportReceiver(pass, l.Job, shouldQueue, "job", l.At)
			reportSignature(pass, l.Job, shouldQueue, l.At)
		}
	}
}

// isBroadcast reports whether the framework broadcasts the events of type t.
func isBroadcast(t types.Type) bool {
	return jobtype.Signature(t, broadcasts.name) == broadcasts.signature()
}

// refusal is the error of a broadcaster for m of an event of type t, without its prefix
// (checkEventMethods, broadcast/broadcast.go:382), or "" when it has none, or when a type
// in it has a text that isn't known. A purpose that the package has for the method changes
// nothing.
func (m method) refusal(t types.Type) string {
	switch jobtype.PointerSignature(t, m.name) {
	case "":
	case m.signature():
		return schema.TypeWords("the "+m.name+" method of %s has a pointer receiver, so Laravel would ignore it: use a value receiver, or dispatch a *%s instead", t, t)
	default:
		t = types.NewPointer(t)
	}
	if signature := jobtype.Signature(t, m.name); signature == "" || signature == m.signature() {
		return ""
	}

	return schema.TypeWords("the "+m.name+" method of %s has signature %s, so Laravel would ignore it: declare it as "+m.source(), t, expression(t, m.name))
}

// expression is the type of the method expression of the method called name of t, which
// reflect gives as the method's: a function that takes the receiver first.
func expression(t types.Type, name string) types.Type {
	sig := jobtype.Method(t, name).Signature()
	params := []*types.Var{types.NewParam(token.NoPos, nil, "", t)}
	for param := range sig.Params().Variables() {
		params = append(params, param)
	}

	return types.NewSignatureType(nil, nil, nil, types.NewTuple(params...), sig.Results(), sig.Variadic())
}

// reportReceiver reports m of t at at when a value of type t lacks it, since it has a
// pointer receiver. The what says what the value is.
func reportReceiver(pass *analysis.Pass, t types.Type, m method, what string, at ast.Node) {
	if jobtype.PointerSignature(t, m.name) == m.signature() {
		pass.ReportRangef(at, "%s", m.words(pass, t, jobtype.PointerReceiver(m.name, what), "the method", "give %s a value receiver"))
	}
}

// reportSignature reports m of t at at when it has another signature than the
// framework asks for, by mistake. One that the package calls itself has a purpose of
// its own.
func reportSignature(pass *analysis.Pass, t types.Type, m method, at ast.Node) {
	fn := jobtype.Method(jobtype.Addressed(t), m.name)
	if fn == nil || jobtype.Signature(jobtype.Addressed(t), m.name) == m.signature() || !m.mistaken(fn.Signature()) || jobtype.Called(pass, fn.Origin()) {
		return
	}
	if pointer, ok := types.Unalias(t).(*types.Pointer); ok {
		t = pointer.Elem()
	}
	pass.ReportRangef(at, "%s", m.words(pass, t, jobtype.WrongSignature(m.name), "it", "declare %s as "+m.source()))
}
