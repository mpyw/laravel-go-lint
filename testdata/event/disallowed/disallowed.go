// Package disallowed holds the events that a broadcast refuses for an optional method, in the
// framework's words alone. Those of package method have a method too that it ignores.
package disallowed

import (
	"context"

	"go.laravel.com/broadcast"
	"go.laravel.com/event"
)

func orders() []broadcast.Channel { return []broadcast.Channel{broadcast.Private("orders")} }

// A Mixin is embedded in events for its payload, and is none itself. A Mixed is one.
type (
	Mixin struct{ ID int64 }
	Mixed struct{ Mixin }
)

// BroadcastWith gives the payload.
func (e Mixin) BroadcastWith() map[string]any {
	return map[string]any{"id": e.ID}
}

// BroadcastOn gives the event's channels.
func (Mixed) BroadcastOn() []broadcast.Channel { return orders() }

// A Veiled is broadcast as a pointer only, with a name of another type.
type Veiled struct{ ID int64 }

// BroadcastOn gives the event's channels.
func (*Veiled) BroadcastOn() []broadcast.Channel { return orders() }

// BroadcastAs names the event.
func (Veiled) BroadcastAs() []byte { return nil }

// A Renamed goes to a broadcaster only.
type Renamed struct{ ID int64 }

// BroadcastOn gives the event's channels.
func (Renamed) BroadcastOn() []broadcast.Channel { return orders() }

// BroadcastAs names the event.
func (*Renamed) BroadcastAs() string {
	return "renamed"
}

// A Titled is embedded in events for its name. A Listed is one.
type (
	Titled struct{ ID int64 }
	Listed struct{ Titled }
)

// BroadcastAs names the event.
func (*Titled) BroadcastAs() string {
	return "titled"
}

// BroadcastOn gives the event's channels.
func (Listed) BroadcastOn() []broadcast.Channel { return orders() }

// A Mixer is embedded in an event for its method, and its type has no name.
type (
	Mixer = interface{ BroadcastVia() int }
	Fused struct{ Mixer }
)

// BroadcastOn gives the event's channels.
func (Fused) BroadcastOn() []broadcast.Channel { return orders() }

// A Changed is an event of any model.
type Changed[T any] struct{ Model T }

// BroadcastOn gives the event's channels.
func (Changed[T]) BroadcastOn() []broadcast.Channel { return orders() }

// BroadcastWith gives the payload.
func (Changed[T]) BroadcastWith() map[string]any { return nil }

// A Dispatch gives the framework an event.
type Dispatch struct {
	Event any
	Run   func(ctx context.Context) error
}

// Dispatches each give the framework an event.
var Dispatches = []Dispatch{
	{Mixed{}, func(ctx context.Context) error {
		return event.Dispatch(ctx, Mixed{Mixin{ID: 1}}) // want `the BroadcastWith method of disallowed\.Mixed has signature func\(disallowed\.Mixed\) map\[string\]interface \{\}, so Laravel would ignore it: declare it as BroadcastWith\(\) any$`
	}}, {&Veiled{}, func(ctx context.Context) error {
		return event.Dispatch(ctx, &Veiled{ID: 1}) // want `the BroadcastAs method of \*disallowed\.Veiled has signature func\(\*disallowed\.Veiled\) \[\]uint8, so Laravel would ignore it: declare it as BroadcastAs\(\) string$`
	}}, {Changed[int]{}, func(ctx context.Context) error {
		return event.Dispatch(ctx, Changed[int]{Model: 1}) // want `the BroadcastWith method of disallowed\.Changed\[int\] has signature func\(disallowed\.Changed\[int\]\) map\[string\]interface \{\}, so Laravel would ignore it: declare it as BroadcastWith\(\) any$`
	}}, {Renamed{}, func(ctx context.Context) error {
		return broadcast.From(ctx).Event(ctx, Renamed{ID: 1}) // want `the BroadcastAs method of disallowed\.Renamed has a pointer receiver, so Laravel would ignore it: use a value receiver, or dispatch a \*disallowed\.Renamed instead$`
	}}, {Listed{}, func(ctx context.Context) error {
		return event.Dispatch(ctx, Listed{Titled{ID: 1}}) // want `the BroadcastAs method of disallowed\.Listed has a pointer receiver, so Laravel would ignore it: use a value receiver, or dispatch a \*disallowed\.Listed instead$`
	}}, {Fused{}, func(ctx context.Context) error {
		return event.Dispatch(ctx, Fused{}) // want `the BroadcastVia method of disallowed\.Fused has signature func\(disallowed\.Fused\) int, so Laravel would ignore it: declare it as BroadcastVia\(\) string$`
	}}}
