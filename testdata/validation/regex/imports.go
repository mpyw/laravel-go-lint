package regex

import (
	. "go.laravel.com/validation/rule"
	renamed "go.laravel.com/validation/rule"

	"example.com/app/validation/own/rule"
)

// Imports are the cases of the package under another name or none, and of
// another package that has its name.
var Imports = []func(){
	func() { _ = Regex("^[A-Z") },             // want "regexp: Compile\\(`\\^\\[A-Z`\\): error parsing regexp: missing closing \\]: `\\[A-Z`$"
	func() { _ = renamed.NotRegex("admin)") }, // want "regexp: Compile\\(`admin\\)`\\): error parsing regexp: unexpected \\): `admin\\)`$"
	func() { _ = rule.Regex("^[A-Z") },
	func() { _ = rule.NotRegex("admin)") },
}
