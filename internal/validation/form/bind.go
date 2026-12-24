// The walk for what input can't bind to reads the fields and types that form.go
// finds, so it joins its namespace.
//
//declscope:namespace form

package form

import (
	"go/types"
	"reflect"
)

// The panics of checkBindSchema (web/bind.go:157), without their prefix. The
// framework names a field by the name that input has for it.
const (
	unknownTransform   = "field %s on %s has unknown transform %q; use \"lowercase\" or \"uppercase\""
	misplacedTransform = "field %s on %s has transform %q, which only supports string fields (or pointers, Sometimes, slices, arrays, or maps of strings), not %s"
	unboundField       = "field %s on %s has unbindable type %s; tag it json:\"-\", unexport it, or use a supported type"
	unboundInterface   = "field %s on %s has unbindable non-empty interface type %s; tag it json:\"-\", unexport it, or use a concrete type"
	unboundForm        = "cannot bind request input into type %s; use a supported type"
	unboundFormMethods = "cannot bind request input into non-empty interface type %s; use a concrete type"
)

// A bindWalk is one run of checkBindSchema (web/bind.go:157), on a type that
// dot.CheckSometimes accepts. A transform tag that the framework doesn't know,
// or on a field that holds no text, and a type that input can't bind to are what
// it refuses. The framework returns at once for *web.Upload and []*web.Upload.
// The walk doesn't, since it finds nothing in them.
type bindWalk struct {
	// declared is walk's. Without it, the walk for a misplaced Sometimes has
	// stopped at each type parameter that this one would come to.
	declared bool
	seen     []types.Type
	found    *Problem
}

// A bindField is the field that the walk comes to a type from.
type bindField struct {
	// owner is the struct whose field input names, also when a struct that it
	// embeds declares the field, or nil when the type is in no field.
	owner types.Type
	name  string
	// places are those of a mistake in the field.
	places []types.Object
}

// visit walks t, and reports whether the walk ends there, as walk's does.
func (w *bindWalk) visit(t types.Type, at bindField) bool {
	var pointers []types.Type
	for p, ok := t.Underlying().(*types.Pointer); ok; p, ok = t.Underlying().(*types.Pointer) {
		// The framework never gets out of type P *P.
		if contains(pointers, t) {
			return true
		}
		pointers = append(pointers, t)
		t = p.Elem()
	}
	if value := sometimesValue(t); value != nil {
		return w.visit(value, at)
	}
	if isOpen(t) && (!w.declared || types.IsInterface(t)) {
		return !w.declared
	}
	if readsText(t) || contains(w.seen, t) {
		return false
	}
	w.seen = append(w.seen, t)
	if _, ok := t.Underlying().(*types.Struct); ok {
		return w.visitStruct(t, at)
	}
	if elem := element(t); elem != nil {
		return w.visit(elem, at)
	}
	inField, alone := unbound(t)
	switch {
	case inField == "":
		return false
	case at.owner == nil:
		w.found = &Problem{Type: t, Web: alone, args: []any{t}}
		return true
	}

	return w.refuse(at, inField, t)
}

// visitStruct walks the fields of the struct type t. The framework asks for no
// field that two of one name hide.
func (w *bindWalk) visitStruct(t types.Type, at bindField) bool {
	fields, _ := inputFields(t)
	for _, f := range fields {
		if w.visitField(f, bindField{t, f.name, w.places(t, f, at)}) {
			return true
		}
	}

	return false
}

// visitField looks at f's transform tag, and then walks its type.
func (w *bindWalk) visitField(f inputField, at bindField) bool {
	t := f.v.Type()
	if tag := reflect.StructTag(f.tag).Get("transform"); tag != "" {
		switch {
		case tag != "lowercase" && tag != "uppercase":
			return w.refuse(at, unknownTransform, tag)
		case !mayHoldText(t):
			return w.refuse(at, misplacedTransform, tag, t)
		}
	}

	return w.visit(t, at)
}

// refuse ends the walk with a problem of the field at, whose words take its
// name, its owner, and args.
func (w *bindWalk) refuse(at bindField, format string, args ...any) bool {
	w.found = &Problem{Type: at.owner, Web: format, args: append([]any{at.name, at.owner}, args...), Places: at.places}

	return true
}

// places returns the places of a mistake in f, a field of the struct type t that
// the walk comes to from outer: f, the embedded structs that lead to it, and
// outer's. When a type argument of t gives f its mistake, f isn't one, nor is an
// embedded struct that gets the argument from t.
func (w *bindWalk) places(t types.Type, f inputField, outer bindField) []types.Object {
	if w.declared {
		return nil
	}
	way := along(t, f.index)
	if origin := f.v.Origin(); origin != f.v {
		generic := inputField{v: origin, tag: f.tag}
		if !(&bindWalk{declared: true}).visitField(generic, bindField{owner: t}) {
			way = way[1:]
			for len(way) > 0 && !(&bindWalk{declared: true}).visit(way[0].Type(), bindField{}) {
				way = way[1:]
			}
		}
	}

	return append(way, outer.places...)
}

// unbound returns the framework's words for a type that holds no other when
// input can't bind to it, for one in a field and for one alone, and "" when it
// can.
func unbound(t types.Type) (inField, alone string) {
	switch u := t.Underlying().(type) {
	case *types.Interface:
		if !u.Empty() {
			return unboundInterface, unboundFormMethods
		}
	case *types.Signature, *types.Chan:
		return unboundField, unboundForm
	case *types.Basic:
		if u.Info()&types.IsComplex != 0 || u.Kind() == types.Uintptr || u.Kind() == types.UnsafePointer {
			return unboundField, unboundForm
		}
	}

	return "", ""
}

// mayHoldText mirrors isTransformableStringType (web/bind.go:215): it reports
// whether a field of type t holds text whose casing input can change. It is true
// when a type parameter decides, at which visit then stops.
func mayHoldText(t types.Type) bool {
	var seen []types.Type
	for !contains(seen, t) {
		if isOpen(t) {
			return true
		}
		seen = append(seen, t)
		inner := sometimesValue(t)
		if inner == nil {
			if readsText(t) {
				return false
			}
			inner = element(t)
		}
		if inner == nil {
			basic, ok := t.Underlying().(*types.Basic)
			return ok && basic.Kind() == types.String
		}
		t = inner
	}

	return false
}
