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

func forward[T any](v T) *web.Response { return web.JSON(v) }

// Unsure are responses that may be written, or whose mistake isn't read.
func Unsure(r *web.Request, value any, waits Waits, data []byte, stats chan *Stats) {
	_ = forward(Stats{})
	_ = web.JSON(value)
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
	_ = []*web.Event{
		{Data: Stats{}}, // want `every event with the data answered\.Stats fails, since`
	}
	_ = []head.Schema{
		1: Posting{}, // want `every render of a head with the schema answered\.Posting fails, since`
		0: Place{},
	}
	_ = []web.Event(nil)
}
