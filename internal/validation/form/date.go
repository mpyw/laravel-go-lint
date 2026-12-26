package form

import "go/types"

// Dates is what the date rules of go.laravel.com/validation/rule read in a
// value: any of the three below, or nothing.
type Dates uint8

const (
	// DateCalendar is a date without a time, which calendar reads
	// (validation/rule/date.go:189).
	DateCalendar Dates = 1 << iota
	// DateInstant is a date with a time, which instant reads (:201).
	DateInstant
	// DateText is text, which stringValue reads (validation/rule/text.go:311).
	DateText
)

// DatesIn returns the type of the value that a rule is given for a field of
// type t, past pointers and Sometimes, and what the date rules may read in
// one. Text may be any of the three. The value has the type exactly, so a type
// made from time.Time or date.Date, or that embeds one, is neither. value is
// nil when it isn't known, as in an interface, and when t isn't.
func DatesIn(t types.Type) (value types.Type, read Dates) {
	value = unwrap(t)
	switch {
	case value == nil || types.IsInterface(value):
		return nil, 0
	case isDeclared(value, "go.laravel.com/date", "Date"):
		return value, DateCalendar
	case isDeclared(value, "time", "Time"):
		return value, DateInstant
	}
	if b, ok := value.Underlying().(*types.Basic); ok && b.Info()&types.IsString != 0 {
		return value, DateCalendar | DateInstant | DateText
	}

	return value, 0
}

// AreDates reports whether a rule such as rule.After compares a field of type t
// with one of type u: both are a time.Time, or both a date.Date.
func AreDates(t, u types.Type) bool {
	t = unwrap(t)

	return types.Identical(t, unwrap(u)) && (isDeclared(t, "time", "Time") || isDeclared(t, "go.laravel.com/date", "Date"))
}
