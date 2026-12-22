package regex

import "go.laravel.com/validation/rule"

var broken = "^[A-Z"

// Unsure are calls that the analyzer leaves alone, and the framework panics
// on: a pattern that isn't a constant, and a call through a variable, which
// may hold any function. The oracle doesn't run them.
var Unsure = []func(){
	func() { _ = rule.Regex(broken) },
	func() { _ = rule.NotRegex("(?i)" + broken) },
	func() { _ = bound("^[A-Z") },
}
