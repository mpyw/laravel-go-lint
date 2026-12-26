// This walk is one unit with the one in form.go: it finds the same Problem, and asks the
// same helpers for the fields and the types that input fills.
//
//declscope:core

package form

import (
	"go/types"
	"reflect"
	"slices"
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
	tag   string
	// way leads out of the form's types from the field: it, the embedded structs
	// around it, and then the way of the field that holds owner.
	way []types.Object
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
		if w.visitField(f, bindField{t, f.name, f.tag, append(along(t, f.index), at.way...)}) {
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
	w.found = &Problem{Type: at.owner, Web: format, args: append([]any{at.name, at.owner}, args...), Places: at.way[:1], unbound: at.way[0].(*types.Var)}
	if !w.declared {
		w.found.Places = at.places()
	}

	return true
}

// places returns the fields of the way that have the mistake in at as they are
// declared. When a type argument gives it to a field of a generic type, neither
// that field nor one that hands the argument on is among them.
func (at bindField) places() []types.Object {
	return slices.DeleteFunc(slices.Clone(at.way), func(o types.Object) bool { return !at.declaredBy(o) })
}

// declaredBy reports whether o, a field of the way, has the mistake in at whatever
// the type parameters of its type stand for. All that comes before the mistake is
// right, so it is also the first that a walk from o meets. Another one comes from
// another field.
func (at bindField) declaredBy(o types.Object) bool {
	d := bindWalk{declared: true}
	if o == at.way[0] {
		d.visitField(inputField{v: o.(*types.Var), tag: at.tag}, bindField{owner: at.owner, way: at.way[:1]})
	} else {
		d.visit(o.Type(), bindField{})
	}

	return d.found != nil && slices.Contains(d.found.Places, at.way[0])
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
