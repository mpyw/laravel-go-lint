// Package delimiter holds the cases of the patterns of rule.Regex and
// rule.NotRegex that no text matches, such as one with the delimiters of PHP.
// Regex then fails for every value, and NotRegex passes every text. The
// framework says only that the format is invalid, or nothing, so the wants are
// in our words.
package delimiter

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	. "go.laravel.com/validation/rule"
)

// A Case gives a rule and a text. For a rule with a want, it is one that the
// user means to match, and the pattern doesn't. The pattern of a rule without
// one matches it.
type Case = func() (validation.Rule, string)

const slug = "[a-z0-9-]+"

// Regexes are the cases of rule.Regex.
var Regexes = []Case{
	func() (validation.Rule, string) {
		return rule.Regex("/^[a-z]+$/"), "abc" // want "rule\\.Regex fails for every value, since Go reads the / around `/\\^\\[a-z\\]\\+\\$/` as characters: write `\\^\\[a-z\\]\\+\\$`$"
	},
	func() (validation.Rule, string) {
		return Regex("/^" + slug + "$/"), "a-b" // want "rule\\.Regex fails for every value, since Go reads the / around `/\\^\\[a-z0-9-\\]\\+\\$/` as characters: write `\\^\\[a-z0-9-\\]\\+\\$`$"
	},
	func() (validation.Rule, string) {
		return rule.Regex(`/^\d+$/i`), "123" // want "rule\\.Regex fails for every value, since Go reads the / around `/\\^\\\\d\\+\\$/i` as characters: write `\\(\\?i\\)\\^\\\\d\\+\\$`$"
	},
	func() (validation.Rule, string) {
		return rule.Regex("/^[a-z]+$/u"), "abc" // want "rule\\.Regex fails for every value, since Go reads the / around `/\\^\\[a-z\\]\\+\\$/u` as characters: write `\\^\\[a-z\\]\\+\\$`$"
	},
	func() (validation.Rule, string) {
		return rule.Regex("/^a.b$/usi"), "A\nb" // want "rule\\.Regex fails for every value, since Go reads the / around `/\\^a\\.b\\$/usi` as characters: write `\\(\\?si\\)\\^a\\.b\\$`$"
	},
	func() (validation.Rule, string) {
		return rule.Regex("/^b$/m"), "a\nb" // want "rule\\.Regex fails for every value, since Go reads the / around `/\\^b\\$/m` as characters: write `\\(\\?m\\)\\^b\\$`$"
	},
	func() (validation.Rule, string) {
		return rule.Regex("#^/posts/[0-9]+$#"), "/posts/1" // want "rule\\.Regex fails for every value, since Go reads the # around `#\\^/posts/\\[0-9\\]\\+\\$#` as characters: write `\\^/posts/\\[0-9\\]\\+\\$`$"
	},
	func() (validation.Rule, string) {
		return rule.Regex(`~\A[a-z]+\z~`), "abc" // want "rule\\.Regex fails for every value, since Go reads the ~ around `~\\\\A\\[a-z\\]\\+\\\\z~` as characters: write `\\\\A\\[a-z\\]\\+\\\\z`$"
	},
	// The \ is escaped, so this is no \w.
	func() (validation.Rule, string) {
		return rule.Regex(`/^a\\w$/u`), `a\w` // want "rule\\.Regex fails for every value, since Go reads the / around `/\\^a\\\\\\\\w\\$/u` as characters: write `\\^a\\\\\\\\w\\$`$"
	},
	// One of ^ and $ is enough.
	func() (validation.Rule, string) {
		return rule.Regex("/^[a-z]+/"), "abc" // want "rule\\.Regex fails for every value, since Go reads the / around `/\\^\\[a-z\\]\\+/` as characters: write `\\^\\[a-z\\]\\+`$"
	},
	func() (validation.Rule, string) {
		return rule.Regex("/[a-z]+$/"), "abc" // want "rule\\.Regex fails for every value, since Go reads the / around `/\\[a-z\\]\\+\\$/` as characters: write `\\[a-z\\]\\+\\$`$"
	},
	// Neither branch matches: the first starts with /^, and the other ends with $/.
	func() (validation.Rule, string) {
		return rule.Regex("/^a|b$/"), "a" // want "rule\\.Regex fails for every value, since Go reads the / around `/\\^a\\|b\\$/` as characters: write `\\^a\\|b\\$`$"
	},
	func() (validation.Rule, string) {
		return rule.Regex("/^(a|b)?$/"), "a" // want "rule\\.Regex fails for every value, since Go reads the / around `/\\^\\(a\\|b\\)\\?\\$/` as characters: write `\\^\\(a\\|b\\)\\?\\$`$"
	},
	func() (validation.Rule, string) {
		return rule.Regex("/(^a)+/").Message("Wrong."), "a" // want "rule\\.Regex fails for every value, since Go reads the / around `/\\(\\^a\\)\\+/` as characters: write `\\(\\^a\\)\\+`$"
	},
	// The rest has no Go pattern that is known to be the one that is meant. Under u,
	// PHP's \w is a letter of any script, and Go's isn't.
	func() (validation.Rule, string) {
		return rule.Regex(`/^[\w\s]+$/u`), "José 山田" // want ", which needs a character before the start or after the end of the text$"
	},
	func() (validation.Rule, string) {
		return rule.Regex(`/^\d+$/iu`), "１２" // want ", which needs a character before the start or after the end of the text$"
	},
	func() (validation.Rule, string) {
		return rule.Regex(`/^[[:alpha:]]+$/u`), "José" // want ", which needs a character before the start or after the end of the text$"
	},
	func() (validation.Rule, string) {
		return rule.Regex(`/^a\vb$/`), "a\vb" // want ", which needs a character before the start or after the end of the text$"
	},
	func() (validation.Rule, string) {
		return rule.Regex(`/^a{,2}$/`), "aa" // want ", which needs a character before the start or after the end of the text$"
	},
	func() (validation.Rule, string) {
		return rule.Regex("/^[a-z]+$/x"), "abc" // want "rule\\.Regex fails for every value, since no text matches `/\\^\\[a-z\\]\\+\\$/x`, which needs a character before the start or after the end of the text$"
	},
	func() (validation.Rule, string) {
		return rule.Regex("/^a$/b/"), "a" // want ", which needs a character before the start or after the end of the text$"
	},
	func() (validation.Rule, string) {
		return rule.Regex("/^a/:"), "a" // want ", which needs a character before the start or after the end of the text$"
	},
	func() (validation.Rule, string) {
		return rule.Regex(`/^a\/i`), "a" // want ", which needs a character before the start or after the end of the text$"
	},
	func() (validation.Rule, string) {
		return rule.Regex("#^[0-9a-f]{6}$"), "#00ff00" // want ", which needs a character before the start or after the end of the text$"
	},
	func() (validation.Rule, string) {
		return rule.Regex(".^a$."), "a" // want ", which needs a character before the start or after the end of the text$"
	},
	func() (validation.Rule, string) {
		return rule.Regex("^a$\n"), "a\n" // want ", which needs a character before the start or after the end of the text$"
	},

	// A text may have the delimiters.
	func() (validation.Rule, string) { return rule.Regex("/[a-z]+/"), "/abc/" },
	func() (validation.Rule, string) { return rule.Regex("^/[a-z]+/$"), "/abc/" },
	func() (validation.Rule, string) { return rule.Regex("/^a|b|c$/"), "b" },
	func() (validation.Rule, string) { return rule.Regex("/^a|b/"), "b/" },
	func() (validation.Rule, string) { return rule.Regex("/?^a$/?"), "a" },
	func() (validation.Rule, string) { return rule.Regex("/*^a$/*"), "a" },
	func() (validation.Rule, string) { return rule.Regex("(/^)?a"), "a" },
	func() (validation.Rule, string) { return rule.Regex("(/|^)a($|/)"), "a" },
	func() (validation.Rule, string) { return rule.Regex("(^a$)"), "a" },
	func() (validation.Rule, string) { return rule.Regex("^^a$$"), "a" },
	func() (validation.Rule, string) { return rule.Regex(`^\ba\b$`), "a" },
	// Under (?m), ^ and $ are the ends of a line.
	func() (validation.Rule, string) { return rule.Regex("(?m)/\n^a$\n/"), "/\na\n/" },
	func() (validation.Rule, string) { return rule.Regex("(?m)a$\n^b"), "a\nb" },
}

// NotRegexes are the cases of rule.NotRegex.
var NotRegexes = []Case{
	func() (validation.Rule, string) {
		return rule.NotRegex("/^admin/i"), "Admin" // want "rule\\.NotRegex passes every text, since Go reads the / around `/\\^admin/i` as characters: write `\\(\\?i\\)\\^admin`$"
	},
	func() (validation.Rule, string) {
		return rule.NotRegex("^$x"), "x" // want "rule\\.NotRegex passes every text, since no text matches `\\^\\$x`, which needs a character before the start or after the end of the text$"
	},

	func() (validation.Rule, string) { return rule.NotRegex("(?i)^admin"), "Admin" },
	func() (validation.Rule, string) { return rule.NotRegex("/admin/"), "/admin/" },
}

// Fixes are the patterns that the reports of Regexes tell to write.
var Fixes = []Case{
	func() (validation.Rule, string) { return rule.Regex("^[a-z]+$"), "abc" },
	func() (validation.Rule, string) { return rule.Regex("^" + slug + "$"), "a-b" },
	func() (validation.Rule, string) { return rule.Regex(`(?i)^\d+$`), "123" },
	func() (validation.Rule, string) { return rule.Regex("(?si)^a.b$"), "A\nb" },
	func() (validation.Rule, string) { return rule.Regex("(?m)^b$"), "a\nb" },
	func() (validation.Rule, string) { return rule.Regex("^/posts/[0-9]+$"), "/posts/1" },
	func() (validation.Rule, string) { return rule.Regex(`\A[a-z]+\z`), "abc" },
	func() (validation.Rule, string) { return rule.Regex(`^a\\w$`), `a\w` },
	func() (validation.Rule, string) { return rule.Regex("^[a-z]+"), "abc" },
	func() (validation.Rule, string) { return rule.Regex("[a-z]+$"), "abc" },
	func() (validation.Rule, string) { return rule.Regex("^a|b$"), "a" },
	func() (validation.Rule, string) { return rule.Regex("^(a|b)?$"), "a" },
	func() (validation.Rule, string) { return rule.Regex("(^a)+"), "a" },
}
