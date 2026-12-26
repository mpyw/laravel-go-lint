// Package answered holds the cases of what a response writes as JSON.
package answered

import (
	"errors"
	"iter"
	"slices"
	"sync"
	"time"

	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"example.com/app/json/cases"
)

// A Stats is a value.
type Stats struct{ Took time.Duration }

// A Plain is one that encodes.
type Plain struct{ Seconds int64 }

// A Locked has nothing to encode.
type Locked struct{ mu sync.Mutex }

// A Namer names, and is never read back.
type Namer interface{ Name() string }

// A Named is one.
type Named struct{ Value string }

// Name returns the name.
func (n Named) Name() string { return n.Value }

// A Typed has one.
type Typed struct{ By Namer }

// A Posting is a schema.
type Posting struct{ Open time.Duration }

// SchemaType is its type.
func (Posting) SchemaType() string { return "JobPosting" }

// A Place is one that encodes.
type Place struct{ Name string }

// SchemaType is its type.
func (Place) SchemaType() string { return "Place" }

func answer(res *web.Response) (*web.Response, error) { return res, nil }

func one[T any](v T) iter.Seq2[T, error] {
	return func(yield func(T, error) bool) { yield(v, nil) }
}

func rendered(r *web.Request, h head.Head) (*web.Response, error) {
	_, err := head.Render(r, h)

	return nil, err
}

func flashed(r *web.Request, value any) (*web.Response, error) {
	if value == nil {
		return nil, errors.New("nothing to flash")
	}
	inertia.Flash(r, "status", value)

	return nil, nil
}

// Cases are what the oracle runs.
var Cases = []cases.Case{
	{Fails: "web: encoding a JSON response", Run: func(r *web.Request) (*web.Response, error) {
		return answer(web.JSON(Stats{})) // want `every response with answered\.Stats fails, since encoding/json/v2 can't encode its field Took of type time\.Duration: use an int64 instead, such as a number of seconds$`
	}},
	{Fails: "web: encoding a JSON response", Run: func(r *web.Request) (*web.Response, error) {
		return answer(web.Created(&Stats{})) // want `every response with \*answered\.Stats fails, since`
	}},
	{Fails: "web: encoding a JSON response", Run: func(r *web.Request) (*web.Response, error) {
		return answer(web.JSON(map[string]any{"elapsed": time.Since(time.Now()), "ok": true})) // want `this response with map\[string\]interface \{\} fails, since encoding/json/v2 can't encode its element \["elapsed"\] of type time\.Duration: use an int64 instead, such as a number of seconds$`
	}},
	{Fails: "web: encoding a JSON response", Run: func(r *web.Request) (*web.Response, error) {
		return answer(web.JSON(Locked{})) // want `every response with answered\.Locked fails, since encoding/json/v2 can't encode it \(Go struct has no exported fields\): take the field mu out$`
	}},
	{Fails: "web: encoding a JSON stream's item", Run: func(r *web.Request) (*web.Response, error) {
		return answer(web.StreamJSON(one(Stats{}))) // want `every stream of answered\.Stats fails, since`
	}},
	{Fails: "web: encoding a JSON stream's item", Run: func(r *web.Request) (*web.Response, error) {
		return answer(web.JSONStream[time.Duration]{Items: one(time.Second), Key: "waits"}.Response()) // want `every stream of time\.Duration fails, since`
	}},
	{Fails: "web: encoding an event's data", Run: func(r *web.Request) (*web.Response, error) {
		return answer(web.Events(slices.Values([]web.Event{
			{Name: "stats", Data: Stats{}}, // want `every event with the data answered\.Stats fails, since`
		})))
	}},
	{Fails: "inertia.Flash: the", Run: func(r *web.Request) (*web.Response, error) {
		inertia.Flash(r, "status", Stats{}) // want `every flash of answered\.Stats panics, since encoding/json/v2 can't encode its field Took of type time\.Duration: use an int64 instead, such as a number of seconds$`

		return nil, nil
	}},
	{Fails: "head: the JobPosting schema can't encode as JSON", Run: func(r *web.Request) (*web.Response, error) {
		return rendered(r, head.Head{Schemas: []head.Schema{Posting{}}}) // want `every render of a head with the schema answered\.Posting fails, since`
	}},
	{Run: func(r *web.Request) (*web.Response, error) { return answer(web.JSON(Plain{1})) }},
	{Run: func(r *web.Request) (*web.Response, error) {
		// A response is never read back, so an interface with methods is right.
		return answer(web.JSON(Typed{By: Named{"a"}}))
	}},
	{Run: func(r *web.Request) (*web.Response, error) { return answer(web.StreamJSON(one[any](Plain{}))) }},
	{Run: func(r *web.Request) (*web.Response, error) {
		// A string is written as it is, and a partial as its view.
		return answer(web.Events(slices.Values([]web.Event{{Data: "a"}})))
	}},
	{Run: func(r *web.Request) (*web.Response, error) {
		return answer(web.Events(mapped(slices.Values([]web.Event{{Data: Stats{}}}))))
	}},
	{Run: func(r *web.Request) (*web.Response, error) { return flashed(r, Plain{1}) }},
	{Run: func(r *web.Request) (*web.Response, error) {
		return rendered(r, head.Head{Schemas: []head.Schema{Place{"a"}}})
	}},
}
