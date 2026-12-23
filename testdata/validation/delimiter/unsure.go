package delimiter

import "go.laravel.com/validation/rule"

var delimited = "/^[a-z]+$/"

// Unsure are calls that the analyzer leaves alone, though no text matches the
// pattern: it isn't a constant, it depends on the characters around a place, or
// it is written to match nothing. The oracle doesn't run them.
var Unsure = []func(){
	func() { _ = rule.Regex(delimited) },
	func() { _ = rule.Regex("(?m)/^a$/") },
	func() { _ = rule.Regex(`a\bb`) },
	func() { _ = rule.Regex(`[^\s\S]`) },
}
