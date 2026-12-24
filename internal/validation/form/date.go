// What a field's type says of the dates in it is read as form.go reads the
// types of its other values, so this joins form.go's namespace.
//
//declscope:namespace form

package form

import "go/types"

// Dates is what the date rules of go.laravel.com/validation/rule read in a
// value: any of the three below, or nothing.
type Dates uint8

const (
	// Calendar is a date without a time, which calendar reads
	// (validation/rule/date.go:189).
	Calendar Dates = 1 << iota
	// Instant is a date with a time, which instant reads (:201).
	Instant
	// Text is text, which stringValue reads (validation/rule/text.go:311).
	Text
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
		return value, Calendar
	case isDeclared(value, "time", "Time"):
		return value, Instant
	}
	if b, ok := value.Underlying().(*types.Basic); ok && b.Info()&types.IsString != 0 {
		return value, Calendar | Instant | Text
	}

	return value, 0
}
