package declared

import (
	"go/types"
	"slices"
)

// A visibleField is a field that reflect's VisibleFields gives.
//
//declscope:shared // declared.go reads the tags of the fields
type visibleField struct {
	field *types.Var
	tag   string
	// index is the field's place, through the embedded structs around it.
	index []int
	// hidden reports that another field of its name takes its place.
	//
	//declscope:private
	hidden bool
}

// visibleFields mirrors reflect's VisibleFields: the fields of t, a struct, and
// those of the structs that it embeds, in order. Of two fields with one name, the
// one that is less deep hides the other, and two at one depth hide each other. An
// embedded struct is a field itself too.
//
//declscope:shared // declared.go walks the fields of a model and of a document
func visibleFields(t types.Type) []visibleField {
	w := visibleWalk{last: map[string]int{}}
	w.visit(t, nil, nil)

	return slices.DeleteFunc(w.fields, func(f visibleField) bool { return f.hidden })
}

type visibleWalk struct {
	fields []visibleField
	// last is the place in fields of the last field added of each name.
	last map[string]int
}

// visit walks the struct t, whose place is index. path holds the structs that it is
// in the middle of, which reflect doesn't walk again inside them.
func (w *visibleWalk) visit(t types.Type, index []int, path []types.Type) {
	if slices.ContainsFunc(path, func(p types.Type) bool { return types.Identical(p, t) }) {
		return
	}
	path = append(slices.Clip(path), t)
	st := t.Underlying().(*types.Struct)
	for i := range st.NumFields() {
		f := st.Field(i)
		at := append(slices.Clip(index), i)
		old, seen := w.last[f.Name()]
		if seen && len(at) <= len(w.fields[old].index) {
			w.fields[old].hidden = true
		}
		if !seen || len(at) < len(w.fields[old].index) {
			w.last[f.Name()] = len(w.fields)
			w.fields = append(w.fields, visibleField{field: f, tag: st.Tag(i), index: at})
		}
		if !f.Embedded() {
			continue
		}
		inner := f.Type()
		if p, ok := inner.Underlying().(*types.Pointer); ok {
			inner = p.Elem()
		}
		if _, ok := inner.Underlying().(*types.Struct); ok {
			w.visit(inner, at, path)
		}
	}
}
