// What the rules that read text or a collection make of a field's type is read
// as form.go reads the types of its other values, so this joins form.go's
// namespace.
//
//declscope:namespace form

package form

import "go/types"

// Held returns the type of the value that a rule is given for a field of type t,
// past pointers and Sometimes. It returns nil for a type such as type P *P, and
// for nil.
func Held(t types.Type) types.Type { return unwrap(t) }

// IsText reports whether a value of type t has the kind of a string, which is
// what stringValue (validation/rule/text.go:311) reads.
func IsText(t types.Type) bool {
	b, ok := t.Underlying().(*types.Basic)

	return ok && b.Info()&types.IsString != 0
}

// IsNumber mirrors the numbers that textOf (validation/rule/text.go:329) reads
// as they were submitted.
func IsNumber(t types.Type) bool {
	if isDeclared(t, "go.laravel.com/numeric", "Decimal") || isDeclared(t, "math/big", "Int") {
		return true
	}
	b, ok := t.Underlying().(*types.Basic)

	return ok && b.Info()&(types.IsInteger|types.IsFloat) != 0
}

// IsValue reports whether input gives a field of type t one value that a rule is
// known to see as it is: a bool, a number, a string, a slice, an array, a map,
// or a struct. A request binds nothing to a func, a channel, or a complex number.
func IsValue(t types.Type) bool {
	switch u := t.Underlying().(type) {
	case *types.Slice, *types.Array, *types.Map, *types.Struct:
		return true
	case *types.Basic:
		return u.Info()&(types.IsBoolean|types.IsInteger|types.IsFloat|types.IsString) != 0
	}

	return false
}

// IsScalar reports whether a field of type t never holds a list or a map, which
// is what isList (validation/rule/size.go:725) looks for. A struct that isn't
// one of the four that input writes as one value may be given a map.
func IsScalar(t types.Type) bool {
	if isDeclared(t, "time", "Time") || isDeclared(t, "go.laravel.com/date", "Date") ||
		isDeclared(t, "go.laravel.com/numeric", "Decimal") || isDeclared(t, "math/big", "Int") {
		return true
	}
	b, ok := t.Underlying().(*types.Basic)

	return ok && b.Info()&(types.IsBoolean|types.IsInteger|types.IsFloat|types.IsString) != 0
}
