// Package rule is the application's own. Its functions have the names of
// go.laravel.com/validation/rule's, but take any text.
package rule

// Regex returns the pattern as it is.
func Regex(pattern string) string { return pattern }

// NotRegex returns the pattern as it is.
func NotRegex(pattern string) string { return pattern }
