// Package sessioned holds the cases of what a session and crypt write as JSON.
package sessioned

import (
	"sync"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/web"

	"example.com/app/json/cases"
)

// A Cart has nothing to encode.
type Cart struct {
	mu    sync.Mutex
	items int
}

// A Visit is a value.
type Visit struct{ Stayed time.Duration }

// A Plain is one that encodes.
type Plain struct{ Seconds int64 }

func none() (*web.Response, error) { return nil, nil }

// Cases are what the oracle runs.
var Cases = []cases.Case{
	{Fails: "can't be stored", Run: func(r *web.Request) (*web.Response, error) {
		r.Session().Put("cart", Cart{items: 1}) // want `every session write of sessioned\.Cart panics, since encoding/json/v2 can't encode it \(Go struct has no exported fields\): export the field items$`

		return none()
	}},
	{Fails: "can't be stored", Run: func(r *web.Request) (*web.Response, error) {
		r.Session().Flash("visit", &Visit{}) // want `every session write of \*sessioned\.Visit panics, since`

		return none()
	}},
	{Fails: "can't be stored", Run: func(r *web.Request) (*web.Response, error) {
		r.Session().Now("stayed", time.Minute) // want `every session write of time\.Duration panics, since`

		return none()
	}},
	{Fails: "can't be stored", Run: func(r *web.Request) (*web.Response, error) {
		return web.Back().With("visit", Visit{}), nil // want `every session write of sessioned\.Visit panics, since encoding/json/v2 can't encode its field Stayed of type time\.Duration: use an int64 instead, such as a number of seconds$`
	}},
	{Fails: "crypt: couldn't serialize the data", Run: func(r *web.Request) (*web.Response, error) {
		_, err := crypt.Encrypt(r, Visit{}) // want `every encryption of sessioned\.Visit fails, since`

		return nil, err
	}},
	{Run: func(r *web.Request) (*web.Response, error) {
		r.Session().Put("plain", Plain{1})
		_, err := crypt.Encrypt(r, Plain{1})

		return nil, err
	}},
}
