package answered

import (
	"iter"
	"slices"
	"time"

	"go.laravel.com/head"
	"go.laravel.com/web"
)

// A Waits streams its durations.
type Waits = iter.Seq2[time.Duration, error]

// A Range has the fields of the struct that it embeds.
type Range struct {
	Typed
	Places int
}

func forward[T any](v T) *web.Response { return web.JSON(v) }

// Unsure are responses that may be written, or whose mistake isn't read.
func Unsure(r *web.Request, value any, waits Waits, data []byte, stats chan *Stats) {
	_ = forward(Stats{})
	_ = web.JSON(value)
	// The key names a field of the embedded struct.
	_ = web.JSON(Range{By: named{took: time.Second}, Places: 1})
	_ = web.JSON(<-stats)
	_ = web.StreamJSON(one(value))
	_ = web.StreamJSON[time.Duration](waits) // want `every stream of time\.Duration fails, since`

	_ = web.Events(slices.Values([]web.Event{
		{},
		{Data: nil},
		{Data: data},
		{Data: web.Partial{View: "a", Data: Plain{}}},
		{"stats", false, Plain{}, ""},
		{"stats", false, Stats{}, ""}, // want `every event with the data answered\.Stats fails, since`
	}))
	_ = []head.Schema{Posting{}}
	_ = head.Head{Schemas: []head.Schema{
		1: Posting{}, // want `every render of a head with the schema answered\.Posting fails, since`
		0: Place{},
	}}
	_ = &head.Head{Schemas: schemas()}
	_ = []*head.Head{{Schemas: []head.Schema{Posting{}}}} // want `every render of a head with the schema answered\.Posting fails, since`
	_ = []web.Event(nil)

	// A function of the program may send another event in place of the one that it gets.
	_ = []*web.Event{{Data: Stats{}}}
	event := web.Event{Data: Stats{}}
	_ = web.Events(slices.Values(rewritten(web.Event{Data: Stats{}}, event)))
	_ = web.Events(mapped(func(yield func(web.Event) bool) { yield(web.Event{Data: Stats{}}) }))
	_ = web.Events(func(yield func(web.Event) bool) {
		send := func(event web.Event) bool {
			event.Data = "a"

			return yield(event)
		}
		send(web.Event{Data: Stats{}})
		func(web.Event) {}(web.Event{Data: Stats{}})
		func(yield func(web.Event) bool) { yield(web.Event{Data: Stats{}}) }(send)
		_ = [1]web.Event{{Data: Stats{}}}
		if !yield(web.Event{Data: Stats{}}) { // want `every event with the data answered\.Stats fails, since`
			return
		}
	})
	_ = web.StreamEvents(func(send func(web.Event) error) error {
		for range 2 {
			if err := send(web.Event{Data: Stats{}}); err != nil { // want `every event with the data answered\.Stats fails, since`
				return err
			}
		}

		return nil
	})
	_ = web.EventStream{
		Stream: func(send func(web.Event) error) error {
			return send((web.Event{Data: Stats{}})) // want `every event with the data answered\.Stats fails, since`
		},
		End: &web.Event{Data: Stats{}}, // want `every event with the data answered\.Stats fails, since`
	}
}

func schemas() []head.Schema { return nil }

func rewritten(events ...web.Event) []web.Event {
	for i := range events {
		events[i].Data = "a"
	}

	return events
}

func mapped(events iter.Seq[web.Event]) iter.Seq[web.Event] {
	return func(yield func(web.Event) bool) {
		for event := range events {
			event.Data = "a"
			if !yield(event) {
				return
			}
		}
	}
}

type named struct{ took time.Duration }

func (named) Name() string { return "" }
