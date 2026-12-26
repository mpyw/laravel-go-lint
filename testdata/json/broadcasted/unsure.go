package broadcasted

import (
	"time"

	"go.laravel.com/broadcast"
	"go.laravel.com/event"
	"go.laravel.com/web"
)

// A Pointed is broadcast only as a pointer, since its methods have pointer receivers.
type Pointed struct{ Took time.Duration }

// BroadcastOn returns the channels.
func (*Pointed) BroadcastOn() []broadcast.Channel { return channels() }

// BroadcastWith returns the payload.
func (p *Pointed) BroadcastWith() any {
	seconds := func() any { return p.Took }
	_ = seconds

	return map[string]any{"took": p.Took} // want `this broadcast of map\[string\]interface \{\} fails, since`
}

// A Mixed is broadcast as a value too, which doesn't have its BroadcastWith.
type Mixed struct{ Seconds int64 }

// BroadcastOn returns the channels.
func (Mixed) BroadcastOn() []broadcast.Channel { return channels() }

// BroadcastWith is a method of *Mixed alone.
func (*Mixed) BroadcastWith() any { return time.Second }

// A Silent isn't an event.
type Silent struct{}

// BroadcastWith returns no payload of a broadcast.
func (Silent) BroadcastWith() any { return time.Second }

// A Shaped has a method of another kind.
type Shaped struct{}

// BroadcastOn returns the channels.
func (Shaped) BroadcastOn() []broadcast.Channel { return channels() }

// BroadcastProps returns no payload that the framework reads.
func (Shaped) BroadcastProps() time.Duration { return time.Second }

// Unsure are broadcasts that may be written, or whose mistake isn't read.
func Unsure(r *web.Request, e broadcast.Event) {
	_ = broadcast.From(r).Event(r, e)
	_ = event.Dispatch(r, Shaped{})
}
