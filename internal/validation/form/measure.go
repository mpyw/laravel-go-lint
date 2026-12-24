// What a size rule measures a field by is read from the field's type as the
// walk reads it, so it joins form.go's namespace.
//
//declscope:namespace form

package form

import "go/types"

// A Measure is what the framework measures a field by, for a size rule such as
// rule.Max, in the words of a report.
type Measure string

const (
	// Unmeasured is of a field whose type doesn't tell.
	Unmeasured Measure = ""
	// Sizeless is of a field that has no size, so that a size rule fails.
	Sizeless  Measure = "no size"
	Length    Measure = "length"
	Value     Measure = "value"
	ItemCount Measure = "item count"
)

// MeasureOf mirrors Kind (validation/field.go:93) for a field of type t. Where
// the type has no size, the framework looks at the value: an interface may hold
// anything, a request gives the rule a struct as a map, which has items
// (validation/paths.go:380), and a type with a ContentType method may be a
// validation.File. A type that a request can't bind, such as a func, is left
// unmeasured too (web/bind.go:189).
func MeasureOf(t types.Type) Measure {
	t = unwrap(t)
	if t == nil {
		return Unmeasured
	}
	if isDeclared(t, "go.laravel.com/numeric", "Decimal") || isDeclared(t, "math/big", "Int") {
		return Value
	}
	sizeless := false
	switch u := t.Underlying().(type) {
	case *types.Slice, *types.Array, *types.Map:
		return ItemCount
	case *types.Struct:
		sizeless = readsText(t)
	case *types.Basic:
		switch {
		case u.Info()&types.IsString != 0:
			return Length
		case u.Info()&(types.IsInteger|types.IsFloat) != 0 && u.Kind() != types.Uintptr:
			return Value
		}
		sizeless = u.Kind() == types.Bool
	}
	if !sizeless || mayHaveMethod(t, "ContentType") {
		return Unmeasured
	}

	return Sizeless
}

// AreDates reports whether a rule such as rule.After compares a field of type t
// with one of type u: both are a time.Time, or both a date.Date.
func AreDates(t, u types.Type) bool {
	t = unwrap(t)

	return types.Identical(t, unwrap(u)) && (isDeclared(t, "time", "Time") || isDeclared(t, "go.laravel.com/date", "Date"))
}
