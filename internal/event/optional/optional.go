// Package optional reports the optional methods of an event, such as BroadcastWith,
// that the framework never calls: it asserts the event to an interface with the
// method, which fails for another signature, and for a value whose method has a
// pointer receiver. The framework says nothing, and does what it does for an event
// without the method. The same goes for the ShouldQueue method of a queued
// listener's job.
package optional

import (
	"fmt"
	"go/ast"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/event/given"
	"github.com/mpyw/laravel-go-lint/internal/hint"
	"github.com/mpyw/laravel-go-lint/internal/json/encode"
	"github.com/mpyw/laravel-go-lint/internal/queue/jobtype"
)

// A method is an optional method, none of which takes a parameter.
type method struct {
	name string
	// results are the types that it returns, as jobtype.Signature writes them.
	results string
	// without is what the framework does without the method.
	without string
	// mistaken reports whether a method of this name, with another signature, is one
	// that was meant for the framework, and not for a purpose of its own.
	mistaken func(sig *types.Signature) bool
}

const channel = "go.laravel.com/broadcast.Channel"

// broadcasts makes an event one that is broadcast (broadcast/broadcast.go:176).
var broadcasts = method{"BroadcastOn", "[]" + channel, "a dispatch doesn't broadcast the event", func(sig *types.Signature) bool {
	return returns(sig, func(t types.Type) bool { return strings.HasSuffix(jobtype.Spell(t), channel) })
}}

// atDispatch is read when an event is dispatched (event/event.go:297). Its name could
// be that of a time too, so another signature is a mistake only when it gives a bool,
// or takes and gives nothing.
var atDispatch = method{"AtDispatch", "bool", "inside a transaction, its listeners wait for the commit", func(sig *types.Signature) bool {
	return sig.Params().Len()+sig.Results().Len() == 0 || returns(sig, func(t types.Type) bool {
		basic, ok := t.Underlying().(*types.Basic)

		return ok && basic.Info() == types.IsBoolean
	})
}}

// shouldQueue is read from the job of a queued listener (laravel/listen.go:153).
var shouldQueue = method{"ShouldQueue", "bool", "the listener queues a job for every event", anySignature}

const payload = "BroadcastWith"

// shaping are the methods of an event that is broadcast (broadcast/broadcast.go:366 to
// :394, and :519). On such an event, their names have no other purpose.
var shaping = []method{
	{payload, "any", "its payload is the event itself, not what the method returns", anySignature},
	{"BroadcastWhen", "bool", "the event is broadcast each time", anySignature},
	{"BroadcastAs", "string", "the event is broadcast under the name of its type", anySignature},
	{"BroadcastVia", "string", "the event doesn't choose its connection", anySignature},
	{"BroadcastNow", "bool", "the broadcast goes through the queue", anySignature},
	{"BroadcastQueue", "string, string", "the event doesn't choose its queue", anySignature},
	{"BroadcastProps", "any", "Inertia's live props get no values from the event", anySignature},
}

func anySignature(*types.Signature) bool { return true }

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

// consequence is what the framework does without m of t. Without BroadcastWith, it
// encodes the event itself, and refuses one that doesn't encode as an object
// (broadcast/broadcast.go:482), so that no subscriber gets it.
func (m method) consequence(t types.Type) string {
	if m.name == payload && encode.Shows(t) {
		return "every subscriber receives the whole event as JSON, not what the method returns"
	}

	return m.without
}

// fix is the end of a report on m of t: a colon, and change, whose %s is what changes. That
// is it, or, when t only embeds the type that declares m, that type's method. When the user
// can't edit that type, t can declare a method of its own. When t isn't editable either,
// there is no fix.
func (m method) fix(pass *analysis.Pass, t types.Type, it, change string) string {
	declarer := jobtype.Declarer(jobtype.Method(addressed(t), m.name))
	switch {
	case types.Identical(declarer, t) && hint.Editable(pass, t):
	case hint.Editable(pass, declarer):
		it = "the " + m.name + " method of " + given.Name(declarer)
	case hint.Editable(pass, t):
		return ": declare " + m.source() + " on " + given.Name(t)
	default:
		return ""
	}

	return ": " + fmt.Sprintf(change, it)
}

// Run reports each optional method that the framework never calls: one with another
// signature, where the type of a broadcast event declares it, and the others, and one
// that the event has from a type that it embeds, at the
// first event of their type that the package dispatches, or the first listener.
func Run(pass *analysis.Pass, events []given.Event, listeners []given.Listener) {
	declared(pass)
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
		for _, m := range shaping {
			if isBroadcast(e.Type) && first(e.Type, m) {
				reportReceiver(pass, e.Type, m, "event", e.At)
				if !declaredByEvent(e.Type, m) {
					reportSignature(pass, e.Type, m, e.At)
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

// declared reports each method of shaping that the package declares with another
// signature, on a type that is broadcast, as a value or as a pointer.
func declared(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.FuncDecl)(nil)}, func(n ast.Node) {
		decl := n.(*ast.FuncDecl)
		if decl.Recv == nil {
			return
		}
		for _, m := range shaping {
			if m.name != decl.Name.Name {
				continue
			}
			t := pass.TypesInfo.Defs[decl.Name].(*types.Func).Signature().Recv().Type()
			if isBroadcast(addressed(t)) {
				reportSignature(pass, t, m, decl.Name)
			}
		}
	})
}

// declaredByEvent reports whether the type that declares m of t is broadcast itself, so
// that declared reports m there. Another type may only be embedded in events.
func declaredByEvent(t types.Type, m method) bool {
	fn := jobtype.Method(addressed(t), m.name)

	return fn != nil && isBroadcast(addressed(fn.Origin().Signature().Recv().Type()))
}

// addressed returns a type with every method of t: t itself when it is a pointer, or
// the pointer to it.
func addressed(t types.Type) types.Type {
	if _, ok := types.Unalias(t).(*types.Pointer); ok {
		return t
	}

	return types.NewPointer(t)
}

// reportReceiver reports m of t at at when a value of type t lacks it, since it has a
// pointer receiver. The what says what the value is.
func reportReceiver(pass *analysis.Pass, t types.Type, m method, what string, at ast.Node) {
	if jobtype.PointerSignature(t, m.name) == m.signature() {
		pass.ReportRangef(at, "the framework never calls the %s method of %s, since it has a pointer receiver and the %s is a value, so %s%s", m.name, given.Name(t), what, m.consequence(t), m.fix(pass, t, "the method", "give %s a value receiver"))
	}
}

// reportSignature reports m of t at at when it has another signature than the
// framework asks for, by mistake. One that the package calls itself has a purpose of
// its own.
func reportSignature(pass *analysis.Pass, t types.Type, m method, at ast.Node) {
	fn := jobtype.Method(addressed(t), m.name)
	if fn == nil || jobtype.Signature(addressed(t), m.name) == m.signature() || !m.mistaken(fn.Signature()) || calls(pass, fn.Origin()) {
		return
	}
	if pointer, ok := types.Unalias(t).(*types.Pointer); ok {
		t = pointer.Elem()
	}
	pass.ReportRangef(at, "the framework never calls the %s method of %s, since it has another signature, so %s%s", m.name, given.Name(t), m.consequence(t), m.fix(pass, t, "it", "declare %s as "+m.source()))
}

// calls reports whether the package uses fn itself. A test that does says nothing of
// what the method is for.
func calls(pass *analysis.Pass, fn *types.Func) bool {
	for id, obj := range pass.TypesInfo.Uses {
		used, ok := obj.(*types.Func)
		if ok && used.Origin() == fn && !strings.HasSuffix(pass.Fset.Position(id.Pos()).Filename, "_test.go") {
			return true
		}
	}

	return false
}
