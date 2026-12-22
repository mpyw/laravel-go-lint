// Package task holds the cases of go.laravel.com/task's calls that the
// schedule analyzer checks. The oracle runs each case of Calls and
// Imports, which hold one call each, since the first panic ends a case.
package task

import (
	"context"

	"go.laravel.com/task"
)

// Ctx is the context of each case. The oracle sets it.
var Ctx = context.Background()

type workers int

const (
	none          = 0
	typed int     = -2
	few           = 3
	pool  workers = 0
)

// limit is one that the framework accepts, which the analyzer can't read.
// bound is Map in a variable, which may hold any function.
var (
	limit = 2
	items = []int{1, 2, 3}
	bound = task.Map[int, int]
)

func double(_ context.Context, n int) (int, error) { return 2 * n, nil }

func show(context.Context, int) error { return nil }

func one(context.Context) (int, error) { return 1, nil }

func mapArgs() (context.Context, []int, int, func(context.Context, int) (int, error)) {
	return Ctx, items, limit, double
}

func firstArgs() (context.Context, func(context.Context) (int, error)) { return Ctx, one }

func current() context.Context { return Ctx }

// Calls are the cases of Map, Each, and First.
var Calls = []func(){
	func() { _, _ = task.Map(Ctx, items, 0, double) },               // want `task\.Map: the limit is 0, but it must be at least 1, such as 5`
	func() { _, _ = task.Map(Ctx, items, -1, double) },              // want `task\.Map: the limit is -1, but it must be at least 1, such as 5`
	func() { _, _ = task.Map(Ctx, items, none, double) },            // want `task\.Map: the limit is 0, but it must be at least 1, such as 5`
	func() { _, _ = task.Map(Ctx, items, typed, double) },           // want `task\.Map: the limit is -2, but it must be at least 1, such as 5`
	func() { _, _ = task.Map(Ctx, items, int(pool), double) },       // want `task\.Map: the limit is 0, but it must be at least 1, such as 5`
	func() { _, _ = task.Map(Ctx, items, (few-5)*2, double) },       // want `task\.Map: the limit is -4, but it must be at least 1, such as 5`
	func() { _, _ = task.Map(Ctx, items, 0.0, double) },             // want `task\.Map: the limit is 0, but it must be at least 1, such as 5`
	func() { _, _ = task.Map(Ctx, []int{}, 0, double) },             // want `task\.Map: the limit is 0, but it must be at least 1, such as 5`
	func() { _, _ = task.Map[int, int](nil, nil, 0, nil) },          // want `task\.Map: the limit is 0, but it must be at least 1, such as 5`
	func() { _, _ = (task.Map[int, int])(Ctx, items, (0), double) }, // want `task\.Map: the limit is 0, but it must be at least 1, such as 5`
	func() { _ = task.Each(Ctx, items, 0, show) },                   // want `task\.Each: the limit is 0, but it must be at least 1, such as 5`
	func() { _ = (task.Each[int])(Ctx, items, -3, show) },           // want `task\.Each: the limit is -3, but it must be at least 1, such as 5`
	func() { defer task.Each(Ctx, items, 0, show) },                 // want `task\.Each: the limit is 0, but it must be at least 1, such as 5`
	func() { _, _ = task.First[int](Ctx) },                          // want `task\.First: pass at least one function`
	func() { _, _ = (task.First[string])(current()) },               // want `task\.First: pass at least one function`

	func() { _, _ = task.Map(Ctx, items, 1, double) },
	func() { _, _ = task.Map(Ctx, items, few, double) },
	func() { _, _ = task.Map(Ctx, items, limit, double) },
	func() { _, _ = task.Map(mapArgs()) },
	func() { _, _ = bound(Ctx, items, 1, double) },
	func() { _ = task.Each(Ctx, items, 1, show) },
	func() { _ = task.Each(Ctx, items, limit, show) },
	func() { _, _ = task.First(Ctx, one) },
	func() { _, _ = task.First(Ctx, one, one) },
	func() { _, _ = task.First(Ctx, []func(context.Context) (int, error){one}...) },
	func() { _, _ = task.First(firstArgs()) },
	// Run waits for no functions, and doesn't panic.
	func() { _ = task.Run(Ctx) },

	// A report is at the limit, or at the call that gives no functions.
	func() {
		_, _ = task.Map(
			Ctx,
			items,
			0, // want `task\.Map: the limit is 0, but it must be at least 1, such as 5`
			double,
		)
	},
	func() {
		_, _ = task.First[int]( // want `task\.First: pass at least one function`
			Ctx,
		)
	},
}

// The analyzer reports a call wherever it is, though the run may never
// reach it, or the code recovers from its panic. The oracle doesn't run
// these, since no panic leaves them.
func unreached() {
	defer func() { _ = recover() }()
	if false {
		_, _ = task.First[int](Ctx) // want `task\.First: pass at least one function`
	}
	_ = task.Each(Ctx, items, 0, show) // want `task\.Each: the limit is 0, but it must be at least 1, such as 5`
}

func race[T any]() (T, error) {
	return task.First[T](Ctx) // want `task\.First: pass at least one function`
}
