// Package method holds the cases of the optional methods of an event, and of a queued
// listener's job.
package method

import (
	"context"

	"go.laravel.com"
	"go.laravel.com/broadcast"
	"go.laravel.com/event"
)

// Called are the names of the optional methods that the framework called, in order.
var Called []string

func note(name string) { Called = append(Called, name) }

func orders() []broadcast.Channel {
	note("BroadcastOn")

	return []broadcast.Channel{broadcast.Private("orders")}
}

// A Shipped has each method with another signature.
type Shipped struct{ ID int64 }

// BroadcastOn gives the event's channels.
func (Shipped) BroadcastOn() []broadcast.Channel { return orders() }

// BroadcastWith gives the payload without the note.
func (e Shipped) BroadcastWith() map[string]any {
	note("BroadcastWith")

	return map[string]any{"id": e.ID}
}

// BroadcastWhen skips the broadcast.
func (Shipped) BroadcastWhen() (bool, error) {
	note("BroadcastWhen")

	return false, nil
}

// BroadcastAs names the event.
func (Shipped) BroadcastAs(locale string) string {
	note("BroadcastAs")

	return "shipped." + locale
}

// BroadcastVia names the connections.
func (*Shipped) BroadcastVia() []string {
	note("BroadcastVia")

	return []string{"log"}
}

// BroadcastNow asks for no queue.
func (Shipped) BroadcastNow() { note("BroadcastNow") }

// BroadcastQueue names the queue.
func (Shipped) BroadcastQueue() string {
	note("BroadcastQueue")

	return "broadcasts"
}

// BroadcastProps gives Inertia's props.
func (Shipped) BroadcastProps() interface{ Len() int } {
	note("BroadcastProps")

	return nil
}

// AtDispatch asks for its listeners at once.
func (Shipped) AtDispatch() { note("AtDispatch") }

// A Mixin is embedded in events for its payload, and is none itself. A Mixed is one.
type (
	Mixin struct{ ID int64 }
	Mixed struct{ Mixin }
)

// BroadcastWith gives the payload.
func (e Mixin) BroadcastWith() map[string]any {
	note("BroadcastWith")

	return map[string]any{"id": e.ID}
}

// BroadcastOn gives the event's channels.
func (Mixed) BroadcastOn() []broadcast.Channel { return orders() }

// A Pointed has each method with a pointer receiver, but for BroadcastOn.
type Pointed struct{ ID int64 }

// BroadcastOn gives the event's channels.
func (Pointed) BroadcastOn() []broadcast.Channel { return orders() }

// BroadcastWith gives the payload.
func (e *Pointed) BroadcastWith() any {
	note("BroadcastWith")

	return map[string]any{"id": e.ID}
}

// BroadcastWhen lets the broadcast go.
func (*Pointed) BroadcastWhen() bool {
	note("BroadcastWhen")

	return true
}

// BroadcastAs names the event.
func (*Pointed) BroadcastAs() string {
	note("BroadcastAs")

	return "pointed"
}

// BroadcastVia names the connection.
func (*Pointed) BroadcastVia() string {
	note("BroadcastVia")

	return "log"
}

// BroadcastNow leaves the broadcast to the queue.
func (*Pointed) BroadcastNow() bool {
	note("BroadcastNow")

	return false
}

// BroadcastQueue names the queue.
func (*Pointed) BroadcastQueue() (connection, queue string) {
	note("BroadcastQueue")

	return "", "broadcasts"
}

// BroadcastProps gives Inertia's props.
func (*Pointed) BroadcastProps() any {
	note("BroadcastProps")

	return map[string]any{}
}

// AtDispatch asks for its listeners at once.
func (*Pointed) AtDispatch() bool {
	note("AtDispatch")

	return true
}

// A Kept has each method as the framework asks for it.
type Kept struct{ Pointed }

// BroadcastWith gives the payload.
func (e Kept) BroadcastWith() any { return e.Pointed.BroadcastWith() }

// BroadcastWhen lets the broadcast go.
func (e Kept) BroadcastWhen() bool { return e.Pointed.BroadcastWhen() }

// BroadcastAs names the event.
func (e Kept) BroadcastAs() string { return e.Pointed.BroadcastAs() }

// BroadcastVia names the connection.
func (e Kept) BroadcastVia() string { return e.Pointed.BroadcastVia() }

// BroadcastNow leaves the broadcast to the queue.
func (e Kept) BroadcastNow() bool { return e.Pointed.BroadcastNow() }

// BroadcastQueue names the queue.
func (e Kept) BroadcastQueue() (string, string) { return e.Pointed.BroadcastQueue() }

// BroadcastProps gives Inertia's props. An interface without methods is any.
func (e Kept) BroadcastProps() interface{} { return e.Pointed.BroadcastProps() }

// AtDispatch asks for its listeners at once.
func (e Kept) AtDispatch() bool { return e.Pointed.AtDispatch() }

// A Hidden is never broadcast as a value.
type Hidden struct{ ID int64 }

// BroadcastOn gives the event's channels.
func (*Hidden) BroadcastOn() []broadcast.Channel { return orders() }

// A Veiled is broadcast as a pointer only, with a name of another type.
type Veiled struct{ ID int64 }

// BroadcastOn gives the event's channels.
func (*Veiled) BroadcastOn() []broadcast.Channel { return orders() }

// BroadcastAs names the event.
func (Veiled) BroadcastAs() []byte { return nil }

// A Single gives one channel.
type Single struct{ ID int64 }

// BroadcastOn gives the event's channel.
func (Single) BroadcastOn() broadcast.Channel { return orders()[0] }

// A Failing gives its channels or an error.
type Failing struct{ ID int64 }

// BroadcastOn gives the event's channels.
func (*Failing) BroadcastOn() ([]broadcast.Channel, error) { return orders(), nil }

// A Late asks for its listeners at once.
type Late struct{ ID int64 }

// AtDispatch takes a context.
func (*Late) AtDispatch(context.Context) (bool, error) {
	note("AtDispatch")

	return true, nil
}

// A Renamed goes to a broadcaster only.
type Renamed struct{ ID int64 }

// BroadcastOn gives the event's channels.
func (Renamed) BroadcastOn() []broadcast.Channel { return orders() }

// BroadcastAs names the event.
func (*Renamed) BroadcastAs() string {
	note("BroadcastAs")

	return "renamed"
}

// A Titled is embedded in events for its name. A Listed is one.
type (
	Titled struct{ ID int64 }
	Listed struct{ Titled }
)

// BroadcastAs names the event.
func (*Titled) BroadcastAs() string {
	note("BroadcastAs")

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

// A Shared has a payload that the package sends itself too. A broadcaster refuses it all the same.
type Shared struct{ ID int64 }

// BroadcastOn gives the event's channels.
func (Shared) BroadcastOn() []broadcast.Channel { return orders() }

// BroadcastWith gives the payload.
func (e Shared) BroadcastWith() map[string]any { return map[string]any{"id": e.ID} }

// Send sends the payload.
func (e Shared) Send(ctx context.Context) error {
	return broadcast.Send(ctx, broadcast.Private("orders"), "shared", e.BroadcastWith())
}

// A Dispatch gives the framework an event.
type Dispatch struct {
	Event any
	Run   func(ctx context.Context) error
}

// Dispatches each give the framework an event. The oracle runs each in a transaction,
// since the framework asks for AtDispatch only there.
var Dispatches = []Dispatch{
	{Shipped{}, func(ctx context.Context) error {
		return event.Dispatch(ctx, Shipped{ID: 1}) // want `the BroadcastAs method of method\.Shipped has signature func\(method\.Shipped, string\) string, so Laravel would ignore it: declare it as BroadcastAs\(\) string$` `the BroadcastVia method of \*method\.Shipped has signature func\(\*method\.Shipped\) \[\]string, so Laravel would ignore it: declare it as BroadcastVia\(\) string$` `the BroadcastWith method of method\.Shipped has signature func\(method\.Shipped\) map\[string\]interface \{\}, so Laravel would ignore it: declare it as BroadcastWith\(\) any$` `the BroadcastProps method of method\.Shipped has signature func\(method\.Shipped\) interface \{ Len\(\) int \}, so Laravel would ignore it: declare it as BroadcastProps\(\) any$` `the BroadcastWhen method of method\.Shipped has signature func\(method\.Shipped\) \(bool, error\), so Laravel would ignore it: declare it as BroadcastWhen\(\) bool$` `the BroadcastNow method of method\.Shipped has signature func\(method\.Shipped\), so Laravel would ignore it: declare it as BroadcastNow\(\) bool$` `the BroadcastQueue method of method\.Shipped has signature func\(method\.Shipped\) string, so Laravel would ignore it: declare it as BroadcastQueue\(\) \(string, string\)$` `in a transaction, the listeners of method\.Shipped wait for the commit, since its AtDispatch method has the wrong signature: declare it as AtDispatch\(\) bool$`
	}},
	{Pointed{}, func(ctx context.Context) error {
		return event.Dispatch(ctx, Pointed{ID: 1}) // want `the BroadcastAs method of method\.Pointed has a pointer receiver, so Laravel would ignore it: use a value receiver, or dispatch a \*method\.Pointed instead$` `the BroadcastVia method of method\.Pointed has a pointer receiver, so Laravel would ignore it: use a value receiver, or dispatch a \*method\.Pointed instead$` `the BroadcastWith method of method\.Pointed has a pointer receiver, so Laravel would ignore it: use a value receiver, or dispatch a \*method\.Pointed instead$` `the BroadcastProps method of method\.Pointed has a pointer receiver, so Laravel would ignore it: use a value receiver, or dispatch a \*method\.Pointed instead$` `the BroadcastWhen method of method\.Pointed has a pointer receiver, so Laravel would ignore it: use a value receiver, or dispatch a \*method\.Pointed instead$` `the BroadcastNow method of method\.Pointed has a pointer receiver, so Laravel would ignore it: use a value receiver, or dispatch a \*method\.Pointed instead$` `the BroadcastQueue method of method\.Pointed has a pointer receiver, so Laravel would ignore it: use a value receiver, or dispatch a \*method\.Pointed instead$` `in a transaction, the listeners of method\.Pointed wait for the commit, since its AtDispatch method has a pointer receiver and the event is a value: give the method a value receiver$`
	}},
	{&Pointed{}, func(ctx context.Context) error { return event.Dispatch(ctx, &Pointed{ID: 1}) }},
	{Kept{}, func(ctx context.Context) error { return event.Dispatch(ctx, Kept{}) }},
	{Mixed{}, func(ctx context.Context) error {
		return event.Dispatch(ctx, Mixed{Mixin{ID: 1}}) // want `the BroadcastWith method of method\.Mixed has signature func\(method\.Mixed\) map\[string\]interface \{\}, so Laravel would ignore it: declare it as BroadcastWith\(\) any$`
	}},
	{Hidden{}, func(ctx context.Context) error {
		return event.Dispatch(ctx, Hidden{ID: 1}) // want `method\.Hidden is never broadcast by a dispatch, since its BroadcastOn method has a pointer receiver and the event is a value: give the method a value receiver$`
	}},
	{&Veiled{}, func(ctx context.Context) error {
		return event.Dispatch(ctx, &Veiled{ID: 1}) // want `the BroadcastAs method of \*method\.Veiled has signature func\(\*method\.Veiled\) \[\]uint8, so Laravel would ignore it: declare it as BroadcastAs\(\) string$`
	}},
	{&Shipped{}, func(ctx context.Context) error {
		return broadcast.From(ctx).Event(ctx, &Shipped{ID: 1}) // want `the BroadcastAs method of \*method\.Shipped has signature func\(\*method\.Shipped, string\) string, so Laravel would ignore it: declare it as BroadcastAs\(\) string$` `the BroadcastVia method of \*method\.Shipped has signature func\(\*method\.Shipped\) \[\]string, so Laravel would ignore it: declare it as BroadcastVia\(\) string$` `the BroadcastWith method of \*method\.Shipped has signature func\(\*method\.Shipped\) map\[string\]interface \{\}, so Laravel would ignore it: declare it as BroadcastWith\(\) any$` `the BroadcastProps method of \*method\.Shipped has signature func\(\*method\.Shipped\) interface \{ Len\(\) int \}, so Laravel would ignore it: declare it as BroadcastProps\(\) any$` `the BroadcastWhen method of \*method\.Shipped has signature func\(\*method\.Shipped\) \(bool, error\), so Laravel would ignore it: declare it as BroadcastWhen\(\) bool$` `the BroadcastNow method of \*method\.Shipped has signature func\(\*method\.Shipped\), so Laravel would ignore it: declare it as BroadcastNow\(\) bool$` `the BroadcastQueue method of \*method\.Shipped has signature func\(\*method\.Shipped\) string, so Laravel would ignore it: declare it as BroadcastQueue\(\) \(string, string\)$`
	}},
	{Shared{}, func(ctx context.Context) error {
		return event.Dispatch(ctx, Shared{ID: 1}) // want `the BroadcastWith method of method\.Shared has signature func\(method\.Shared\) map\[string\]interface \{\}, so Laravel would ignore it: declare it as BroadcastWith\(\) any$`
	}},
	{Changed[int]{}, func(ctx context.Context) error {
		return event.Dispatch(ctx, Changed[int]{Model: 1}) // want `the BroadcastWith method of method\.Changed\[int\] has signature func\(method\.Changed\[int\]\) map\[string\]interface \{\}, so Laravel would ignore it: declare it as BroadcastWith\(\) any$`
	}},
	{Single{}, func(ctx context.Context) error {
		return event.Dispatch(ctx, Single{ID: 1}) // want `method\.Single is never broadcast by a dispatch, since its BroadcastOn method has the wrong signature: declare it as BroadcastOn\(\) \[\]broadcast\.Channel$`
	}},
	{&Failing{}, func(ctx context.Context) error {
		return event.Dispatch(ctx, &Failing{ID: 1}) // want `method\.Failing is never broadcast by a dispatch, since its BroadcastOn method has the wrong signature: declare it as BroadcastOn\(\) \[\]broadcast\.Channel$`
	}},
	{Late{}, func(ctx context.Context) error {
		return (*event.Dispatcher).Dispatch(event.New(nil), ctx, Late{ID: 1}) // want `in a transaction, the listeners of method\.Late wait for the commit, since its AtDispatch method has the wrong signature: declare it as AtDispatch\(\) bool$`
	}},
	{Renamed{}, func(ctx context.Context) error {
		return broadcast.From(ctx).Event(ctx, Renamed{ID: 1}) // want `the BroadcastAs method of method\.Renamed has a pointer receiver, so Laravel would ignore it: use a value receiver, or dispatch a \*method\.Renamed instead$`
	}},
	{Listed{}, func(ctx context.Context) error {
		return event.Dispatch(ctx, Listed{Titled{ID: 1}}) // want `the BroadcastAs method of method\.Listed has a pointer receiver, so Laravel would ignore it: use a value receiver, or dispatch a \*method\.Listed instead$`
	}},
	{Fused{}, func(ctx context.Context) error {
		return event.Dispatch(ctx, Fused{}) // want `the BroadcastVia method of method\.Fused has signature func\(method\.Fused\) int, so Laravel would ignore it: declare it as BroadcastVia\(\) string$`
	}},
}

// A Placed is what the queued listeners listen for.
type Placed struct{ ID int64 }

// These are the jobs of the queued listeners.
type (
	Receipt struct{ ID int64 }
	Invoice struct{ ID int64 }
	Parcel  struct{ ID int64 }
	Label   struct{ ID int64 }
)

// Handle runs the job.
func (Receipt) Handle(context.Context) error { return nil }

// ShouldQueue refuses the job with an error.
func (Receipt) ShouldQueue() error {
	note("ShouldQueue")

	return nil
}

// Handle runs the job.
func (Invoice) Handle(context.Context) error { return nil }

// ShouldQueue takes the event.
func (Invoice) ShouldQueue(Placed) bool {
	note("ShouldQueue")

	return false
}

// Handle runs the job.
func (Parcel) Handle(context.Context) error { return nil }

// ShouldQueue skips the job.
func (*Parcel) ShouldQueue() bool {
	note("ShouldQueue")

	return false
}

// Handle runs the job.
func (Label) Handle(context.Context) error { return nil }

// ShouldQueue skips the job.
func (Label) ShouldQueue() bool {
	note("ShouldQueue")

	return false
}

// Queued each give a queued listener, whose job has a ShouldQueue method.
var Queued = []func() laravel.Listener{
	func() laravel.Listener {
		return laravel.ListenQueued(func(e Placed) Receipt { return Receipt(e) }) // want `method\.Receipt is queued for every event, since its ShouldQueue method has the wrong signature: declare it as ShouldQueue\(\) bool$`
	},
	func() laravel.Listener {
		return laravel.ListenQueued(func(e Placed) Invoice { return Invoice(e) }).Connection("sync") // want `method\.Invoice is queued for every event, since its ShouldQueue method has the wrong signature: declare it as ShouldQueue\(\) bool$`
	},
	func() laravel.Listener {
		return laravel.ListenQueued(func(e Placed) Parcel { return Parcel(e) }) // want `method\.Parcel is queued for every event, since its ShouldQueue method has a pointer receiver and the job is a value: give the method a value receiver$`
	},
	func() laravel.Listener { return laravel.ListenQueued(func(e Placed) Label { return Label(e) }) },
}
