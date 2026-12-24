// Package regex holds the cases of the patterns that the validationrule analyzer
// checks. The oracle runs each case of Patterns and Imports, which hold one
// mistake each, since the first panic ends a case.
package regex

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

type syntax string

const (
	upper               = "[A-Z"
	lookbehind   syntax = "(?<!a)b"
	licensePlate        = "^[A-Z]{3}-[0-9]{4}$"
)

type product struct {
	SKU string `json:"sku"`
}

// pattern is one that compiles, which the analyzer can't read. bound is
// Regex in a variable, which may hold any function.
var (
	pattern = licensePlate
	bound   = rule.Regex
)

func current() string { return pattern }

// Patterns are the cases of Regex and NotRegex.
var Patterns = []func(){
	func() { _ = rule.Regex(`^(?=.*\d).+$`) },         // want "regexp: Compile\\(`\\^\\(\\?=\\.\\*\\\\d\\)\\.\\+\\$`\\): error parsing regexp: invalid or unsupported Perl syntax: `\\(\\?=`(?<hint> \\(Go has no lookarounds: check this with a rule\\.Func\\))$"
	func() { _ = rule.Regex("^[A-Z") },                // want "regexp: Compile\\(`\\^\\[A-Z`\\): error parsing regexp: missing closing \\]: `\\[A-Z`$"
	func() { _ = rule.Regex("^" + upper + "{3}$") },   // want "regexp: Compile\\(`\\^\\[A-Z\\{3\\}\\$`\\): error parsing regexp: missing closing \\]: `\\[A-Z\\{3\\}\\$`$"
	func() { _ = rule.Regex(string(lookbehind)) },     // want "regexp: Compile\\(`\\(\\?<!a\\)b`\\): error parsing regexp: invalid named capture: `\\(\\?<!a\\)b`(?<hint> \\(Go has no lookarounds: check this with a rule\\.Func\\))$"
	func() { _ = (rule.Regex)(("(a")) },               // want "regexp: Compile\\(`\\(a`\\): error parsing regexp: missing closing \\): `\\(a`$"
	func() { _ = rule.Regex("[`") },                   // want "regexp: Compile\\(\"\\[`\"\\): error parsing regexp: missing closing \\]: `\\[``$"
	func() { _ = rule.Regex("\xff") },                 // want "regexp: Compile\\(\"\\\\xff\"\\): error parsing regexp: invalid UTF-8: `.`$"
	func() { _ = rule.Regex("(a").Message("Wrong.") }, // want "regexp: Compile\\(`\\(a`\\): error parsing regexp: missing closing \\): `\\(a`$"
	func() { _ = rule.NotRegex(`(a)\1`) },             // want "regexp: Compile\\(`\\(a\\)\\\\1`\\): error parsing regexp: invalid escape sequence: `\\\\1`(?<hint> \\(Go has no backreferences: check this with a rule\\.Func\\))$"
	func() { _ = rule.Regex("^(?!admin)") },           // want "regexp: Compile\\(`\\^\\(\\?!admin\\)`\\): error parsing regexp: invalid or unsupported Perl syntax: `\\(\\?!`(?<hint> \\(Go has no lookarounds: check this with a rule\\.Func\\))$"
	func() { _ = rule.Regex("(?<=a)b") },              // want "regexp: Compile\\(`\\(\\?<=a\\)b`\\): error parsing regexp: invalid named capture: `\\(\\?<=a\\)b`(?<hint> \\(Go has no lookarounds: check this with a rule\\.Func\\))$"
	// PHP reads \1 in a class as a character, and \y isn't a reference.
	func() { _ = rule.Regex(`[\1]`) },      // want "regexp: Compile\\(`\\[\\\\1\\]`\\): error parsing regexp: invalid escape sequence: `\\\\1`$"
	func() { _ = rule.Regex(`\y`) },        // want "regexp: Compile\\(`\\\\y`\\): error parsing regexp: invalid escape sequence: `\\\\y`$"
	func() { _ = rule.NotRegex("*admin") }, // want "regexp: Compile\\(`\\*admin`\\): error parsing regexp: missing argument to repetition operator: `\\*`$"
	// The pattern compiles before When reads its condition.
	func() { _ = rule.When(false, rule.Regex("a**")) }, // want "regexp: Compile\\(`a\\*\\*`\\): error parsing regexp: invalid nested repetition operator: `\\*\\*`$"
	func() {
		var f product
		_ = validation.For(&f,
			rule.Field(&f.SKU,
				rule.Required,
				rule.Regex(
					"^[A-Z", // want "regexp: Compile\\(`\\^\\[A-Z`\\): error parsing regexp: missing closing \\]: `\\[A-Z`$"
				),
			),
		)
	},

	func() { _ = rule.Regex("") },
	func() { _ = rule.Regex(licensePlate) },
	func() { _ = rule.Regex("^[A-Z]{3") },
	func() { _ = rule.Regex("/x/") },
	func() { _ = rule.Regex(pattern) },
	func() { _ = rule.Regex(current()) },
	func() { _ = bound("^[a-z]+$") },
	func() { _ = rule.NotRegex("(?i)admin") },
	func() { _ = rule.NotRegex(pattern) },
	// The other rules that take text compile no pattern.
	func() { _ = rule.StartsWith("^[A-Z") },
	func() { _ = rule.In("(a") },
	func() {
		var f product
		_ = validation.For(&f, rule.Field(&f.SKU, rule.Required, rule.Regex(licensePlate), rule.NotRegex("^AAA")))
	},
}

// The analyzer reports a call wherever it is, though the run may never
// reach it, or the code recovers from its panic. The oracle doesn't run
// this, since no panic leaves it.
func unreached() {
	defer func() { _ = recover() }()
	if false {
		_ = rule.Regex("(a") // want "regexp: Compile\\(`\\(a`\\): error parsing regexp: missing closing \\): `\\(a`$"
	}
}
