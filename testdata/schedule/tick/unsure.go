package tick

import (
	"context"
	"time"

	"go.laravel.com"
)

// These may hold nil, or a value the framework rejects.
var (
	run    func(context.Context) error
	ticks  = []laravel.Tick{{Name: "a"}}
	held   = laravel.Options{Ticks: []laravel.Tick{{Name: "a"}}}
	nilRun = (func(context.Context) error)(nil)
)

func pick() func(context.Context) error { return nil }

func work[T any](context.Context) error { return nil }

func two() (laravel.Tick, laravel.Tick) { return later, later }

func fix(o laravel.Options) laravel.Options {
	o.Ticks = nil

	return o
}

// Unsure are ticks whose first problem the analyzer can't tell, so it is
// silent. The oracle doesn't run them: the framework rejects most, with a
// problem that depends on the values the analyzer can't read.
var Unsure = []func() laravel.Options{
	// The first tick may have the name of the ones after it. Then their
	// first problem is the name, not the one the analyzer reads.
	func() laravel.Options {
		return laravel.Options{Ticks: []laravel.Tick{
			{Name: name, Every: time.Second, Run: flush},
			{Name: "a", Every: time.Second},
			{Name: "b", Run: flush},
			{Name: "c", Every: time.Second, Jitter: time.Second, Run: flush},
		}}
	},
	func() laravel.Options {
		return laravel.Options{Ticks: []laravel.Tick{later, {Name: "later", Every: time.Second}}}
	},
	// Name isn't a constant, or isn't valid UTF-8, and the message holds it.
	func() laravel.Options {
		return laravel.Options{Ticks: []laravel.Tick{{Name: name}, {Name: name}, {Name: "\xff"}}}
	},
	// Run may be nil, which comes before the interval and the jitter.
	func() laravel.Options {
		return laravel.Options{Ticks: []laravel.Tick{
			{Name: "a", Every: time.Second, Run: run},
			{Name: "b", Run: run},
			{Name: "c", Run: pick()},
			{Name: "d", Run: nilRun},
			{Name: "e", Run: (func(context.Context) error)(nil)},
			{Name: "f", Run: work[int]},
		}}
	},
	// Every may be zero, which comes before the jitter, and the jitter's
	// message holds both.
	func() laravel.Options {
		return laravel.Options{Ticks: []laravel.Tick{
			{Name: "a", Every: every, Run: flush},
			{Name: "b", Every: every, Jitter: -1, Run: flush},
			{Name: "c", Every: time.Second, Jitter: every, Run: flush},
		}}
	},
	// A tick with an index may come before the ones above it, and may
	// leave out ticks, which then have no name.
	func() laravel.Options {
		return laravel.Options{Ticks: []laravel.Tick{2: {Name: "a"}, {Name: "b"}, 0: {Name: "b", Every: time.Second, Run: flush}}}
	},
	// The list, or the options, isn't a literal where laravel.New gets it.
	func() laravel.Options { return laravel.Options{Ticks: ticks} },
	func() laravel.Options { return laravel.Options{Ticks: append([]laravel.Tick{{Name: "a"}}, later)} },
	func() laravel.Options { return held },
	func() laravel.Options { return fix(laravel.Options{Ticks: []laravel.Tick{{Name: "a"}}}) },
	func() laravel.Options {
		o := laravel.Options{Ticks: []laravel.Tick{{Name: "a", Every: time.Second}}}
		o.Ticks[0].Run = flush

		return o
	},
	func() laravel.Options {
		var o laravel.Options
		o.Ticks = []laravel.Tick{{Name: "a"}}

		return o
	},
}

// UnsureRegisters are calls of Registrar.Ticks that the analyzer leaves
// alone: with ticks it can't read, of another method, on a registrar that
// nothing shows laravel.New reads, and in a closure, which may run after
// laravel.New has checked the ticks. The oracle doesn't run them.
var UnsureRegisters = []func(*laravel.Registrar) error{
	func(app *laravel.Registrar) error {
		app.Ticks(ticks...)
		app.Ticks(two())
		app.Jobs(Counts{})
		flush(context.Background())
		new(laravel.Registrar).Ticks(laravel.Tick{Name: "a"})
		return nil
	},
	func(app *laravel.Registrar) error {
		func() { app.Ticks(laravel.Tick{Name: "a"}) }()
		return nil
	},
	func(app *laravel.Registrar) error {
		app = new(laravel.Registrar)
		app.Ticks(laravel.Tick{Name: "a"})
		return nil
	},
	func(app *laravel.Registrar) error {
		other := app
		other.Ticks(laravel.Tick{Name: "a"})
		return nil
	},
}

// add isn't shaped as a Register function, so nothing shows that
// laravel.New reads the registrar it receives.
func add(app *laravel.Registrar) {
	app.Ticks(laravel.Tick{Name: "a"})
}

func addAll(app *laravel.Registrar) int {
	app.Ticks(laravel.Tick{Name: "a"})

	return 0
}

func addNamed(app *laravel.Registrar, name string) error {
	app.Ticks(laravel.Tick{Name: "a"})

	return nil
}
