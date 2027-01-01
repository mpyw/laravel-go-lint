package method

import (
	"context"
	"time"

	"go.laravel.com"
	"go.laravel.com/broadcast"
	"go.laravel.com/event"
	"go.laravel.com/queue"
)

// The oracle runs nothing of this file. But for the event of Unnamed, none here has a
// report: the analyzer isn't sure of it, or the type is no event of the framework's.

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

// A Relayed has a method that the package calls itself.
type Relayed[T any] struct{ Value T }

// AtDispatch asks the package's own dispatch.
func (Relayed[T]) AtDispatch(ctx context.Context) bool { return ctx.Err() == nil }

func relay(ctx context.Context, e Relayed[int]) error {
	if !e.AtDispatch(ctx) {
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

// A Typed has a method with a type parameter, which reflect doesn't list.
type Typed struct{ ID int64 }

// BroadcastOn gives the event's channels.
func (Typed) BroadcastOn() []broadcast.Channel { return orders() }

// BroadcastAs isn't the framework's.
func (Typed) BroadcastAs[T any]() string { return "typed" }

// Local dispatches an event of a type in a generic function, whose text isn't known.
func Local[T any](ctx context.Context) error {
	type local struct{ Shared }

	return event.Dispatch(ctx, local{})
}

// A Direct goes to a broadcaster only, which reads no AtDispatch.
type Direct struct{ ID int64 }

// BroadcastOn gives the event's channels.
func (Direct) BroadcastOn() []broadcast.Channel { return orders() }

// AtDispatch asks for its listeners at once.
func (*Direct) AtDispatch() bool { return true }

// A Heard has a listener that queues no job of a known type.
type Heard interface {
	queue.Job
	ShouldQueue() error
}

// An Eager is an event of an unknown type.
type Eager interface{ AtDispatch() }

func next() (context.Context, any) { return nil, Pointed{} }

func send[T any](ctx context.Context, e T) error { return event.Dispatch(ctx, e) }

func queued[J queue.Job](job func(Placed) J) laravel.Listener { return laravel.ListenQueued(job) }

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
		event.Dispatch(ctx, Timed{}),
		event.Dispatch(ctx, Shipped{}), // so has that of this type
		event.Dispatch(ctx, Numbered{}),
		relay(ctx, Relayed[int]{}),
		event.Dispatch(ctx, Stamped{}),
		event.Dispatch(ctx, Typed{}),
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
	return event.Dispatch(ctx, struct{ Asker }{}) // want `in a transaction, the listeners of struct\{method\.Asker\} wait for the commit, since its AtDispatch method has the wrong signature$`
}

// An Asker is the type of an interface without a name.
type Asker = interface{ AtDispatch() (bool, error) }
