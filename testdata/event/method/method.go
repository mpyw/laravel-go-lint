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

// A Shipped has each method with another signature. Its Note is for no subscriber.
type Shipped struct {
	ID   int64
	Note string
}

// BroadcastOn gives the event's channels.
func (Shipped) BroadcastOn() []broadcast.Channel { return orders() }

// BroadcastWith gives the payload without the note.
func (e Shipped) BroadcastWith() map[string]any { // want `the framework never calls the BroadcastWith method of method\.Shipped, since it has another signature, so every subscriber receives the whole event as JSON, not what the method returns: declare it as BroadcastWith\(\) any$`
	note("BroadcastWith")

	return map[string]any{"id": e.ID}
}

// BroadcastWhen skips the broadcast.
func (Shipped) BroadcastWhen() (bool, error) { // want `the framework never calls the BroadcastWhen method of method\.Shipped, since it has another signature, so the event is broadcast each time: declare it as BroadcastWhen\(\) bool$`
	note("BroadcastWhen")

	return false, nil
}

// BroadcastAs names the event.
func (Shipped) BroadcastAs(locale string) string { // want `the framework never calls the BroadcastAs method of method\.Shipped, since it has another signature, so the event is broadcast under the name of its type: declare it as BroadcastAs\(\) string$`
	note("BroadcastAs")

	return "shipped." + locale
}

// BroadcastVia names the connections.
func (*Shipped) BroadcastVia() []string { // want `the framework never calls the BroadcastVia method of method\.Shipped, since it has another signature, so the event doesn't choose its connection: declare it as BroadcastVia\(\) string$`
	note("BroadcastVia")

	return []string{"log"}
}

// BroadcastNow asks for no queue.
func (Shipped) BroadcastNow() { note("BroadcastNow") } // want `the framework never calls the BroadcastNow method of method\.Shipped, since it has another signature, so the broadcast goes through the queue: declare it as BroadcastNow\(\) bool$`

// BroadcastQueue names the queue.
func (Shipped) BroadcastQueue() string { // want `the framework never calls the BroadcastQueue method of method\.Shipped, since it has another signature, so the event doesn't choose its queue: declare it as BroadcastQueue\(\) \(string, string\)$`
	note("BroadcastQueue")

	return "broadcasts"
}

// BroadcastProps gives Inertia's props.
func (Shipped) BroadcastProps() interface{ Len() int } { // want `the framework never calls the BroadcastProps method of method\.Shipped, since it has another signature, so Inertia's live props get no values from the event: declare it as BroadcastProps\(\) any$`
	note("BroadcastProps")

	return nil
}

// AtDispatch asks for its listeners at once.
func (Shipped) AtDispatch() { note("AtDispatch") }

// These have a BroadcastWith with another signature too, and no payload that shows
// their note: json/v2 has no field of a Sealed to encode, a Batch is no object, and a
// Written writes its own.
type (
	Sealed  struct{ note string }
	Batch   []string
	Written struct{ Note string }
)

// BroadcastOn gives the event's channels.
func (Sealed) BroadcastOn() []broadcast.Channel { return orders() }

// BroadcastWith gives the payload.
func (e Sealed) BroadcastWith() map[string]any { return map[string]any{"size": len(e.note)} } // want `the framework never calls the BroadcastWith method of method\.Sealed, since it has another signature, so its payload is the event itself, not what the method returns: declare it as BroadcastWith\(\) any$`

// BroadcastOn gives the event's channels.
func (Batch) BroadcastOn() []broadcast.Channel { return orders() }

// BroadcastWith gives the payload.
func (e Batch) BroadcastWith() map[string]any { return map[string]any{"size": len(e)} } // want `the framework never calls the BroadcastWith method of method\.Batch, since it has another signature, so its payload is the event itself, not what the method returns: declare it as BroadcastWith\(\) any$`

// BroadcastOn gives the event's channels.
func (Written) BroadcastOn() []broadcast.Channel { return orders() }

// BroadcastWith gives the payload.
func (e Written) BroadcastWith() map[string]any { return map[string]any{"size": len(e.Note)} } // want `the framework never calls the BroadcastWith method of method\.Written, since it has another signature, so its payload is the event itself, not what the method returns: declare it as BroadcastWith\(\) any$`

// MarshalJSON writes the event.
func (Written) MarshalJSON() ([]byte, error) { return []byte(`{"id":1}`), nil }

const fragile = "fragile"

// Shapes are events whose BroadcastWith the framework never calls, each with the note
// "fragile". The oracle reads what subscribers get of each.
var Shapes = []any{
	Shipped{ID: 1, Note: fragile}, &Shipped{ID: 1, Note: fragile}, Sealed{note: fragile}, Batch{fragile}, Written{Note: fragile},
}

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

// BroadcastAs names the event.
func (Hidden) BroadcastAs() []byte { return nil } // want `the framework never calls the BroadcastAs method of method\.Hidden, since it has another signature, so the event is broadcast under the name of its type: declare it as BroadcastAs\(\) string$`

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

// A Dispatch gives the framework an event.
type Dispatch struct {
	Event any
	Run   func(ctx context.Context) error
}

// Dispatches each give the framework an event. The oracle runs each in a transaction,
// since the framework asks for AtDispatch only there.
var Dispatches = []Dispatch{
	{Shipped{}, func(ctx context.Context) error {
		return event.Dispatch(ctx, Shipped{ID: 1, Note: "fragile"}) // want `the framework never calls the AtDispatch method of method\.Shipped, since it has another signature, so inside a transaction, its listeners wait for the commit: declare it as AtDispatch\(\) bool$`
	}},
	{Pointed{}, func(ctx context.Context) error {
		return event.Dispatch(ctx, Pointed{ID: 1}) // want `the framework never calls the BroadcastWith method of method\.Pointed, since it has a pointer receiver and the event is a value, so every subscriber receives the whole event as JSON, not what the method returns: give the method a value receiver$` `the BroadcastWhen method of method\.Pointed, since it has a pointer receiver and the event is a value, so the event is broadcast each time: ` `the BroadcastAs method of method\.Pointed, since it has a pointer receiver ` `the BroadcastVia method of method\.Pointed, since it has a pointer receiver ` `the BroadcastNow method of method\.Pointed, since it has a pointer receiver ` `the BroadcastQueue method of method\.Pointed, since it has a pointer receiver ` `the BroadcastProps method of method\.Pointed, since it has a pointer receiver ` `the AtDispatch method of method\.Pointed, since it has a pointer receiver and the event is a value, so inside a transaction, its listeners wait for the commit: give the method a value receiver$`
	}},
	{&Pointed{}, func(ctx context.Context) error { return event.Dispatch(ctx, &Pointed{ID: 1}) }},
	{Kept{}, func(ctx context.Context) error { return event.Dispatch(ctx, Kept{}) }},
	{Mixed{}, func(ctx context.Context) error {
		return event.Dispatch(ctx, Mixed{Mixin{ID: 1}}) // want `the framework never calls the BroadcastWith method of method\.Mixed, since it has another signature, so every subscriber receives the whole event as JSON, not what the method returns: declare the BroadcastWith method of method\.Mixin as BroadcastWith\(\) any$`
	}},
	{Hidden{}, func(ctx context.Context) error {
		return event.Dispatch(ctx, Hidden{ID: 1}) // want `the framework never calls the BroadcastOn method of method\.Hidden, since it has a pointer receiver and the event is a value, so a dispatch doesn't broadcast the event: give the method a value receiver$`
	}},
	{Single{}, func(ctx context.Context) error {
		return event.Dispatch(ctx, Single{ID: 1}) // want `the framework never calls the BroadcastOn method of method\.Single, since it has another signature, so a dispatch doesn't broadcast the event: declare it as BroadcastOn\(\) \[\]broadcast\.Channel$`
	}},
	{&Failing{}, func(ctx context.Context) error {
		return event.Dispatch(ctx, &Failing{ID: 1}) // want `the framework never calls the BroadcastOn method of method\.Failing, since it has another signature, so a dispatch doesn't broadcast the event: declare it as BroadcastOn\(\) \[\]broadcast\.Channel$`
	}},
	{Late{}, func(ctx context.Context) error {
		return (*event.Dispatcher).Dispatch(event.New(nil), ctx, Late{ID: 1}) // want `the framework never calls the AtDispatch method of method\.Late, since it has another signature, so inside a transaction, its listeners wait for the commit: declare it as AtDispatch\(\) bool$`
	}},
	{Renamed{}, func(ctx context.Context) error {
		return broadcast.From(ctx).Event(ctx, Renamed{ID: 1}) // want `the framework never calls the BroadcastAs method of method\.Renamed, since it has a pointer receiver and the event is a value, so the event is broadcast under the name of its type: give the method a value receiver$`
	}},
	{Listed{}, func(ctx context.Context) error {
		return event.Dispatch(ctx, Listed{Titled{ID: 1}}) // want `the framework never calls the BroadcastAs method of method\.Listed, since it has a pointer receiver and the event is a value, so the event is broadcast under the name of its type: give the BroadcastAs method of method\.Titled a value receiver$`
	}},
	{Fused{}, func(ctx context.Context) error {
		return event.Dispatch(ctx, Fused{}) // want `the framework never calls the BroadcastVia method of method\.Fused, since it has another signature, so the event doesn't choose its connection: declare BroadcastVia\(\) string on method\.Fused$`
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
		return laravel.ListenQueued(func(e Placed) Receipt { return Receipt(e) }) // want `the framework never calls the ShouldQueue method of method\.Receipt, since it has another signature, so the listener queues a job for every event: declare it as ShouldQueue\(\) bool$`
	},
	func() laravel.Listener {
		return laravel.ListenQueued(func(e Placed) Invoice { return Invoice(e) }).Connection("sync") // want `the framework never calls the ShouldQueue method of method\.Invoice, since it has another signature, so the listener queues a job for every event: declare it as ShouldQueue\(\) bool$`
	},
	func() laravel.Listener {
		return laravel.ListenQueued(func(e Placed) Parcel { return Parcel(e) }) // want `the framework never calls the ShouldQueue method of method\.Parcel, since it has a pointer receiver and the job is a value, so the listener queues a job for every event: give the method a value receiver$`
	},
	func() laravel.Listener { return laravel.ListenQueued(func(e Placed) Label { return Label(e) }) },
}
