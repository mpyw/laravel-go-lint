// Package broadcasted holds the cases of the payloads of broadcast events.
package broadcasted

import (
	"time"

	"go.laravel.com/broadcast"
	"go.laravel.com/event"
	"go.laravel.com/web"

	"example.com/app/json/cases"
)

func channels() []broadcast.Channel { return []broadcast.Channel{broadcast.Public("orders")} }

// A Shipped is the payload of its broadcast.
type Shipped struct{ Took time.Duration }

// BroadcastOn returns the channels.
func (Shipped) BroadcastOn() []broadcast.Channel { return channels() }

// A Progress gives another payload.
type Progress struct{ Took time.Duration }

// BroadcastOn returns the channels.
func (Progress) BroadcastOn() []broadcast.Channel { return channels() }

// BroadcastWith returns the payload.
func (p Progress) BroadcastWith() any {
	return map[string]any{"took": p.Took} // want `this broadcast of map\[string\]interface \{\} fails, since encoding/json/v2 can't encode its element \["took"\] of type time\.Duration: use an int64 instead, such as a number of seconds$`
}

// A Live has props.
type Live struct{ ID int64 }

// BroadcastOn returns the channels.
func (Live) BroadcastOn() []broadcast.Channel { return channels() }

// BroadcastProps returns the props.
func (Live) BroadcastProps() any {
	return map[string]any{"elapsed": time.Second} // want `this broadcast of map\[string\]interface \{\} fails, since`
}

// A Finished gives a payload that encodes.
type Finished struct{ Took time.Duration }

// BroadcastOn returns the channels.
func (Finished) BroadcastOn() []broadcast.Channel { return channels() }

// BroadcastWith leaves the field out.
func (f Finished) BroadcastWith() any { return map[string]any{"seconds": int64(f.Took.Seconds())} }

// A Quiet isn't broadcast.
type Quiet struct{ Took time.Duration }

func sent(r *web.Request, e broadcast.Event) (*web.Response, error) {
	return nil, broadcast.From(r).Event(r, e)
}

// Cases are what the oracle runs.
var Cases = []cases.Case{
	{Fails: "doesn't encode as JSON", Run: func(r *web.Request) (*web.Response, error) {
		return nil, broadcast.From(r).Event(r, Shipped{}) // want `every broadcast of broadcasted\.Shipped fails, since encoding/json/v2 can't encode its field Took of type time\.Duration: use an int64 instead, such as a number of seconds$`
	}},
	{Fails: "doesn't encode as JSON", Run: func(r *web.Request) (*web.Response, error) {
		return nil, event.Dispatch(r, &Shipped{}) // want `every broadcast of \*broadcasted\.Shipped fails, since`
	}},
	{Fails: "doesn't encode as JSON", At: Progress.BroadcastWith, Run: func(r *web.Request) (*web.Response, error) {
		return nil, broadcast.From(r).Event(r, Progress{})
	}},
	{Fails: "don't encode as JSON", At: Live.BroadcastProps, Run: func(r *web.Request) (*web.Response, error) {
		return sent(r, Live{})
	}},
	{Run: func(r *web.Request) (*web.Response, error) { return nil, broadcast.From(r).Event(r, Finished{}) }},
	{Run: func(r *web.Request) (*web.Response, error) { return nil, event.Dispatch(r, Quiet{}) }},
}
