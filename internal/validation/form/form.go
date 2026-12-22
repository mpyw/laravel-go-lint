// Package form reads the types that go.laravel.com binds input to and
// validates. It mirrors, over go/types, how the framework walks a form's
// type with reflection before it reads any input.
//
// Two of the framework's walks refuse a misplaced validation.Sometimes, in
// the same words. A binding call of web.Request walks with
// dot.CheckSometimes, and validation.Validate with checkSchema. Line numbers
// are those of go.laravel.com v0.4.0.
package form

import (
	"go/token"
	"go/types"
	"reflect"
	"slices"
	"strings"
)

const validationPath = "go.laravel.com/validation"

// A Misplaced is a validation.Sometimes that isn't the type of a struct's
// named field, which the framework refuses.
type Misplaced struct {
	// Type is the instance of Sometimes.
	Type types.Type
	// Field is the field whose declared type has the Sometimes, or nil when
	// the type that the call gives has it outside any field. The framework
	// doesn't name it.
	Field *types.Var
}

// Bound returns the misplaced Sometimes that dot.CheckSometimes
// (internal/dot/struct.go:201) panics on for t, the first it meets, or nil.
// It looks for nothing else, so no other problem of t comes before.
func Bound(t types.Type) *Misplaced {
	var w walk
	w.visit(t, false, nil, nil)

	return w.found
}

// Validated returns the misplaced Sometimes that checkSchema
// (validation/structs.go:446) panics on for the struct type t, or nil. That
// walk also looks for other problems. Validated returns nil when one of
// them comes first, or may.
func Validated(t types.Type) *Misplaced {
	w := walk{schema: true}
	w.visit(t, false, nil, nil)

	return w.found
}

// Resolve returns the path and the type of the field of the struct type t
// that index leads to, as types.Selection's Index does. It mirrors how
// validation.For looks a field pointer up (validation/for.go:188, :242). It
// reports false when For refuses the pointer, or may: when input can't name
// the field, a name on the way has path syntax, or the way crosses a pointer.
func Resolve(t types.Type, index []int) (path string, field types.Type, ok bool) {
	fields, _ := inputFields(t)
	for _, f := range fields {
		n := len(f.index)
		if len(index) < n || !slices.Equal(f.index, index[:n]) {
			continue
		}
		if f.pointer || f.hasPathSyntax() {
			return "", nil, false
		}
		if len(index) == n {
			return f.name, f.v.Type(), true
		}
		// For looks into a plain struct only (validation/paths.go:697).
		inner := f.v.Type()
		if _, ok := inner.Underlying().(*types.Struct); !ok || sometimesValue(inner) != nil || readsText(inner) {
			return "", nil, false
		}
		path, field, ok := Resolve(inner, index[n:])

		return f.name + "." + path, field, ok
	}

	return "", nil, false
}

// Item mirrors elementType (validation/for.go:132): it returns the type of
// the items that rule.Each gives its rules to in a field of type t, or nil
// when it isn't known, as in an interface. refused is whether validation.For
// panics, since t holds no items.
func Item(t types.Type) (item types.Type, refused bool) {
	var seen []types.Type
	for !contains(seen, t) {
		seen = append(seen, t)
		if value := sometimesValue(t); value != nil {
			t = value
			continue
		}
		switch u := t.Underlying().(type) {
		case *types.Pointer:
			t = u.Elem()
		case *types.Interface:
			return nil, false
		default:
			item = element(t)
			return item, item == nil
		}
	}

	// The framework never gets out of a type such as type P *P.
	return nil, false
}

// A walk is one run of checkSometimes (internal/dot/struct.go:214), or, when
// schema is set, of checkSchema.
type walk struct {
	schema bool
	// declared is set for a look into the type that a generic type declares
	// a field with. A type parameter then holds nothing, and one that is a
	// map's key may be a string.
	declared bool
	// seen holds the types that the framework doesn't walk twice: structs,
	// and in checkSometimes every type but Sometimes.
	seen  []types.Type
	found *Misplaced
}

// visit walks t, and reports whether the walk ends there, with found set
// when the framework is known to refuse a Sometimes. direct is whether t is
// a named field's type. wraps are the pointers, slices, arrays, and maps
// around t since the last struct, and field is Misplaced's.
func (w *walk) visit(t types.Type, direct bool, wraps []types.Type, field *types.Var) bool {
	if value := sometimesValue(t); value != nil {
		if !direct {
			w.found = &Misplaced{t, field}
			return true
		}
		return w.visit(value, false, wraps, field)
	}
	if isOpen(t) && !w.declared {
		return true
	}
	if st, ok := t.Underlying().(*types.Struct); ok {
		return w.visitStruct(t, st, field)
	}
	if w.schema {
		// checkSchema walks a type such as type Tree []Tree until the stack
		// overflows.
		if contains(wraps, t) {
			return true
		}
	} else {
		if contains(w.seen, t) {
			return false
		}
		w.seen = append(w.seen, t)
	}
	elem := element(t)
	if elem == nil {
		return false
	}

	return w.visit(elem, false, append(slices.Clip(wraps), t), field)
}

func (w *walk) visitStruct(t types.Type, st *types.Struct, field *types.Var) bool {
	// checkSchema takes a type that reads text as a scalar, unless it is the
	// form itself, which is the first struct.
	if w.schema && len(w.seen) > 0 && readsText(t) {
		return mayHaveRules(t)
	}
	if contains(w.seen, t) {
		return false
	}
	w.seen = append(w.seen, t)
	fields, duplicate := inputFields(t)
	if w.schema && (duplicate || slices.ContainsFunc(fields, inputField.hasPathSyntax) || mayRefuseRules(t, st)) {
		return true
	}
	for i := range st.NumFields() {
		f := st.Field(i)
		if name, ok := fieldName(f, st.Tag(i)); ok && name == "" && w.visit(f.Type(), false, nil, w.holder(f, false, field)) {
			return true
		}
	}
	for _, f := range fields {
		if w.visit(f.v.Type(), true, nil, w.holder(f.v, true, field)) {
			return true
		}
	}

	return false
}

// holder returns the field that a Sometimes inside f's type is written in: f,
// or outer, the field around f's struct, when a type argument of the struct
// gives it, as in Page[validation.Sometimes[string]], whose field is declared
// as Items []T. It is f's when f's type as it is declared has a misplaced
// one, whatever the type parameters stand for.
func (w *walk) holder(f *types.Var, direct bool, outer *types.Var) *types.Var {
	if w.declared || f.Origin() == f {
		return f
	}
	d := walk{schema: w.schema, declared: true}
	d.visit(f.Origin().Type(), direct, nil, nil)
	if d.found != nil {
		return f
	}

	return outer
}

// isOpen reports whether t is a type parameter, which any type may be, or a
// map whose key is one, which the framework walks into when it is a string.
func isOpen(t types.Type) bool {
	if m, ok := t.Underlying().(*types.Map); ok {
		t = m.Key()
	}
	_, ok := types.Unalias(t).(*types.TypeParam)

	return ok
}

// element returns the type that the framework walks to from a pointer, a
// slice, an array, or a map with string keys, or nil for any other type. A
// map whose key is a type parameter counts, since the key may be a string.
func element(t types.Type) types.Type {
	switch u := t.Underlying().(type) {
	case *types.Pointer:
		return u.Elem()
	case *types.Slice:
		return u.Elem()
	case *types.Array:
		return u.Elem()
	case *types.Map:
		if key, ok := u.Key().Underlying().(*types.Basic); isOpen(u) || ok && key.Kind() == types.String {
			return u.Elem()
		}
	}

	return nil
}

// sometimesValue mirrors dot.Sometimes (internal/dot/struct.go:194): it
// returns T when t is validation.Sometimes[T], and nil otherwise.
func sometimesValue(t types.Type) types.Type {
	n, ok := types.Unalias(t).(*types.Named)
	if !ok || !isDeclared(n, "Sometimes") {
		return nil
	}

	return n.TypeArgs().At(0)
}

// isDeclared reports whether t is the type of package validation called name.
func isDeclared(t types.Type, name string) bool {
	n, ok := types.Unalias(t).(*types.Named)

	return ok && n.Obj().Name() == name && n.Obj().Pkg().Path() == validationPath
}

// An inputField is a struct field that input names.
type inputField struct {
	name string
	v    *types.Var
	// index leads to the field from the struct, through the embedded structs
	// that hold it, as reflect's does. pointer is whether one of those is
	// embedded by a pointer.
	index   []int
	pointer bool
}

// hasPathSyntax mirrors hasPathSyntax (validation/for.go:219), of a name that
// checkSchema refuses.
func (f inputField) hasPathSyntax() bool {
	return strings.Contains(f.name, ".") || f.name == "*"
}

// inputFields mirrors dot.Fields and dot.DuplicateName
// (internal/dot/struct.go:97): the fields of the struct type t that input
// names, those of its embedded structs included, and whether two fields at
// one depth claim one name. Those two are left out.
func inputFields(t types.Type) (fields []inputField, duplicate bool) {
	type embedded struct {
		t       types.Type
		count   int
		index   []int
		pointer bool
	}
	hidden := map[string]bool{}
	var visited []types.Type
	for level := []embedded{{t: t, count: 1}}; len(level) > 0; {
		var next []embedded
		var found []inputField
		named := map[string]int{}
		for _, at := range level {
			if contains(visited, at.t) {
				continue
			}
			st := at.t.Underlying().(*types.Struct)
			for i := range st.NumFields() {
				f := st.Field(i)
				name, ok := fieldName(f, st.Tag(i))
				index := append(slices.Clip(at.index), i)
				switch {
				case !ok:
				case name == "":
					inner := deref(f.Type())
					if j := slices.IndexFunc(next, func(e embedded) bool { return types.Identical(e.t, inner) }); j >= 0 {
						next[j].count = 2
					} else {
						next = append(next, embedded{inner, at.count, index, at.pointer || !types.Identical(inner, f.Type())})
					}
				case !hidden[name]:
					if named[name] == 0 {
						found = append(found, inputField{name, f, index, at.pointer})
					}
					named[name] += at.count
				}
			}
		}
		for _, at := range level {
			visited = append(visited, at.t)
		}
		for _, f := range found {
			if named[f.name] == 1 {
				fields = append(fields, f)
			} else {
				duplicate = true
			}
			hidden[f.name] = true
		}
		level = next
	}

	return fields, duplicate
}

// fieldName mirrors dot.Name (internal/dot/struct.go:17): the name that input
// has for f, or "" for an embedded struct, whose fields belong to the struct
// around it. It reports false for a field that input can't name.
func fieldName(f *types.Var, tag string) (string, bool) {
	name := jsonName(tag)
	if !f.Exported() || name == "-" {
		return "", false
	}
	if name != "" {
		return name, true
	}
	if f.Embedded() {
		switch deref(f.Type()).Underlying().(type) {
		case *types.Interface:
			return "", false
		case *types.Struct:
			return "", true
		}
	}

	return f.Name(), true
}

func jsonName(tag string) string {
	name, _, _ := strings.Cut(reflect.StructTag(tag).Get("json"), ",")

	return name
}

// mayRefuseRules reports whether checkMethods or checkAnonymousEmbeds
// (validation/structs.go:504, :569) may panic on the struct type t, whose
// Rules method, or that of a type it embeds, Validate can't call. It is
// true for some types that they accept, such as one that embeds an
// interface with a Rules method.
func mayRefuseRules(t types.Type, st *types.Struct) bool {
	obj, _, _ := types.LookupFieldOrMethod(t, true, nil, "Rules")
	if rules, ok := obj.(*types.Func); ok {
		sig := rules.Signature()
		if sig.Params().Len() > 0 || sig.Results().Len() != 1 || !isDeclared(sig.Results().At(0).Type(), "Rules") {
			return true
		}
	}
	for i := range st.NumFields() {
		f := st.Field(i)
		inner := deref(f.Type())
		if !f.Embedded() || !mayHaveRules(inner) {
			continue
		}
		_, isStruct := inner.Underlying().(*types.Struct)
		if !isStruct || !f.Exported() || jsonName(st.Tag(i)) == "-" {
			return true
		}
	}

	return false
}

// mayHaveRules is true when structOrEmbedHasRules
// (validation/structs.go:720) is: when t, or a type it embeds at any depth,
// has a Rules method. The lookup gives an index also for a method that two
// embedded types have, so that t itself has none, and for a field called
// Rules, which may hide one.
func mayHaveRules(t types.Type) bool {
	_, index, _ := types.LookupFieldOrMethod(t, true, nil, "Rules")

	return index != nil
}

// textUnmarshaler is encoding.TextUnmarshaler.
var textUnmarshaler = types.NewInterfaceType([]*types.Func{
	types.NewFunc(token.NoPos, nil, "UnmarshalText", types.NewSignatureType(nil, nil, nil,
		types.NewTuple(types.NewParam(token.NoPos, nil, "text", types.NewSlice(types.Typ[types.Uint8]))),
		types.NewTuple(types.NewParam(token.NoPos, nil, "", types.Universe.Lookup("error").Type())), false)),
}, nil).Complete()

// readsText mirrors isPlainStruct (validation/paths.go:697), which is false
// for a struct type that reads text. The framework also names time.Time,
// date.Date, and numeric.Decimal there, whose fields hold no Sometimes.
func readsText(t types.Type) bool {
	return types.Implements(types.NewPointer(t), textUnmarshaler)
}

func deref(t types.Type) types.Type {
	if p, ok := t.Underlying().(*types.Pointer); ok {
		return p.Elem()
	}

	return t
}

func contains(ts []types.Type, t types.Type) bool {
	return slices.ContainsFunc(ts, func(u types.Type) bool { return types.Identical(u, t) })
}
