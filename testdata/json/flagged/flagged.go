// Package flagged holds the cases of the flags of go.laravel.com/feature.
package flagged

import (
	"context"
	"errors"
	"time"

	"go.laravel.com/feature"
	"go.laravel.com/web"

	"example.com/app/json/cases"
)

// ErrResolvedAgain is what a case returns when a flag didn't keep its value.
var ErrResolvedAgain = errors.New("the feature was resolved again")

// A Limits is a value.
type Limits struct{ Window time.Duration }

// A Plain is one that encodes.
type Plain struct{ Seconds int64 }

// A Namer names.
type Namer interface{ Name() string }

// A Named is one.
type Named struct{ Value string }

// Name returns the name.
func (n Named) Name() string { return n.Value }

// runs counts what the resolvers ran.
var runs int

func limits(context.Context, feature.Global) (Limits, error) {
	runs++

	return Limits{time.Second}, nil
}

func window(context.Context, feature.Global) (time.Duration, error) {
	runs++

	return time.Second, nil
}

func namer(context.Context, feature.Global) (Namer, error) {
	runs++

	return Named{"a"}, nil
}

func plain(context.Context, feature.Global) (Plain, error) {
	runs++

	return Plain{1}, nil
}

// once checks flag, and reports whether it resolved the value once since the case
// started. A request keeps what it resolved, so a second one asks the store.
func once[V any](r *web.Request, flag *feature.Flag[feature.Global, V]) (*web.Response, error) {
	if _, err := feature.Value(r, flag); err != nil {
		return nil, err
	}
	if runs != 1 {
		return nil, ErrResolvedAgain
	}

	return nil, nil
}

func start() { runs = 0 }

var (
	limited  = limitsFlag()
	windowed = windowFlag()
	named    = namerFlag()
	kept     = plainFlag()
)

func limitsFlag() *feature.Flag[feature.Global, Limits] {
	return feature.Define("limits", limits) // want `every activation of a feature with a non-zero flagged\.Limits fails, since encoding/json/v2 can't encode its field Window of type time\.Duration: use an int64 instead, such as a number of seconds$`
}

func windowFlag() *feature.Flag[feature.Global, time.Duration] {
	return feature.Define[feature.Global, time.Duration]("window", window) // want `every activation of a feature with a non-zero time\.Duration fails, since`
}

func namerFlag() *feature.Flag[feature.Global, Namer] {
	return feature.Define("namer", namer) // want `the store never gives back a non-zero flagged\.Namer, since encoding/json/v2 can't decode it, an interface with methods: use a type that isn't an interface$`
}

func plainFlag() *feature.Flag[feature.Global, Plain] { return feature.Define("plain", plain) }

// twice checks flag two times, and reports whether it resolved the value once.
func twice[V any](r *web.Request, flag *feature.Flag[feature.Global, V]) (*web.Response, error) {
	runs = 0
	for range 2 {
		if _, err := feature.Value(r, flag); err != nil {
			return nil, err
		}
	}
	if runs != 1 {
		return nil, ErrResolvedAgain
	}

	return nil, nil
}

// Cases are what the oracle runs.
var Cases = []cases.Case{
	{Fails: "feature: encoding the value of", Start: start, At: limitsFlag, Flags: []feature.Definition{limited}, Run: func(r *web.Request) (*web.Response, error) {
		return once(r, limited)
	}},
	{Fails: "feature: encoding the value of", Start: start, At: windowFlag, Flags: []feature.Definition{windowed}, Run: func(r *web.Request) (*web.Response, error) {
		return once(r, windowed)
	}},
	{Fails: ErrResolvedAgain.Error(), Again: true, Start: start, At: namerFlag, Flags: []feature.Definition{named}, Run: func(r *web.Request) (*web.Response, error) {
		return once(r, named)
	}},
	{Again: true, Start: start, Flags: []feature.Definition{kept}, Run: func(r *web.Request) (*web.Response, error) {
		return once(r, kept)
	}},
}
