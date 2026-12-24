// What a call of web.Request asks of a form is read from the fields and
// methods that form.go finds, so it joins its namespace.
//
//declscope:namespace form

package form

import (
	"go/types"
	"reflect"
	"slices"
)

// Requested returns the problem that a validating call of web.Request, such as
// Validate, panics on for the struct type t, or nil. The call walks t with
// dot.CheckSometimes, then checkBindSchema, checkAuthorizeSchema, and last
// checkSchema. The two in the middle look for problems that a Problem doesn't
// hold, and Requested returns nil when one of them may be there. given is
// Validated's.
func Requested(t types.Type, given bool) *Problem {
	var w walk
	if w.visit(t, false, nil, nil) || (&requestDoubt{}).visit(t, true, nil) {
		return w.found
	}
	w = walk{names: true}
	if w.visit(t, false, nil, nil) {
		return w.found
	}
	w = walk{schema: true, request: true, given: given}
	w.visit(t, false, nil, nil)

	return w.found
}

// A requestDoubt is a walk over a form's type that asks whether
// checkBindSchema (web/bind.go:157) or checkAuthorizeSchema
// (web/validate.go:235) may panic on it for another reason than two fields of
// one name, or a call of its Authorize methods on an embedded pointer that is
// nil (:211). The answer is yes for some types that they accept, such as a form
// that embeds a struct with an Authorize method.
type requestDoubt struct {
	// seen holds the structs walked before.
	seen []types.Type
}

// visit reports whether one of them may panic on t. root is whether t is the
// form itself, and wraps is walk's. A Sometimes is walked as a struct, whose
// field Value has the type that the framework goes to.
func (d *requestDoubt) visit(t types.Type, root bool, wraps []types.Type) bool {
	if mayHaveMethod(t, "Authorize") && (!root || !authorizes(t)) {
		return true
	}
	st, ok := t.Underlying().(*types.Struct)
	if !ok {
		elem := element(t)
		if elem == nil {
			return !mayBind(t)
		}
		// checkAuthorizeSchema walks type Tree []Tree until the stack overflows.
		return contains(wraps, t) || d.visit(elem, false, append(slices.Clip(wraps), t))
	}
	if contains(d.seen, t) {
		return false
	}
	d.seen = append(d.seen, t)
	fields, _ := inputFields(t)
	// checkAuthorizeSchema walks an embedded struct also when input can't name
	// it, since it is tagged json:"-".
	for f := range st.Fields() {
		if f.Embedded() && d.visit(f.Type(), false, nil) {
			return true
		}
	}

	return slices.ContainsFunc(fields, func(f inputField) bool {
		return !f.mayTransform() || d.visit(f.v.Type(), false, nil)
	})
}

// authorizes reports whether the form t has a method
// Authorize(*web.Request) error, which the framework calls. One that t has
// from a struct it embeds makes the walk doubt that struct.
func authorizes(t types.Type) bool {
	method, _ := methodNamed(t, "Authorize")
	if method == nil {
		return false
	}
	params, results := method.Signature().Params(), method.Signature().Results()

	return params.Len() == 1 && isRequest(params.At(0).Type()) && results.Len() == 1 && isError(results.At(0).Type())
}

// mayBind mirrors the kinds that checkBindType (web/bind.go:165) refuses, of
// a type that holds no other.
func mayBind(t types.Type) bool {
	switch u := t.Underlying().(type) {
	case *types.Interface:
		return u.Empty()
	case *types.Signature, *types.Chan:
		return false
	case *types.Basic:
		return u.Info()&types.IsComplex == 0 && u.Kind() != types.Uintptr && u.Kind() != types.UnsafePointer
	}

	return true
}

// mayTransform reports whether checkBindType takes the field's transform tag:
// there is none, or it names a casing of a field that holds strings, as
// isTransformableStringType (web/bind.go:215) says.
func (f inputField) mayTransform() bool {
	tag, t := reflect.StructTag(f.tag).Get("transform"), f.v.Type()
	if tag == "" {
		return true
	}
	var seen []types.Type
	for !contains(seen, t) {
		seen = append(seen, t)
		if readsText(t) {
			return false
		}
		if value := sometimesValue(t); value != nil {
			t = value
		} else if elem := element(t); elem != nil {
			t = elem
		}
	}
	basic, ok := t.Underlying().(*types.Basic)

	return ok && basic.Kind() == types.String && (tag == "lowercase" || tag == "uppercase")
}
