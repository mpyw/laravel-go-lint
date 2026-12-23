package moment

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/validation/rule"
)

var (
	never    time.Time
	noDay    date.Date
	month    = time.Month(13)
	nowhere  *date.Date
	untold   any = "2026-01-01"
	compares     = rule.After
)

// Unsure are calls that the analyzer leaves alone, and the framework panics on:
// the value isn't written in the call, or its type isn't known. The oracle
// doesn't run them.
var Unsure = []func(){
	func() { _ = rule.After(never) },
	func() { _ = rule.After(noDay) },
	func() { _ = rule.After(nowhere) },
	func() { _ = rule.After(untold) },
	func() { _ = rule.After(any("2026-01-01")) },
	func() { _ = rule.After(date.Date{Year: 2026, Month: month, Day: 1}) },
	func() { _ = rule.After(*new(time.Time)) },
	func() { _ = compares("2026-01-01") },
	func() { _ = given("2026-01-01") },
	func() { _ = listed("2026-01-01") },
}

// listed builds a rule from a list of a type that the message would name.
func listed[T any](values ...T) rule.Check { return rule.After(values) }
