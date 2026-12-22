// Package tick holds the cases of laravel.Tick literals that the schedule
// analyzer checks. A case returns the options of an application, or
// registers the ticks of a package. The oracle builds an application of
// each case with laravel.New, and holds every error it gives a tick, in
// order, to the case's wants.
package tick

import (
	"context"
	"time"

	"go.laravel.com"
)

func flush(context.Context) error { return nil }

// Counts is a service whose method a tick runs.
type Counts struct{}

// Flush is a tick's work.
func (Counts) Flush(context.Context) error { return nil }

var counts Counts

// name, every, and later hold values that the framework accepts, which
// the analyzer can't read.
var (
	name  = "unread"
	every = time.Minute
	later = laravel.Tick{Name: "later", Every: time.Second, Run: flush}
)

// Options are the cases of Options.Ticks.
var Options = []func() laravel.Options{
	func() laravel.Options {
		return laravel.Options{Ticks: []laravel.Tick{
			{Name: "a", Every: time.Second, Run: flush},
			{Name: "b", Every: 10 * time.Second, Jitter: 9 * time.Second, Run: counts.Flush, RunOnShutdown: true},
			laravel.Tick{Name: "c", Every: 1, Jitter: 0, Run: func(context.Context) error { return nil }},
			(laravel.Tick{Name: "d", Every: 1.5 * 1e9, Run: (flush)}),
			{Name: name, Every: every, Run: flush},
			later,
		}}
	},
	// The first problem of each tick, in checkTicks's order.
	func() laravel.Options {
		return laravel.Options{Ticks: []laravel.Tick{
			{},                               // want `the tick "" has no name: give it one, such as flush-view-counts`
			{Every: time.Second, Run: flush}, // want `the tick "" has no name: give it one, such as flush-view-counts`
			{Name: "", Every: time.Second, Run: flush}, // want `the tick "" has no name: give it one, such as flush-view-counts`
			{Name: "a"}, // want `the tick "a" has no Run function`
			{Name: "b", Every: time.Second, Run: nil},                             // want `the tick "b" has no Run function`
			{Name: "c", Every: time.Second, Run: (nil)},                           // want `the tick "c" has no Run function`
			{Name: "d", Run: flush},                                               // want `the tick "d" needs an interval longer than zero in Every`
			{Name: "e", Every: -time.Second, Jitter: every, Run: flush},           // want `the tick "e" needs an interval longer than zero in Every`
			{Name: "f", Every: time.Second, Jitter: time.Second, Run: flush},      // want `the tick "f" has a jitter of 1s, which must be shorter than its interval of 1s`
			{Name: "g", Every: time.Second, Jitter: -1, Run: flush},               // want `the tick "g" has a jitter of -1ns, which must be shorter than its interval of 1s`
			{Name: "h", Every: time.Second, Jitter: 90 * time.Second, Run: flush}, // want `the tick "h" has a jitter of 1m30s, which must be shorter than its interval of 1s`
			{Name: "say \"i\"", Every: time.Second},                               // want `the tick "say \\"i\\"" has no Run function`
			{"j", time.Second, time.Minute, false, false, nil, flush},             // want `the tick "j" has a jitter of 1m0s, which must be shorter than its interval of 1s`
			{"k", time.Second, 0, false, false, nil, flush},
		}}
	},
	// A report is at the field that is wrong, or at the tick that leaves
	// it out.
	func() laravel.Options {
		return laravel.Options{Ticks: []laravel.Tick{
			{
				Name:   "a",
				Every:  time.Second,
				Jitter: time.Minute, // want `the tick "a" has a jitter of 1m0s, which must be shorter than its interval of 1s`
				Run:    flush,
			},
			{ // want `the tick "b" needs an interval longer than zero in Every`
				Name: "b",
				Run:  func(context.Context) error { return nil },
			},
			{Name: "c", Every: 0, Run: counts.Flush}, // want `the tick "c" needs an interval longer than zero in Every`
		}}
	},
	// A name counts though its tick has another problem.
	func() laravel.Options {
		return laravel.Options{Ticks: []laravel.Tick{
			{Name: "a", Every: time.Second, Run: flush},
			{Name: "a", Every: time.Second, Run: flush}, // want `the tick "a" has the name of another tick: give each a name of its own`
			{Name: "a"},             // want `the tick "a" has the name of another tick: give each a name of its own`
			{Name: "b", Run: flush}, // want `the tick "b" needs an interval longer than zero in Every`
			{Name: "b", Every: time.Second, Run: flush}, // want `the tick "b" has the name of another tick: give each a name of its own`
			{Name: "A", Every: time.Second, Run: flush},
		}}
	},
	// A tick the analyzer can't name may have the name of a later one. A
	// tick without a name, and one with the name of a tick before it, have
	// those problems whatever that name is.
	func() laravel.Options {
		return laravel.Options{Ticks: []laravel.Tick{
			{Name: "a", Every: time.Second, Run: flush},
			{Name: name, Every: time.Second, Run: flush},
			{Every: time.Second, Run: flush},            // want `the tick "" has no name: give it one, such as flush-view-counts`
			{Name: "a", Every: time.Second, Run: flush}, // want `the tick "a" has the name of another tick: give each a name of its own`
		}}
	},
	// A tick with an index is one the analyzer can't read.
	func() laravel.Options {
		return laravel.Options{Ticks: []laravel.Tick{
			{Name: "a", Every: time.Second}, // want `the tick "a" has no Run function`
			1:                               {Name: "b", Every: time.Second, Run: flush},
			{Name: "a"},                     // want `the tick "a" has the name of another tick: give each a name of its own`
		}}
	},
	func() laravel.Options {
		if len(name) > 0 {
			return (laravel.Options{
				Ticks: ([]laravel.Tick{
					(laravel.Tick{Name: "a", Every: time.Second}), // want `the tick "a" has no Run function`
				}),
			})
		}

		return laravel.Options{}
	},
}

// Registers are the cases of Registrar.Ticks, each shaped as the Register
// method of a laravel.Package.
var Registers = []func(*laravel.Registrar) error{
	func(app *laravel.Registrar) error {
		app.Ticks()
		app.Ticks(laravel.Tick{Name: "a", Every: time.Second, Run: flush}, later)
		return nil
	},
	func(app *laravel.Registrar) error {
		app.Ticks(
			laravel.Tick{Name: "a", Every: time.Second}, // want `the tick "a" has no Run function`
			laravel.Tick{Name: "a", Every: time.Second}, // want `the tick "a" has the name of another tick: give each a name of its own`
		)
		app.Ticks([]laravel.Tick{
			{Name: "b", Run: flush}, // want `the tick "b" needs an interval longer than zero in Every`
		}...)
		(app).Ticks(laravel.Tick{Run: flush})         // want `the tick "" has no name: give it one, such as flush-view-counts`
		defer (app.Ticks)(laravel.Tick{Name: "last"}) // want `the tick "last" has no Run function`
		return nil
	},
}

// Package registers a tick from its Register method.
type Package struct{}

// Register is the method that laravel.New calls.
func (Package) Register(app *laravel.Registrar) error {
	app.Ticks(laravel.Tick{Name: "package"}) // want `the tick "package" has no Run function`
	return nil
}

// New gives an Options literal to laravel.New.
func New() (*laravel.App, error) {
	return laravel.New(laravel.Options{Ticks: []laravel.Tick{{Name: "new"}}}) // want `the tick "new" has no Run function`
}

// Main gives one to laravel.Run. The oracle doesn't run it, since it ends
// the process.
func Main() {
	laravel.Run(laravel.Options{Ticks: []laravel.Tick{{Name: "run"}}}) // want `the tick "run" has no Run function`
}
