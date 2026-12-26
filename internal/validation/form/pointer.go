// validation.For finds a field pointer among the fields that the walk of form.go names, so
// the lookup asks its helpers for almost all that it knows of a type.
//
//declscope:core

package form

import (
	"go/types"
	"slices"

	"github.com/mpyw/laravel-go-lint/internal/model/schema"
)

// A Target is the form that validation.For is given.
type Target struct {
	// Var is the variable that is the form, or that points to it, and nil when
	// another expression gives it.
	Var *types.Var
	// Value is whether Var is the form itself, as in validation.For(&f).
	Value bool
	// Type is the form's type, a struct.
	Type types.Type
}

// A Field is a field, or the items of one, that rules are given to.
type Field struct {
	Path string
	// Type is nil when it isn't known, as of the items of an interface.
	Type types.Type
	// Var is the field as the form's type has it, also for its items, and nil for a
	// value that is no field's.
	Var *types.Var
}

// Lookup mirrors how validation.For looks up the field pointer &v.A.B
// (validation/for.go:242, :365), where index leads from v to the field, as
// types.Selection's Index does. It returns the field when For takes the
// pointer, and what For panics with, without its prefix, when For is known to
// refuse it. It returns neither when it can't tell. pointed is the struct that the
// refused pointer goes to through a pointer field, and nil for any other pointer.
//
// For finds a field by its address and type. Two variables share no memory,
// and two values do only when one is a part of the other, so the types tell
// most addresses apart. A pointer made with package unsafe is left out.
func (t Target) Lookup(sizes types.Sizes, v *types.Var, index []int) (field *Field, refusal string, pointed types.Type) {
	at := t.follow(v, index)
	// A type parameter may stand for the form, or be in one that a function
	// named _ declares, and has no size. Two fields without a size may have one
	// address, which For refuses in other words.
	if !schema.TypeSpellable(at.around[0]) || schema.HasTypeParam(at.around[0]) || sizes.Sizeof(at.last()) == 0 {
		return nil, "", nil
	}
	fields := indexFields(t.Type, indexed{})
	// Past an embedded pointer, For may find the place again, under another
	// name, or twice, which it refuses as ambiguous.
	var past embedded
	past.walk(t.Type, false)
	if slices.ContainsFunc(slices.Concat(past.structs, past.pointed), at.mayBeIn) {
		return nil, "", nil
	}
	found := slices.IndexFunc(fields, func(f indexed) bool { return at.inForm && slices.Equal(f.index, at.index) })
	if found >= 0 && fields[found].syntax == "" {
		return &Field{fields[found].path, fields[found].v.Type(), fields[found].v}, "", nil
	}
	if found >= 0 {
		f := fields[found]
		return nil, schema.TypeWords("JSON name %q in %s.%s contains validation path syntax; use a JSON name without dots or a literal *", f.syntax, t.Type, f.path), nil
	}
	apart := at.declared && t.Value
	if !at.inForm && !apart && at.mayBeIn(t.Type) {
		return nil, "", nil
	}
	for _, f := range fields {
		p, ok := f.v.Type().Underlying().(*types.Pointer)
		if !ok || !isStruct(p.Elem()) {
			continue
		}
		if slices.Equal(f.index, at.through) {
			return nil, schema.TypeWords("cannot reference a field through pointer field %s.%s; define rules on %s or guard with rule.When", t.Type, f.path, p.Elem()), p.Elem()
		}
		// For names the first of its pointers whose struct holds the address.
		if at.mayBeIn(p.Elem()) {
			return nil, "", nil
		}
	}
	pointer := types.NewPointer(at.last())
	if !at.inForm {
		return nil, schema.TypeWords("field pointer of type %s does not point to a field of %s (pass pointers to fields of the struct given to validation.For)", pointer, t.Type), nil
	}
	// An embedded struct starts where its first field does, so the pointer may
	// also be to a value around the field.
	offset := offsetOf(sizes, t.Type, at.index)
	for _, f := range fields {
		start := offsetOf(sizes, t.Type, f.index)
		if ft := f.v.Type(); isStruct(ft) && readsText(ft) && start <= offset && offset < start+sizes.Sizeof(ft) {
			return nil, schema.TypeWords("cannot reference subfield inside scalar field %s.%s (%s); validate %s.%s directly", t.Type, f.path, ft, t.Type, f.path), nil
		}
	}

	return nil, schema.TypeWords("field pointer of type %s on %s refers to an unexported or json:\"-\" field", pointer, t.Type), nil
}

// A place is where a pointer leads to.
type place struct {
	// around are the types of the values that hold the place, each a part of
	// the one before. The last is the place's own.
	around []types.Type
	// declared is whether the first of them is a variable, which is no part
	// of another value.
	declared bool
	// inForm is whether the first is the form, and index then leads from it.
	inForm bool
	index  []int
	// through is, when the first is a struct that a field of the form points
	// to, the way to that field, and nil otherwise.
	through []int
}

// follow goes from v to the field that index leads to.
func (t Target) follow(v *types.Var, index []int) place {
	at := place{around: []types.Type{v.Type()}, declared: true, inForm: v == t.Var && t.Value}
	atForm := v == t.Var
	for _, i := range index {
		holder := at.last()
		if p, ok := holder.Underlying().(*types.Pointer); ok {
			holder = p.Elem()
			next := place{around: []types.Type{holder}, inForm: atForm}
			if at.inForm {
				next.through = at.index
			}
			at = next
		}
		atForm = false
		at.around = append(at.around, holder.Underlying().(*types.Struct).Field(i).Type())
		at.index = append(at.index, i)
	}

	return at
}

func (p place) last() types.Type { return p.around[len(p.around)-1] }

// mayBeIn reports whether a value of type t, other than those that the
// source names, may hold the place's address: as one of the values around it,
// as a part of the place itself, or as a value that holds them all.
func (p place) mayBeIn(t types.Type) bool {
	return slices.ContainsFunc(p.around, func(u types.Type) bool { return sameMemory(u, t) }) ||
		holds(p.last(), t) || !p.declared && holds(t, p.around[0])
}

// holds reports whether a value of type outer has one of type inner as a
// part, or is one.
func holds(outer, inner types.Type) bool {
	if sameMemory(outer, inner) {
		return true
	}
	switch u := outer.Underlying().(type) {
	case *types.Array:
		return holds(u.Elem(), inner)
	case *types.Struct:
		for i := range u.NumFields() {
			if holds(u.Field(i).Type(), inner) {
				return true
			}
		}
	}

	return false
}

// sameMemory reports whether a pointer to one of a and b converts to a
// pointer to the other, so that a value may be reached as both.
func sameMemory(a, b types.Type) bool {
	return types.IdenticalIgnoreTags(a.Underlying(), b.Underlying())
}

// An indexed is a field that validation.For finds pointers by.
type indexed struct {
	path string
	v    *types.Var
	// index leads to the field from the form.
	index []int
	// syntax is the last name on the path that has path syntax, or "".
	syntax string
}

// indexFields mirrors walkType (validation/for.go:188) and walk (:314): the
// input fields of the struct type t, which is the field around, and those of
// the plain structs among them, in the framework's order. It leaves out those
// past an embedded pointer.
func indexFields(t types.Type, around indexed) []indexed {
	var out []indexed
	fields, _ := inputFields(t)
	for _, f := range fields {
		if f.pointer {
			continue
		}
		at := indexed{f.name, f.v, slices.Concat(around.index, f.index), around.syntax}
		if around.path != "" {
			at.path = around.path + "." + f.name
		}
		if f.hasPathSyntax() {
			at.syntax = f.name
		}
		out = append(out, at)
		// For looks into a plain struct only (validation/paths.go:697).
		if t := f.v.Type(); isPlain(t) {
			out = append(out, indexFields(t, at)...)
		}
	}

	return out
}

// An embedded is what For also knows of when the embedded pointers of a form
// aren't nil (validation/for.go:314).
type embedded struct {
	// structs are the types that they point to, in one another too.
	structs []types.Type
	// pointed are the types that the pointer fields of those structs point to.
	pointed []types.Type
}

// walk reads the struct type t, which is past an embedded pointer or not. It
// also looks into structs that For takes as one value, such as a Sometimes.
func (e *embedded) walk(t types.Type, past bool) {
	st := t.Underlying().(*types.Struct)
	for i := range st.NumFields() {
		f := st.Field(i)
		name, ok := fieldName(f, st.Tag(i))
		inner := deref(f.Type())
		if !ok || !isStruct(inner) {
			continue
		}
		switch {
		case types.Identical(inner, f.Type()):
			e.walk(inner, past)
		case name == "" && !contains(e.structs, inner):
			e.structs = append(e.structs, inner)
			e.walk(inner, true)
		case name != "" && past:
			e.pointed = append(e.pointed, inner)
		}
	}
}

// offsetOf mirrors fieldOffset (validation/for.go:220), of a way that crosses
// no pointer.
func offsetOf(sizes types.Sizes, t types.Type, index []int) int64 {
	var offset int64
	for _, i := range index {
		fields := slices.Collect(t.Underlying().(*types.Struct).Fields())
		offset += sizes.Offsetsof(fields)[i]
		t = fields[i].Type()
	}

	return offset
}

func isStruct(t types.Type) bool {
	_, ok := t.Underlying().(*types.Struct)

	return ok
}

// isPlain mirrors isPlainStruct (validation/paths.go:697): it reports whether t is a
// struct whose fields input names, not one value to it.
func isPlain(t types.Type) bool {
	return isStruct(t) && sometimesValue(t) == nil && !readsText(t)
}

// HasComparedField reports whether t is a struct with a field that validation.For finds
// in it, and whose value a database rule compares.
func HasComparedField(t types.Type) bool {
	return isPlain(t) && slices.ContainsFunc(indexFields(t, indexed{}), func(f indexed) bool {
		ok, _ := Compares(f.v.Type())

		return ok
	})
}

// TakesRules reports whether validation calls the Rules method that the struct t would
// have if its package declared one: t has a name in its package, and no such method yet,
// and isn't one value to input. t may also be a struct without a name, which needs one.
func TakesRules(t types.Type) bool {
	if named, ok := types.Unalias(t).(*types.Named); ok && (named.TypeArgs() != nil || named.Obj().Parent() != named.Obj().Pkg().Scope()) {
		return false
	}
	rules, _, _ := types.LookupFieldOrMethod(t, true, nil, "Rules")

	return rules == nil && isPlain(t)
}
