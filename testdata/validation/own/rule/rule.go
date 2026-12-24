// Package rule is the application's own. Its functions have the names of
// go.laravel.com/validation/rule's, but take any text, and any field.
package rule

import "go.laravel.com/validation"

// Distinct and Image are no rules.
var Distinct, Image validation.Rule

// Regex returns the pattern as it is.
func Regex(pattern string) string { return pattern }

// NotRegex returns the pattern as it is.
func NotRegex(pattern string) string { return pattern }

// Each gives no rule.
func Each(...validation.Rule) validation.Rule { return nil }

// Exists gives no rule.
func Exists(table, column string) validation.Rule { return nil }

// Max gives no rule.
func Max(int) validation.Rule { return nil }

// After gives no rule.
func After(any) validation.Rule { return nil }

// DateFormat gives no rule.
func DateFormat(...string) validation.Rule { return nil }
