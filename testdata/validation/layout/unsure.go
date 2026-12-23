package layout

import "go.laravel.com/validation/rule"

var (
	letters = "Y-m-d"
	formats = rule.DateFormat
)

// Unsure are calls that the analyzer leaves alone, and whose rule accepts no
// date: the layouts aren't constants, there are none, or another function may
// be called. The oracle doesn't run them.
var Unsure = []func(){
	func() { _ = rule.DateFormat(letters) },
	func() { _ = rule.DateFormat([]string{"Y-m-d"}...) },
	func() { _ = rule.DateFormat() },
	func() { _ = formats("Y-m-d") },
}
