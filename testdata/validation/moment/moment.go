// Package moment holds the cases of the value that rule.After and the like
// compare a field with: a pointer to another field, a date.Date, or a
// time.Time. They panic on any other when the rule is built. The oracle runs
// each case of Moments, which hold one mistake each.
package moment

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	. "go.laravel.com/validation/rule"

	own "example.com/app/validation/own/rule"
)

type (
	// Day and Pointer are other names of the types that the rules take.
	Day     = date.Date
	Pointer = *date.Date

	// stamp and day are types of their own, which the rules don't take.
	stamp time.Time
	day   date.Date
	// pointer is one that they do: its values are pointers.
	pointer *date.Date
)

const launch = "2026-01-01"

type event struct {
	StartsOn date.Date
	EndsOn   date.Date
	Note     string
}

var (
	text        = "2026-01-01"
	starts      = date.Date{Year: 2026, Month: time.January, Day: 1}
	started     = time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	year        = 2026
	some    any = starts
)

// Moments are the cases of the five rules.
var Moments = []func(){
	func() { _ = rule.After("2026-01-01") },                           // want `rule\.after takes a field pointer, date\.Date, or time\.Time, not string`
	func() { _ = rule.AfterOrEqual("tomorrow") },                      // want `rule\.after_or_equal takes a field pointer, date\.Date, or time\.Time, not string`
	func() { _ = rule.Before(launch) },                                // want `rule\.before takes a field pointer, date\.Date, or time\.Time, not string`
	func() { _ = rule.BeforeOrEqual(text) },                           // want `rule\.before_or_equal takes a field pointer, date\.Date, or time\.Time, not string`
	func() { _ = rule.DateEquals(nil) },                               // want `rule\.date_equals takes a field pointer, date\.Date, or time\.Time, not <nil>`
	func() { _ = After("ends_on") },                                   // want `rule\.after takes a field pointer, date\.Date, or time\.Time, not string`
	func() { _ = (rule.After)((nil)) },                                // want `rule\.after takes a field pointer, date\.Date, or time\.Time, not <nil>`
	func() { _ = rule.After("ends_on").Message("Wrong.") },            // want `rule\.after takes a field pointer, date\.Date, or time\.Time, not string`
	func() { _ = rule.When(false, rule.After("ends_on")) },            // want `rule\.after takes a field pointer, date\.Date, or time\.Time, not string`
	func() { _ = rule.After(started.Unix()) },                         // want `rule\.after takes a field pointer, date\.Date, or time\.Time, not int64`
	func() { _ = rule.After('2') },                                    // want `rule\.after takes a field pointer, date\.Date, or time\.Time, not int32`
	func() { _ = rule.After([]date.Date{starts}) },                    // want `rule\.after takes a field pointer, date\.Date, or time\.Time, not \[\]date\.Date`
	func() { _ = rule.After(stamp(started)) },                         // want `rule\.after takes a field pointer, date\.Date, or time\.Time, not moment\.stamp`
	func() { _ = rule.After(day(starts)) },                            // want `rule\.after takes a field pointer, date\.Date, or time\.Time, not moment\.day`
	func() { _ = rule.After((*date.Date)(nil)) },                      // want `rule\.after takes a field pointer, date\.Date, or time\.Time, not \*date\.Date`
	func() { _ = rule.After((pointer(nil))) },                         // want `rule\.after takes a field pointer, date\.Date, or time\.Time, not moment\.pointer`
	func() { _ = rule.After(Pointer(nil)) },                           // want `rule\.after takes a field pointer, date\.Date, or time\.Time, not \*date\.Date`
	func() { _ = rule.Before(date.Date{}) },                           // want `rule\.before requires a valid date\.Date \(pass &f\.Field to compare against another field\)`
	func() { _ = rule.Before((Day{})) },                               // want `rule\.before requires a valid date\.Date \(pass &f\.Field to compare against another field\)`
	func() { _ = rule.Before(date.Date{0, 0, 0}) },                    // want `rule\.before requires a valid date\.Date \(pass &f\.Field to compare against another field\)`
	func() { _ = rule.Before(date.Date{Year: 2026}) },                 // want `rule\.before requires a valid date\.Date \(pass &f\.Field to compare against another field\)`
	func() { _ = rule.Before(date.Date{2026, 13, 1}) },                // want `rule\.before requires a valid date\.Date \(pass &f\.Field to compare against another field\)`
	func() { _ = rule.Before(date.Date{2026, time.February, 29}) },    // want `rule\.before requires a valid date\.Date \(pass &f\.Field to compare against another field\)`
	func() { _ = rule.Before(date.Date{Month: 1, Day: 1}) },           // want `rule\.before requires a valid date\.Date \(pass &f\.Field to compare against another field\)`
	func() { _ = rule.Before(date.Date{Year: -1, Month: 1, Day: 1}) }, // want `rule\.before requires a valid date\.Date \(pass &f\.Field to compare against another field\)`
	func() { _ = rule.Before(date.Date{10000, 1, 1}) },                // want `rule\.before requires a valid date\.Date \(pass &f\.Field to compare against another field\)`
	func() { _ = rule.AfterOrEqual(time.Time{}) },                     // want `rule\.after_or_equal requires a non-zero time\.Time \(pass &f\.Field to compare against another field\)`
	func() { _ = rule.AfterOrEqual((time.Time{})) },                   // want `rule\.after_or_equal requires a non-zero time\.Time \(pass &f\.Field to compare against another field\)`
	func() {
		var f event
		_ = validation.For(&f,
			rule.Field(&f.EndsOn,
				rule.Required,
				rule.After(
					"starts_on", // want `rule\.after takes a field pointer, date\.Date, or time\.Time, not string`
				),
			),
		)
	},

	func() {
		var f event
		_ = validation.For(&f, rule.Field(&f.EndsOn, rule.After(&f.StartsOn)))
	},
	// The rule takes a pointer to any type, and compares nothing unless the field
	// holds a date.
	func() {
		var f event
		_ = validation.For(&f, rule.Field(&f.EndsOn, rule.After(&f.Note)))
	},
	func() { _ = rule.After(starts) },
	func() { _ = rule.After(started) },
	func() { _ = rule.After(some) },
	func() { _ = rule.After(pointer(&starts)) },
	func() { _ = rule.After(new(date.Date)) },
	func() { _ = rule.After(orStarts(nil)) },
	func() { _ = rule.After(&date.Date{}) },
	func() { _ = rule.After(date.Of(started)) },
	func() { _ = rule.Before(date.Date{2028, time.February, 29}) },
	func() { _ = rule.Before(date.Date{Day: 31, Month: 12, Year: 9999}) },
	func() { _ = rule.Before(date.Date{Year: year, Month: 1, Day: 1}) },
	func() { _ = rule.Before(Day{1, 1, 1}) },
	func() { _ = given(started) },
	func() { _ = given(starts) },
	func() { _ = own.After("2026-01-01") },
	// The other rules that take any value take text.
	func() { _ = rule.In("2026-01-01") },
}

// given builds a rule from a value whose type the analyzer doesn't know.
func given[T any](value T) rule.Check { return rule.After(value) }

// orStarts returns a pointer that isn't nil.
func orStarts(d *date.Date) *date.Date {
	if d == nil {
		return &starts
	}

	return d
}
