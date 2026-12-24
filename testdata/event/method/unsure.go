package method

import (
	"context"
	"time"

	"go.laravel.com"
	"go.laravel.com/broadcast"
	"go.laravel.com/event"
)

// The oracle runs nothing of this file. But for Changed, no method here has a report:
// the analyzer isn't sure of it, or the type is no event of the framework's.

// A Changed is an event of any model.
type Changed[T any] struct{ Model T }

// BroadcastOn gives the event's channels.
func (Changed[T]) BroadcastOn() []broadcast.Channel { return orders() }

// BroadcastWith gives the payload.
func (Changed[T]) BroadcastWith() map[string]any { return nil } // want `the framework never calls the BroadcastWith method of method\.Changed\[T\], since it has another signature, so .*: declare it as BroadcastWith\(\) any$`

// A Report is never broadcast, so its methods are its own.
type Report struct{ ID int64 }

// BroadcastWith isn't the framework's.
func (Report) BroadcastWith() map[string]any { return nil }

// BroadcastAs isn't the framework's.
func (*Report) BroadcastAs() string { return "report" }

// BroadcastWith is no method.
func BroadcastWith() map[string]any { return nil }

// A Station gives the frequencies that it broadcasts on.
type Station struct{ ID int64 }

// BroadcastOn isn't the framework's.
func (Station) BroadcastOn() []float64 { return nil }

// A Shared has a payload that the package sends itself.
type Shared struct{ ID int64 }

// BroadcastOn gives the event's channels.
func (Shared) BroadcastOn() []broadcast.Channel { return orders() }

// BroadcastWith gives the payload.
func (e Shared) BroadcastWith() map[string]any { return map[string]any{"id": e.ID} }

// Send sends the payload.
func (e Shared) Send(ctx context.Context) error {
	return broadcast.Send(ctx, broadcast.Private("orders"), "shared", e.BroadcastWith())
}

// A Relayed has methods that the package calls itself.
type Relayed[T any] struct{ Value T }

// BroadcastOn gives the event's channels.
func (Relayed[T]) BroadcastOn() []broadcast.Channel { return orders() }

// BroadcastWith gives the payload.
func (e Relayed[T]) BroadcastWith() map[string]any { return map[string]any{"value": e.Value} }

// AtDispatch asks the package's own dispatch.
func (Relayed[T]) AtDispatch(ctx context.Context) bool { return ctx.Err() == nil }

func relay(ctx context.Context, e Relayed[int]) error {
	if !e.AtDispatch(ctx) || len(e.BroadcastWith()) == 0 {
		return nil
	}

	return event.Dispatch(ctx, e)
}

// A Timed and a Numbered know when they were dispatched, and a Stamped is told of it.
type (
	Timed    struct{ At time.Time }
	Numbered struct{ At time.Time }
	Stamped  struct{ At time.Time }
)

// AtDispatch gives the time in seconds.
func (e Numbered) AtDispatch() int64 { return e.At.Unix() }

// AtDispatch gives the time.
func (e Timed) AtDispatch() time.Time { return e.At }

// AtDispatch sets the time.
func (e *Stamped) AtDispatch(at time.Time) { e.At = at }

// A Direct goes to a broadcaster only, which reads no AtDispatch.
type Direct struct{ ID int64 }

// BroadcastOn gives the event's channels.
func (Direct) BroadcastOn() []broadcast.Channel { return orders() }

// AtDispatch asks for its listeners at once.
func (*Direct) AtDispatch() bool { return true }

// A Heard has a listener that queues no job of a known type.
type Heard interface{ ShouldQueue() error }

// An Eager is an event of an unknown type.
type Eager interface{ AtDispatch() }

func next() (context.Context, any) { return nil, Pointed{} }

func send[T any](ctx context.Context, e T) error { return event.Dispatch(ctx, e) }

func queued[J any](job func(Placed) J) laravel.Listener { return laravel.ListenQueued(job) }

func same[T any](v T) T { return v }

// Unsure gives the framework events that have no report.
func Unsure(ctx context.Context) error {
	var hidden any = Hidden{}
	var eager Eager = Shipped{}
	dispatch := event.Dispatch
	for _, err := range []error{
		event.Dispatch(ctx, hidden),
		event.Dispatch(ctx, eager),
		event.Dispatch(next()),
		dispatch(ctx, Hidden{}),
		send(ctx, Hidden{}),
		event.Dispatch(ctx, Pointed{}), // the first dispatch of the package has the reports
		event.Dispatch(ctx, Report{}),
		event.Dispatch(ctx, Station{}),
		event.Dispatch(ctx, Shared{}),
		event.Dispatch(ctx, Timed{}),
		event.Dispatch(ctx, Shipped{}), // the methods with another signature have the reports
		event.Dispatch(ctx, Numbered{}),
		relay(ctx, Relayed[int]{}),
		event.Dispatch(ctx, Stamped{}),
		event.Dispatch(ctx, same(Changed[int]{})),
		broadcast.From(ctx).Event(ctx, Direct{}),
	} {
		if err != nil {
			return err
		}
	}
	_ = []laravel.Listener{
		queued(func(e Placed) Parcel { return Parcel(e) }),
		laravel.ListenQueued(func(Placed) Heard { return Receipt{} }),
	}

	return nil
}

// Unnamed dispatches an event of a type without a name, whose method is of another one.
// No declaration can be changed, so the report has no fix.
func Unnamed(ctx context.Context) error {
	return event.Dispatch(ctx, struct{ Asker }{}) // want `the framework never calls the AtDispatch method of struct\{method\.Asker\}, since it has another signature, so inside a transaction, its listeners wait for the commit$`
}

// An Asker is the type of an interface without a name.
type Asker = interface{ AtDispatch() (bool, error) }
