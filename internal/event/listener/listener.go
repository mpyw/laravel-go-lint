// Package listener reports the listeners for a model's events that never run, since
// they ask for the event of a pointer, or for a pointer to the event. The framework
// says nothing.
package listener

import (
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/mpyw/laravel-go-lint/internal/event/given"
	"github.com/mpyw/laravel-go-lint/internal/queue/jobtype"
)

// modelEvents are the events that the model package dispatches for a write, each as a
// value, whose type argument is the model's struct (model/write.go:56, :411, :448,
// :671). A model of another type panics before that (model/model.go:232).
// TestModelEventsAreTheFrameworks reads the framework's source for them.
var modelEvents = map[string]bool{
	"go.laravel.com/model.Created": true,
	"go.laravel.com/model.Updated": true,
	"go.laravel.com/model.Deleted": true,
}

// Run reports each of listeners that waits for an event of the model package that it
// never dispatches. A listener for a type that isn't an interface runs only for events
// of exactly that type (event/event.go:107). So there is no report on a type that one
// of events has, which the package dispatches itself.
func Run(pass *analysis.Pass, listeners []given.Listener, events []given.Event) {
	dispatched := func(t types.Type) bool {
		for _, e := range events {
			if types.Identical(e.Type, t) {
				return true
			}
		}

		return false
	}
	for _, l := range listeners {
		event, ok := pointee(l.Event).(*types.Named)
		if !ok || !modelEvents[jobtype.Spell(event)] {
			continue
		}
		model := pointee(event.TypeArgs().At(0))
		// Without validation, Instantiate gives no error.
		right, _ := types.Instantiate(nil, event.Origin(), []types.Type{model}, false)
		switch {
		case dispatched(l.Event):
		case !mayBeModel(model):
			pass.ReportRangef(l.At, "the listener for %s never runs: a model is a struct, so the model package dispatches no such event", given.Name(l.Event))
		case !types.Identical(right, l.Event):
			pass.ReportRangef(l.At, "the listener for %s never runs: the model package dispatches %s", given.Name(l.Event), given.Name(right))
		}
	}
}

// pointee returns what t points to, through any number of pointers, or t.
func pointee(t types.Type) types.Type {
	for {
		pointer, ok := types.Unalias(t).(*types.Pointer)
		if !ok {
			return types.Unalias(t)
		}
		t = pointer.Elem()
	}
}

// mayBeModel reports whether t is a struct, or a type parameter, which may stand for
// one.
func mayBeModel(t types.Type) bool {
	if _, ok := t.(*types.TypeParam); ok {
		return true
	}
	_, ok := t.Underlying().(*types.Struct)

	return ok
}
