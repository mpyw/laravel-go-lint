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
// dot.CheckSometimes, then checkBindSchema and checkAuthorizeSchema. It then runs
// the form's Authorize methods, and walks last with checkSchema. A Problem doesn't
// hold what checkBindSchema refuses, nor an Authorize method that runs on nil, so
// Requested returns nil when one of them may come first. given is Validated's.
func Requested(t types.Type, given bool) *Problem {
	var w walk
	if w.visit(t, false, nil, nil) || (&bindDoubt{}).visit(t) {
		return w.found
	}
	var a authorizeWalk
	if a.visit(t, nil, authorizeAt{}) || mayRunOnNil(t) {
		return a.found
	}
	w = walk{schema: true, request: true, given: given}
	w.visit(t, false, nil, nil)

	return w.found
}

// A bindDoubt is a walk over a form's type that asks whether checkBindSchema
// (web/bind.go:157) may panic on it. The answer is yes for some types that it
// accepts, such as a func type that reads text.
type bindDoubt struct {
	// seen holds the types walked before.
	seen []types.Type
}

// visit reports whether it may panic on t.
func (d *bindDoubt) visit(t types.Type) bool {
	t = unwrap(t)
	if t == nil || contains(d.seen, t) {
		// The framework never gets out of type P *P.
		return t == nil
	}
	d.seen = append(d.seen, t)
	if _, ok := t.Underlying().(*types.Struct); ok {
		fields, _ := inputFields(t)
		return slices.ContainsFunc(fields, func(f inputField) bool {
			return !f.mayTransform() || d.visit(f.v.Type())
		})
	}
	if elem := element(t); elem != nil {
		return d.visit(elem)
	}

	return !mayBind(t)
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
