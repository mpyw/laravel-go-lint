package form

import "go/types"

// A Measure is what the framework measures a field by, for a size rule such as
// rule.Max, in the words of a report.
type Measure string

const (
	// MeasureUnknown is of a field whose type doesn't tell.
	MeasureUnknown Measure = ""
	// MeasureNone is of a field that has no size, so that a size rule fails.
	MeasureNone      Measure = "no size"
	MeasureLength    Measure = "length"
	MeasureValue     Measure = "value"
	MeasureItemCount Measure = "item count"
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
		return MeasureUnknown
	}
	if isDeclared(t, "go.laravel.com/numeric", "Decimal") || isDeclared(t, "math/big", "Int") {
		return MeasureValue
	}
	sizeless := false
	switch u := t.Underlying().(type) {
	case *types.Slice, *types.Array, *types.Map:
		return MeasureItemCount
	case *types.Struct:
		sizeless = readsText(t)
	case *types.Basic:
		switch {
		case u.Info()&types.IsString != 0:
			return MeasureLength
		case u.Info()&(types.IsInteger|types.IsFloat) != 0 && u.Kind() != types.Uintptr:
			return MeasureValue
		}
		sizeless = u.Kind() == types.Bool
	}
	if !sizeless || mayHaveMethod(t, "ContentType") {
		return MeasureUnknown
	}

	return MeasureNone
}
