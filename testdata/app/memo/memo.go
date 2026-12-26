// Package memo holds functions of laravel.Once that are called where they are made.
package memo

import (
	"context"

	"go.laravel.com"
)

// Counted is how often the values have been computed.
var Counted int

func count(context.Context) (int, error) {
	Counted++

	return Counted, nil
}

func countFor(context.Context, string) (int, error) {
	Counted++

	return Counted, nil
}

var shared = laravel.Once(count)

var sharedFor = laravel.OnceFor(countFor)

// Cases each ask for the value once.
var Cases = []func(context.Context) error{
	func(ctx context.Context) error {
		_, err := laravel.Once(count)(ctx) // want `this function runs each time, since every call of laravel\.Once makes a new memo$`

		return err
	},
	func(ctx context.Context) error {
		_, err := (laravel.OnceFor[string, int](countFor))(ctx, "a") // want `this function runs each time, since every call of laravel\.OnceFor makes a new memo$`

		return err
	},
	func(ctx context.Context) error {
		n := 1
		_, err := laravel.Once(func(ctx context.Context) (int, error) { // want `this function runs each time, since every call of laravel\.Once makes a new memo$`
			_, err := count(ctx)

			return n, err
		})(ctx)

		return err
	},
	func(ctx context.Context) error {
		_, err := shared(ctx)

		return err
	},
	func(ctx context.Context) error {
		_, err := sharedFor(ctx, "a")

		return err
	},
}

// Stored keeps the function, so it may be called again.
func Stored(ctx context.Context) error {
	once := laravel.Once(count)
	if _, err := once(ctx); err != nil {
		return err
	}
	_, err := once(ctx)

	return err
}

type maker struct {
	of func(func(context.Context) (int, error)) func(context.Context) (int, error)
}

// pick gives the function that it was given.
func pick() func(context.Context) (int, error) { return shared }

// Picked calls what another function returns.
func Picked(ctx context.Context) error {
	_, err := pick()(ctx)

	return err
}

// Held calls the function through a field, which may hold another maker.
func Held(ctx context.Context) error {
	m := maker{laravel.Once[int]}
	_, err := m.of(count)(ctx)

	return err
}
