package constraint

import (
	"go.laravel.com/routing"
)

const letters = "a-z"

// Patterns are the cases of routing.Matches. A case holds one mistake, since
// the panic ends it.
var Patterns = []func(){
	func() { _ = routing.Matches("[a-z") },        // want "routing\\.Matches: error parsing regexp: missing closing \\]: `\\[a-z\\)\\$`"
	func() { _ = routing.Matches("[" + letters) }, // want "routing\\.Matches: error parsing regexp: missing closing \\]: `\\[a-z\\)\\$`"
	func() { _ = (routing.Matches)(("(a")) },      // want "routing\\.Matches: error parsing regexp: missing closing \\): `\\^\\(\\?:\\(a\\)\\$`"
	func() { _ = routing.Matches("a)") },          // want "routing\\.Matches: error parsing regexp: unexpected \\): `\\^\\(\\?:a\\)\\)\\$`"
	func() { _ = routing.Matches("(?=x)") },       // want "routing\\.Matches: error parsing regexp: invalid or unsupported Perl syntax: `\\(\\?=`"
	func() { _ = routing.Matches("*a") },          // want "routing\\.Matches: error parsing regexp: missing argument to repetition operator: `\\*`"
	func() { _ = routing.Matches(`(a)\1`) },       // want "routing\\.Matches: error parsing regexp: invalid escape sequence: `\\\\1`"

	// These compile alone, and not in the group that Matches puts them in.
	func() { _ = routing.Matches(`\Q[`) }, // want "routing\\.Matches: error parsing regexp: missing closing \\): `\\^\\(\\?:\\\\Q\\[\\)\\$`"
	// This is the other way around.
	func() { _ = routing.Matches("a)(?:b") },

	// The pattern compiles before any Where is called, also a router's.
	func() {
		routing.New().Get("/{slug}", home).Where("slug", routing.Matches("[a-z")) // want "routing\\.Matches: error parsing regexp: missing closing \\]: `\\[a-z\\)\\$`"
	},
	func() {
		routing.New().Where("slug", routing.Matches("[a-z")).Get("/about", home) // want "routing\\.Matches: error parsing regexp: missing closing \\]: `\\[a-z\\)\\$`"
	},

	func() { _ = routing.Matches("") },
	func() { _ = routing.Matches("[a-z0-9-]+") },
	func() { _ = routing.Matches("(?i)a|b") },
	func() { _ = routing.In("[a-z") },
	func() { _ = Matches("[a-z") },
}

// Matches isn't routing's.
func Matches(pattern string) string { return pattern }
