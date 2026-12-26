// Package given finds what a package gives go.laravel.com/event: the events that it
// dispatches or broadcasts, and the listeners that it makes.
package given

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/typename"
	"github.com/mpyw/laravel-go-lint/internal/validation/entry"
)

// broadcaster is the function that broadcasts an event without dispatching it.
const broadcaster = "(*go.laravel.com/broadcast.Broadcaster).Event"

// takers are the functions that take an event as their second argument, and deliver
// it. TestTakersAreTheFrameworks reads the framework's source for them.
var takers = map[string]bool{
	"go.laravel.com/event.Dispatch":               true,
	"(*go.laravel.com/event.Dispatcher).Dispatch": true,
	broadcaster: true,
}

// makers are the functions that make a listener. Their first type argument is the
// event that it listens for. TestMakersAreTheFrameworks reads the framework's source
// for them.
var makers = map[string]bool{
	"go.laravel.com/event.Listen":           true,
	"go.laravel.com/event.ListenAtDispatch": true,
	"go.laravel.com.Listen":                 true,
	"go.laravel.com.ListenAtDispatch":       true,
	"go.laravel.com.ListenQueued":           true,
}

// An Event is a value that a package dispatches or broadcasts.
type Event struct {
	// Type is the type of the value. An interface, or a type parameter, hides the one
	// that the framework gets. A pointer to it has no methods, so no check reports it.
	Type types.Type
	// Dispatched is false for an event that only goes to a broadcaster, which
	// runs no listener.
	Dispatched bool
	At         ast.Expr
}

// Events returns the events that the package dispatches or broadcasts, in the order
// of its source.
func Events(pass *analysis.Pass) (events []Event) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		call := n.(*ast.CallExpr)
		fn := typeutil.StaticCallee(pass.TypesInfo, call)
		if fn == nil || !takers[typename.Function(fn)] {
			return
		}
		args := entry.Args(pass.TypesInfo, call)
		// One call may give all the arguments, as in event.Dispatch(next()).
		if len(args) < 2 {
			return
		}
		events = append(events, Event{pass.TypesInfo.TypeOf(args[1]), fn.FullName() != broadcaster, args[1]})
	})

	return events
}

// A Listener is a listener that a package makes.
type Listener struct {
	// Event is the type of the events that it listens for.
	Event types.Type
	// Job is the type of the job that a listener of laravel.ListenQueued queues for
	// each, or nil for another listener.
	Job types.Type
	// At is the name of the function that makes the listener.
	At *ast.Ident
}

// Listeners returns the listeners that the package makes, in the order of its
// source.
func Listeners(pass *analysis.Pass) (listeners []Listener) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.Ident)(nil)}, func(n ast.Node) {
		id := n.(*ast.Ident)
		instance, ok := pass.TypesInfo.Instances[id]
		if !ok {
			return
		}
		fn, ok := pass.TypesInfo.Uses[id].(*types.Func)
		if !ok || !makers[typename.Function(fn)] {
			return
		}
		l := Listener{Event: instance.TypeArgs.At(0), At: id}
		if instance.TypeArgs.Len() > 1 {
			l.Job = instance.TypeArgs.At(1)
		}
		listeners = append(listeners, l)
	})

	return listeners
}

// Name writes t for a report in our words, with the name of each package, as in
// model.Created[*models.User].
func Name(t types.Type) string {
	return types.TypeString(t, (*types.Package).Name)
}
