// This walk is one unit with the one in form.go: it finds the same Problem, and asks the
// same helpers for the fields, the names, and the methods of a type.
//
//declscope:core

package form

import (
	"go/types"
	"slices"
)

// The panics of checkAuthorizeSchema (web/validate.go:235) on an Authorize
// method, without their prefix.
const (
	ignoredMethod     = "the Authorize method of %s has signature %s, so Laravel would ignore it: declare it as func (*%s) Authorize(*web.Request) error"
	nestedMethod      = "nested struct %s defines Authorize, which only runs on the top-level form; call it from the root form's Authorize method or extract a struct without Authorize"
	hiddenStruct      = "unexported embedded struct %s on %s defines Authorize, which Laravel cannot invoke; export %s or call it from %s's own Authorize method"
	hiddenInterface   = "unexported embedded interface %s on %s defines Authorize, which Laravel cannot invoke; export %s or call it from %s's own Authorize method"
	hiddenType        = "unexported embedded type %s on %s defines Authorize, which Laravel cannot invoke; call it from %s's own Authorize method"
	ignoredInterface  = "the Authorize method of %s has signature %s, so Laravel would ignore it: declare it as Authorize(*web.Request) error"
	nestedInterface   = "nested struct %s embeds %s which defines Authorize, and Authorize only runs on the top-level form; call it from the root form's Authorize method or extract a struct without Authorize"
	embeddedNonStruct = "embedded non-struct type %s on %s defines Authorize, which Laravel cannot invoke; embed a struct or call it from %s's own Authorize method"
)

// The panics of authorizeStruct (web/validate.go:181) on an Authorize method that
// it would run on nil, without their prefix.
const (
	nilInterface = "embedded interface %s on %s defines Authorize, which cannot run on a nil interface; initialize it before ValidateInto"
	nilPointer   = "embedded pointer struct *%s on %s defines Authorize, which cannot run on a nil pointer; embed %s by value or initialize it before ValidateInto"
)

// An authorizeWalk is one run of checkAuthorizeSchema (web/validate.go:235), on
// a type that dot.CheckSometimes and checkBindSchema accept. Two fields of one
// name and an Authorize method that the framework can't call are what it
// refuses.
type authorizeWalk struct {
	// declared is walk's.
	declared bool
	seen     []authorizeSeen
	found    *Problem
}

// An authorizeSeen is a struct that the walk doesn't go to twice. It does when
// the struct is once at the top level of the form, and once inside it.
type authorizeSeen struct {
	t      types.Type
	nested bool
}

// An authorizeAt is where the walk comes to a type.
type authorizeAt struct {
	// nested is whether the type is inside the form, and not the form itself or
	// a struct that it embeds, whose Authorize methods run.
	nested bool
	// field is the field that the type is written in, as walk's visit has it,
	// and named the last one that makes the type nested, which an embedded one
	// doesn't.
	field, named *types.Var
}

// visit walks t, and reports whether the walk ends there, as walk's does. wraps
// is walk's.
func (w *authorizeWalk) visit(t types.Type, wraps []types.Type, at authorizeAt) bool {
	if value := sometimesValue(t); value != nil {
		return w.visit(value, wraps, at)
	}
	if isOpen(t) && !w.declared {
		return true
	}
	if st, ok := t.Underlying().(*types.Struct); ok {
		return w.visitStruct(t, st, at)
	}
	elem := element(t)
	if elem == nil {
		return false
	}
	if _, ok := t.Underlying().(*types.Pointer); !ok && !at.nested {
		// The list is in an embedded Sometimes.
		at = authorizeAt{true, at.field, at.field}
	}

	// The framework walks type Tree []Tree until the stack overflows.
	return contains(wraps, t) || w.visit(elem, append(slices.Clip(wraps), t), at)
}

func (w *authorizeWalk) visitStruct(t types.Type, st *types.Struct, at authorizeAt) bool {
	if slices.ContainsFunc(w.seen, func(s authorizeSeen) bool { return s.nested == at.nested && types.Identical(s.t, t) }) {
		return false
	}
	w.seen = append(w.seen, authorizeSeen{t, at.nested})
	fields, twice := inputFields(t)
	if twice != nil {
		w.found = &Problem{Type: t, name: twice.name, twice: true, Places: places(at.field, twice.places(t)...)}
		return true
	}
	// A method that t has from a type that it embeds counts only when the
	// framework doesn't come to that type.
	if method, own := methodNamed(t, "Authorize"); method != nil && (own || !runsAuthorize(t, nil)) {
		if !authorizes(method) {
			return w.refuse(&Problem{Type: t, Web: ignoredMethod, Places: places(at.field, methodPlaces(t, method)...)}, t, pointerMethod(t, method.Signature()), t)
		}
		if at.nested {
			return w.refuse(&Problem{Type: t, Web: nestedMethod, Places: places(at.named)}, t)
		}
	}
	for i := range st.NumFields() {
		f := st.Field(i)
		if f.Embedded() && w.visitEmbed(t, f, st.Tag(i), at) {
			return true
		}
	}
	for _, f := range fields {
		field := w.holder(f.v, true, at)
		if w.visit(f.v.Type(), nil, authorizeAt{true, field, field}) {
			return true
		}
	}

	return false
}

// visitEmbed walks the type of f, a field that the struct type t embeds, or
// looks for its Authorize method when the framework doesn't walk it.
func (w *authorizeWalk) visitEmbed(t types.Type, f *types.Var, tag string, at authorizeAt) bool {
	if walksEmbed(f, tag) {
		return w.visit(f.Type(), nil, authorizeAt{at.nested, w.holder(f, at.nested, at), at.named})
	}
	inner := deref(f.Type())
	_, isStruct := inner.Underlying().(*types.Struct)
	if isStruct {
		// An exported one has a name in its tag, so it is one of t's fields.
		if f.Exported() || !holdsAuthorize(inner, nil) {
			return false
		}
		return w.refuse(&Problem{Type: t, Web: hiddenStruct, embed: f, Places: places(at.field, f.Origin())}, inner, t, inner, t)
	}
	method, _ := methodNamed(inner, "Authorize")
	isInterface := types.IsInterface(inner)
	switch {
	case method == nil:
		return false
	case !f.Exported() && isInterface:
		return w.refuse(&Problem{Type: t, Web: hiddenInterface, embed: f, Places: places(at.field, f.Origin())}, inner, t, inner, t)
	case !f.Exported():
		return w.refuse(&Problem{Type: t, Web: hiddenType, embed: f, nested: at.nested, Places: places(at.field, f.Origin())}, inner, t, t)
	case !isInterface:
		return w.refuse(&Problem{Type: t, Web: embeddedNonStruct, embed: f, nested: at.nested, Places: places(at.field, f.Origin())}, inner, t, t)
	case !authorizes(method):
		return w.refuse(&Problem{Type: t, Web: ignoredInterface, embed: f, Places: places(at.field, method.Origin(), f.Origin())}, inner, method.Signature())
	case at.nested:
		return w.refuse(&Problem{Type: t, Web: nestedInterface, embed: f, Places: places(at.named)}, t, inner)
	}

	return false
}

// refuse ends the walk with p, whose words take args.
func (w *authorizeWalk) refuse(p *Problem, args ...any) bool {
	p.args, w.found = args, p

	return true
}

// holder is walk's. nested is whether the type of f is inside the form.
func (w *authorizeWalk) holder(f *types.Var, nested bool, outer authorizeAt) *types.Var {
	if w.declared || f.Origin() == f {
		return f
	}
	d := authorizeWalk{declared: true}
	d.visit(f.Origin().Type(), nil, authorizeAt{nested: nested})
	if d.found != nil {
		return f
	}

	return outer.field
}

// walksEmbed mirrors isExportedEmbed (web/validate.go:331): it reports whether f
// is an embedded struct that checkAuthorizeSchema walks as a part of the struct
// around it. It does also when the tag json:"-" hides f from input.
func walksEmbed(f *types.Var, tag string) bool {
	name := jsonName(tag)
	_, isStruct := deref(f.Type()).Underlying().(*types.Struct)

	return f.Embedded() && f.Exported() && isStruct && (name == "" || name == "-")
}

// authorizes reports whether an Authorize method is one that the framework
// calls: Authorize(*web.Request) error.
func authorizes(method *types.Func) bool {
	params, results := method.Signature().Params(), method.Signature().Results()

	return params.Len() == 1 && isRequest(params.At(0).Type()) && results.Len() == 1 && isError(results.At(0).Type())
}

// runsAuthorize mirrors embeddedHasAuthorize (web/validate.go:405): whether the
// struct type t declares an Authorize method, or the walk comes to one of a
// struct or an interface that t embeds.
func runsAuthorize(t types.Type, seen []types.Type) bool {
	if contains(seen, t) {
		return false
	}
	seen = append(seen, t)
	if _, own := methodNamed(t, "Authorize"); own {
		return true
	}
	st := t.Underlying().(*types.Struct)
	for i := range st.NumFields() {
		f := st.Field(i)
		if walksEmbed(f, st.Tag(i)) && runsAuthorize(deref(f.Type()), seen) || runsInterface(f) {
			return true
		}
	}

	return false
}

// runsInterface reports whether f is an embedded interface whose Authorize
// method the framework comes to.
func runsInterface(f *types.Var) bool {
	if !f.Embedded() || !f.Exported() || !types.IsInterface(f.Type()) {
		return false
	}
	method, _ := methodNamed(f.Type(), "Authorize")

	return method != nil
}

// holdsAuthorize mirrors structOrEmbedHasAuthorize (web/validate.go:343):
// whether t, or a type that it embeds at any depth, has an Authorize method.
func holdsAuthorize(t types.Type, seen []types.Type) bool {
	if contains(seen, t) {
		return false
	}
	if method, _ := methodNamed(t, "Authorize"); method != nil {
		return true
	}
	st, ok := t.Underlying().(*types.Struct)
	if !ok {
		return false
	}
	seen = append(seen, t)
	for f := range st.Fields() {
		if f.Embedded() && holdsAuthorize(deref(f.Type()), seen) {
			return true
		}
	}

	return false
}

// authorizeOnNil mirrors authorizeStruct (web/validate.go:181), which runs the
// Authorize methods of the form t and of what it embeds, on a form that
// checkAuthorizeSchema accepts. It returns the first pointer or interface that has
// such a method and is nil, on which the framework panics. filled is whether the
// pointers and the interfaces of t may hold something: they do when the call is
// given a form that has them, or once an Authorize method of a pointer receiver
// sets them. Then the walk ends at the first of them without a problem. around are
// the embedded fields that lead to t, the closest first.
//
// The framework authorizes the request before it binds input, so no input fills
// one. A method of a value receiver has a copy of its struct, and fills none
// either.
func authorizeOnNil(t types.Type, filled bool, around ...types.Object) (found *Problem, ended bool) {
	if method, own := methodNamed(t, "Authorize"); own {
		receiver := method.Signature().Recv().Type()
		filled = filled || deref(receiver) != receiver
	}
	st := t.Underlying().(*types.Struct)
	for i := range st.NumFields() {
		f := st.Field(i)
		way := append([]types.Object{f.Origin()}, around...)
		inner := deref(f.Type())
		switch {
		case runsInterface(f):
			found = &Problem{Type: t, Web: nilInterface, args: []any{inner, t}, embed: f, Places: way}
		case !walksEmbed(f, st.Tag(i)):
			continue
		case inner == f.Type():
			if found, ended = authorizeOnNil(inner, filled, way...); ended {
				return found, true
			}
			continue
		case !holdsAuthorize(inner, nil):
			continue
		default:
			found = &Problem{Type: t, Web: nilPointer, args: []any{inner, t, inner}, embed: f, Places: way}
		}
		if filled {
			return nil, true
		}

		return found, true
	}

	return nil, false
}
