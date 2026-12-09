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
// column, and those of embedded structs.
//
//declscope:shared // read.go reads a model's embeds with it
func embedsOf(st *types.Struct) []embed {
	var embeds []embed
	for i := range st.NumFields() {
		f := st.Field(i)
		tag, options, _ := strings.Cut(reflect.StructTag(st.Tag(i)).Get("db"), ",")
		switch {
		case slices.Contains(strings.Split(options, ","), "embed"):
			e := embed{column: cmp.Or(tag, str.Snake(f.Name()))}
			if inner, ok := f.Type().Underlying().(*types.Struct); ok {
				if first := firstColumnOf(f.Type(), inner); first != "" {
					e.first = e.column + "_" + first
				}
			}
			embeds = append(embeds, e)
		case f.Embedded() && tag == "":
			inner := f.Type()
			if p, ok := inner.Underlying().(*types.Pointer); ok {
				inner = p.Elem()
			}
			if s, ok := inner.Underlying().(*types.Struct); ok && !isTime(inner) {
				embeds = append(embeds, embedsOf(s)...)
			}
		}
	}

	return embeds
}
