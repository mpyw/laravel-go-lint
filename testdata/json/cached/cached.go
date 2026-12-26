// Package cached holds the cases of what go.laravel.com/cache stores.
package cached

import (
	"context"
	"errors"
	"strconv"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/web"

	"example.com/app/json/cases"
)

// ErrRanAgain is what a case returns when the cache didn't give back what it stored.
var ErrRanAgain = errors.New("the cache ran the function again")

// ErrLost is what a case returns when the cache gave back less than it was given.
var ErrLost = errors.New("the cache lost a value")

// A Report is a value.
type Report struct {
	ID   int64
	Took time.Duration
}

// A Summary is one that encodes.
type Summary struct {
	ID int64
	At time.Time
}

// A Level encodes itself as text, and has no method to decode itself.
type Level int

// MarshalText writes the number.
func (l Level) MarshalText() ([]byte, error) { return []byte(strconv.Itoa(int(l))), nil }

// A Namer names.
type Namer interface{ Name() string }

// A Named is one.
type Named struct{ Value string }

// Name returns the name.
func (n Named) Name() string { return n.Value }

// A Page has a field that isn't exported.
type Page struct {
	ID    int64
	title string
}

// runs counts what the functions of Remember ran.
var runs int

func report(context.Context) (Report, error) { return Report{}, nil }

func level(context.Context) (Level, error) {
	runs++

	return 1, nil
}

func namer(context.Context) (Namer, error) {
	runs++

	return Named{"a"}, nil
}

func done(err error) (*web.Response, error) { return nil, err }

// twice remembers a value, and then asks for it again, which mustn't run the
// function.
func twice[T any](r *web.Request, key string, fn func() T) error {
	runs := 0
	for range 2 {
		if _, err := cache.Remember(r, key, time.Hour, func(context.Context) (T, error) {
			runs++

			return fn(), nil
		}); err != nil {
			return err
		}
	}
	if runs != 1 {
		return ErrRanAgain
	}

	return nil
}

// Cases are what the oracle runs.
var Cases = []cases.Case{
	{Fails: "cache: encoding the value of", Run: func(r *web.Request) (*web.Response, error) {
		return done(cache.Put(r, "report", Report{ID: 1}, time.Hour)) // want `every caching of cached\.Report fails, since encoding/json/v2 can't encode its field Took of type time\.Duration: use an int64 instead, such as a number of seconds$`
	}},
	{Fails: "cache: encoding the value of", Run: func(r *web.Request) (*web.Response, error) {
		_, err := cache.Add(r, "report", &Report{ID: 1}, time.Hour) // want `every caching of \*cached\.Report fails, since`

		return done(err)
	}},
	{Fails: "cache: encoding the value of", Run: func(r *web.Request) (*web.Response, error) {
		_, err := cache.CompareAndSwap(r, "took", nil, time.Second, time.Hour) // want `every caching of time\.Duration fails, since encoding/json/v2 can't encode it: use an int64 instead, such as a number of seconds$`

		return done(err)
	}},
	{Fails: "cache: encoding the value of", Run: func(r *web.Request) (*web.Response, error) {
		return done(cache.From(r).Put(r, "done", make(chan int), time.Hour)) // want `every caching of chan int fails, since encoding/json/v2 can't encode it \(JSON has no form for a chan\)`
	}},
	{Fails: "cache: encoding the value of", Run: func(r *web.Request) (*web.Response, error) {
		return done(cache.PutMany(r, map[string]any{
			"wait": time.Second, // want `every caching of time\.Duration fails, since`
			"id":   1,
		}, time.Hour))
	}},
	{Fails: "cache: encoding the value of", Run: func(r *web.Request) (*web.Response, error) {
		return done(cache.Put(r, "stats", map[string]any{"took": time.Second}, time.Hour)) // want `this caching of map\[string\]interface \{\} fails, since encoding/json/v2 can't encode its element \["took"\] of type time\.Duration: use an int64 instead, such as a number of seconds$`
	}},
	{Fails: "cache: encoding the value of", Run: func(r *web.Request) (*web.Response, error) {
		_, err := cache.Remember(r, "report", time.Hour, report) // want `every caching of cached\.Report fails, since`

		return done(err)
	}},
	{Fails: ErrRanAgain.Error(), Run: func(r *web.Request) (*web.Response, error) {
		runs = 0
		for range 2 {
			if _, err := cache.Remember(r, "level", time.Hour, level); err != nil { // want `the cache never gives cached\.Level back, since encoding/json/v2 can't decode it from the text that its own method writes: give cached\.Level an UnmarshalText method$`
				return done(err)
			}
		}
		if runs != 1 {
			return done(ErrRanAgain)
		}

		return done(nil)
	}},
	{Fails: ErrRanAgain.Error(), Run: func(r *web.Request) (*web.Response, error) {
		runs = 0
		for range 2 {
			if _, err := cache.Flexible(r, "namer", time.Minute, time.Hour, namer); err != nil { // want `the cache never gives a cached\.Namer back, unless it is nil, since encoding/json/v2 can't decode it, an interface with methods: use a type that isn't an interface$`
				return done(err)
			}
		}
		if runs != 1 {
			return done(ErrRanAgain)
		}

		return done(nil)
	}},
	{Fails: "isn't a", Run: func(r *web.Request) (*web.Response, error) {
		if err := cache.Put(r, "name", Named{"a"}, time.Hour); err != nil {
			return done(err)
		}
		_, _, err := cache.Get[Namer](r, "name") // want `every read of a stored cached\.Namer fails, since encoding/json/v2 can't decode it, an interface with methods: read it as the type that was stored$`

		return done(err)
	}},
	{Fails: "isn't a", Run: func(r *web.Request) (*web.Response, error) {
		if err := cache.Put(r, "count", 3, time.Hour); err != nil {
			return done(err)
		}
		_, _, err := cache.Pull[time.Duration](r, "count") // want `every read of a stored time\.Duration fails, since encoding/json/v2 can't decode it \(no default representation\): read it as an int64, and store it as one$`

		return done(err)
	}},
	{Run: func(r *web.Request) (*web.Response, error) {
		return done(cache.Put(r, "summary", Summary{ID: 1, At: time.Now()}, time.Hour))
	}},
	{Run: func(r *web.Request) (*web.Response, error) {
		// Nothing is stored for a lifetime of nothing.
		return done(cache.Put(r, "report", Report{}, 0))
	}},
	{Run: func(r *web.Request) (*web.Response, error) {
		return done(twice(r, "summary", func() Summary { return Summary{ID: 1} }))
	}},
	{Run: func(r *web.Request) (*web.Response, error) {
		// What is stored may be read as another type than it was stored as.
		if err := cache.Put(r, "level", Level(1), time.Hour); err != nil {
			return done(err)
		}
		_, _, err := cache.Get[string](r, "level")

		return done(err)
	}},
	{Run: func(r *web.Request) (*web.Response, error) {
		// The counter is stored as a number, which a Level is read from.
		if _, err := cache.IncrementOrAdd(r, "level", 3, time.Hour); err != nil {
			return done(err)
		}
		stored, _, err := cache.Get[Level](r, "level")
		if err == nil && stored != 3 {
			err = ErrLost
		}

		return done(err)
	}},
	{Run: func(r *web.Request) (*web.Response, error) {
		if _, err := cache.IncrementOrAdd(r, "level", 3, time.Hour); err != nil {
			return done(err)
		}
		if _, err := cache.Many[Level](r, "level"); err != nil {
			return done(err)
		}
		stored, _, err := cache.Pull[Level](r, "level")
		if err == nil && stored != 3 {
			err = ErrLost
		}

		return done(err)
	}},
	{Run: func(r *web.Request) (*web.Response, error) {
		var value any = Summary{}

		return done(cache.Put(r, "any", value, time.Hour))
	}},
}
