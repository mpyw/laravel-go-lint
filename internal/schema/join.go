package schema

import (
	"go/types"
	"reflect"
)

// holdsJoinRow reports whether t is a struct with a field tagged
// model:"join".
//
//declscope:shared // read.go and relation.go tell element types apart with it
func holdsJoinRow(t types.Type) bool {
	st, ok := t.Underlying().(*types.Struct)
	if !ok {
		return false
	}
	for i := range st.NumFields() {
		if reflect.StructTag(st.Tag(i)).Get("model") == "join" {
			return true
		}
	}

	return false
}

// joinRowModel returns the model that st embeds and its join row's field,
// when st holds a join row and has the shape the framework's elementOf
// asks of one.
//
//declscope:shared // read.go reads an element type's model with it
func joinRowModel(st *types.Struct) (embedded, join *types.Var, ok bool) {
	for i := range st.NumFields() {
		f := st.Field(i)
		_, isStruct := f.Type().Underlying().(*types.Struct)
		switch {
		case reflect.StructTag(st.Tag(i)).Get("model") == "join" && isStruct:
			join = f
		case f.Embedded() && isStruct && f.Exported():
			embedded = f
		}
	}

	return embedded, join, st.NumFields() == 2 && embedded != nil && join != nil
}
