// Package listener reports the listeners for a model's events that never run, since
// they ask for the event of a pointer, or for a pointer to the event. The framework
// says nothing.
package listener

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/event/given"
	"github.com/mpyw/laravel-go-lint/internal/queue/jobtype"
)

// modelEvents are the events that the model package dispatches for a write, each as a
// value, whose type argument is the model's struct (model/write.go:56, :411, :448,
// :671). A model of another type panics before that (model/model.go:229, :232).
// TestModelEventsAreTheFrameworks reads the framework's source for them.
var modelEvents = map[string]bool{
	"go.laravel.com/model.Created": true,
	"go.laravel.com/model.Updated": true,
	"go.laravel.com/model.Deleted": true,
}

// Run reports each of listeners that waits for an event of the model package that it
// never dispatches. A listener for a type that isn't an interface runs only for events
// of exactly that type (event/event.go:107). So there is no report on a type that one
// of events has, which the package dispatches itself, or of which it makes a value,
// which a function may dispatch.
func Run(pass *analysis.Pass, listeners []given.Listener, events []given.Event) {
	if len(listeners) == 0 {
		return
	}
	var own typeutil.Map
	for _, e := range events {
		own.Set(e.Type, true)
	}
	made(pass, &own)
	for _, l := range listeners {
		event, ok := pointee(l.Event).(*types.Named)
		if !ok || !modelEvents[jobtype.Spell(event)] {
			continue
		}
		model := pointee(event.TypeArgs().At(0))
		// Without validation, Instantiate gives no error.
		right, _ := types.Instantiate(nil, event.Origin(), []types.Type{model}, false)
		switch {
		case own.At(l.Event) != nil:
		case !mayBeModel(model):
			pass.ReportRangef(l.At, "the listener for %s never runs, since the model package dispatches only events of a model's struct: declare a listener for the event of each model, such as model.%s[models.User]", given.Name(l.Event), event.Obj().Name())
		case !types.Identical(right, l.Event):
			pass.ReportRangef(l.At, "the listener for %s never runs, since the model package dispatches %s: declare the listener's event as %[2]s", given.Name(l.Event), given.Name(right))
		}
	}
}

// made adds the types of the values that the package makes: with a literal, also behind
// an &, and as a variable that starts as the zero value.
func made(pass *analysis.Pass, own *typeutil.Map) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.CompositeLit)(nil), (*ast.UnaryExpr)(nil), (*ast.ValueSpec)(nil)}, func(n ast.Node) {
		switch n := n.(type) {
		case *ast.CompositeLit:
			own.Set(pass.TypesInfo.TypeOf(n), true)
		case *ast.UnaryExpr:
			if n.Op == token.AND {
				own.Set(pass.TypesInfo.TypeOf(n), true)
			}
		case *ast.ValueSpec:
			own.Set(pass.TypesInfo.TypeOf(n.Names[0]), true)
		}
	})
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
