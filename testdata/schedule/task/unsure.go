package task

import (
	"context"

	"go.laravel.com/task"
)

var (
	zero = 0
	fns  []func(context.Context) (int, error)
)

func zeroArgs() (context.Context, []int, int, func(context.Context, int) (int, error)) {
	return Ctx, items, zero, double
}

// Unsure are calls that the analyzer leaves alone, and the framework
// panics on: a limit that isn't a constant, a call through a variable, and
// functions given as a slice, which isn't read even when it is nil or an
// empty literal. The oracle doesn't run them.
var Unsure = []func(){
	func() { _, _ = task.Map(Ctx, items, zero, double) },
	func() { _ = task.Each(Ctx, items, len(fns), show) },
	func() { _, _ = task.Map(zeroArgs()) },
	func() { _, _ = bound(Ctx, items, 0, double) },
	func() {
		f := task.First[int]
		_, _ = f(Ctx)
	},
	func() { _, _ = task.First(Ctx, fns...) },
	func() { _, _ = task.First[int](Ctx, nil...) },
	func() { _, _ = task.First(Ctx, []func(context.Context) (int, error){}...) },
}
