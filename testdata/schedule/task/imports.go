package task

import (
	. "go.laravel.com/task"
	renamed "go.laravel.com/task"

	"example.com/app/schedule/own/task"
)

// Imports are the cases of the package under another name or none, and of
// another package that has its name.
var Imports = []func(){
	func() { _, _ = Map(Ctx, items, 0, double) },     // want `task\.Map: the limit is 0, but it must be at least 1, such as 5`
	func() { _, _ = First[int](Ctx) },                // want `task\.First: pass at least one function`
	func() { _ = renamed.Each(Ctx, items, 0, show) }, // want `task\.Each: the limit is 0, but it must be at least 1, such as 5`
	func() { _, _ = renamed.First[int](Ctx) },        // want `task\.First: pass at least one function`
	func() { _, _ = task.Map(Ctx, items, 0, double) },
	func() { _, _ = task.First[int](Ctx) },
}
