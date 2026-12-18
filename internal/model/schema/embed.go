package schema

import (
	"cmp"
	"go/types"
	"reflect"
	"slices"
	"strings"

	"go.laravel.com/str"
)

// An embed is a column that names an embedded struct's columns, with the
// first of them, which the framework suggests comparing instead.
//
//declscope:shared // schema.go keeps a model's embeds and reads them
type embed struct {
	column, first string
}

// embedsOf mirrors the framework's embedsOf: a db:",embed" field's
// column, and those of embedded structs. It reports false when the
// framework would recurse until the stack overflows, as on a struct that
// embeds a pointer to itself. Unlike db.Fields, it follows unexported
// pointers too. path holds the structs it is in the middle of reading.
//
//declscope:shared // read.go reads a model's embeds with it
func embedsOf(t types.Type, path []types.Type) ([]embed, bool) {
	st := t.Underlying().(*types.Struct)
	path = append(slices.Clip(path), t)
	var embeds []embed
	for i := range st.NumFields() {
		f := st.Field(i)
		tag, options, _ := strings.Cut(reflect.StructTag(st.Tag(i)).Get("db"), ",")
		switch {
		case slices.Contains(strings.Split(options, ","), "embed"):
			e := embed{column: cmp.Or(tag, str.Snake(f.Name()))}
			if isStructType(f.Type()) {
				if first := firstColumnOf(f.Type()); first != "" {
					e.first = e.column + "_" + first
				}
			}
			embeds = append(embeds, e)
		case f.Embedded() && tag == "":
			inner := f.Type()
			if p, ok := inner.Underlying().(*types.Pointer); ok {
				inner = p.Elem()
			}
			if !isStructType(inner) || isTimeType(inner) {
				continue
			}
			if slices.ContainsFunc(path, func(p types.Type) bool { return types.Identical(p, inner) }) {
				return nil, false
			}
			nested, ok := embedsOf(inner, path)
			if !ok {
				return nil, false
			}
			embeds = append(embeds, nested...)
		}
	}

	return embeds, true
}
