package schema

import (
	"cmp"
	"fmt"
	"go/types"
	"reflect"
	"slices"
	"strings"

	"go.laravel.com/str"
)

type column struct {
	name string
	//declscope:shared(test) // oracle_test.go reads the framework's column order through it
	index []int
	depth int
}

// columnsOf returns t's columns as db.Fields gives them, the types of
// their fields, the index of the one that is the model's key, or nil, and
// the db tags that db.Fields panics on. It reports false when db.Fields
// would recurse until the stack overflows, after the tags it panics on
// before that.
//
//declscope:shared // read.go reads a model's columns with it
func columnsOf(t types.Type) ([]string, []types.Type, []int, []Issue, bool) {
	columns, issues, ok := fieldColumns(t, nil, 0, nil)
	if !ok {
		return nil, nil, nil, issues, false
	}
	kept := dedupeColumns(columns)
	names := make([]string, len(kept))
	fieldTypes := make([]types.Type, len(kept))
	st := t.Underlying().(*types.Struct)
	for i, c := range kept {
		f, _ := columnFieldByIndex(st, c.index)
		names[i], fieldTypes[i] = c.name, f.Type()
	}

	return names, fieldTypes, columnKeyIndex(t, kept), issues, true
}

// A ColumnField is a column of a struct, with the field that holds it.
type ColumnField struct {
	Column string
	Field  *types.Var
	// Index is the field's place, as reflect's FieldByIndex takes it.
	Index []int
}

// ColumnFields returns the columns of t, a struct, as db.Fields gives them. It
// reports false when db.Fields panics on t, or would recurse until the stack
// overflows.
func ColumnFields(t types.Type) ([]ColumnField, bool) {
	columns, issues, ok := fieldColumns(t, nil, 0, nil)
	if !ok || len(issues) > 0 {
		return nil, false
	}
	var fields []ColumnField
	for _, c := range dedupeColumns(columns) {
		f, _ := columnFieldByIndex(t.Underlying().(*types.Struct), c.index)
		fields = append(fields, ColumnField{c.name, f, c.index})
	}

	return fields, true
}

// firstColumnOf returns the first of t's columns, as db.Fields gives
// them, or "" when it has none or db.Fields would recurse forever on it.
//
//declscope:shared // embed.go suggests an embed's first column
func firstColumnOf(t types.Type) string {
	columns, _, ok := fieldColumns(t, nil, 0, nil)
	if kept := dedupeColumns(columns); ok && len(kept) > 0 {
		return kept[0].name
	}

	return ""
}

// fieldColumns mirrors db.Fields: a field's column is its db tag's name or
// its name in snake case, an embedded struct's fields are the model's own,
// and a db:",embed" field spans its struct's columns, each prefixed.
//
// path holds the structs that db.Fields is in the middle of reading, which
// it hasn't cached yet. A struct that reaches one of them, as one that
// embeds a pointer to itself does, makes it recurse until the stack
// overflows, and fieldColumns then reports false.
//
//declscope:shared // read.go reads the join row's columns the way db.Fields does
func fieldColumns(t types.Type, index []int, depth int, path []types.Type) ([]column, []Issue, bool) {
	st := t.Underlying().(*types.Struct)
	path = append(slices.Clip(path), t)
	reaches := func(inner types.Type) bool {
		return slices.ContainsFunc(path, func(p types.Type) bool { return types.Identical(p, inner) })
	}
	var out []column
	var issues []Issue
	for i := range st.NumFields() {
		f := st.Field(i)
		tags := reflect.StructTag(st.Tag(i))
		tag, options, _ := strings.Cut(tags.Get("db"), ",")
		if _, relationship := tags.Lookup("model"); tag == "-" || relationship {
			continue
		}
		at := append(slices.Clone(index), i)
		if f.Embedded() && tag == "" {
			embedded := f.Type()
			p, pointer := embedded.Underlying().(*types.Pointer)
			if pointer {
				embedded = p.Elem()
			}
			allocatable := f.Exported() || !pointer
			if isStructType(embedded) && !isTimeType(embedded) && allocatable {
				if reaches(embedded) {
					return out, issues, false
				}
				cs, is, ok := fieldColumns(embedded, at, depth+1, path)
				out, issues = append(out, cs...), append(issues, is...)
				if !ok {
					return out, issues, false
				}
				continue
			}
		}
		if !f.Exported() {
			continue
		}
		name := cmp.Or(tag, str.Snake(f.Name()))
		if slices.Contains(strings.Split(options, ","), "embed") {
			if !isStructType(f.Type()) || isTimeType(f.Type()) {
				message := fmt.Sprintf(`%s.%s is tagged db:",embed", so it's a struct whose fields are columns, but it's a %s`, typeName(t), f.Name(), TypeString(f.Type()))
				issues = append(issues, Issue{f, message, !TypeSpellable(t) || !TypeSpellable(f.Type())})
				continue
			}
			if reaches(f.Type()) {
				return out, issues, false
			}
			cs, is, ok := fieldColumns(f.Type(), at, 0, path)
			issues = append(issues, is...)
			if !ok {
				return out, issues, false
			}
			for _, c := range dedupeColumns(cs) {
				out = append(out, column{name + "_" + c.name, c.index, depth})
			}
			continue
		}
		out = append(out, column{name, at, depth})
	}

	return out, issues, true
}

// dedupeColumns keeps one column of each name, the shallowest, or the
// first of those as deep, as db.Fields does.
//
//declscope:shared(test) // oracle_test.go reads the framework's column order through it
func dedupeColumns(columns []column) []column {
	var kept []column
	for _, c := range columns {
		i := slices.IndexFunc(kept, func(k column) bool { return k.name == c.name })
		switch {
		case i < 0:
			kept = append(kept, c)
		case c.depth < kept[i].depth:
			kept[i] = c
		}
	}

	return kept
}

// columnKeyIndex mirrors the framework's key: the field that reflect's
// FieldByName finds for ID, which must also be a column. It returns the
// field's index, or nil.
func columnKeyIndex(t types.Type, columns []column) []int {
	index, ok := columnFieldByName(t, "ID")
	if !ok || !slices.ContainsFunc(columns, func(c column) bool { return slices.Equal(c.index, index) }) {
		return nil
	}

	return index
}

// columnFieldByIndex mirrors reflect's FieldByIndex: the field at index, through
// embedded structs and pointers to them, with its tag.
//
//declscope:shared // read.go finds the key field by its index
func columnFieldByIndex(st *types.Struct, index []int) (*types.Var, string) {
	for {
		f, tag := st.Field(index[0]), st.Tag(index[0])
		if index = index[1:]; len(index) == 0 {
			return f, tag
		}
		inner := f.Type()
		if p, ok := inner.Underlying().(*types.Pointer); ok {
			inner = p.Elem()
		}
		st = inner.Underlying().(*types.Struct)
	}
}

// columnFieldByName mirrors reflect's FieldByName, which the framework
// finds a model's key with: a breadth-first search, one depth at a time,
// for the one field called name at the shallowest depth that has any. Two
// at that depth annihilate each other, and so does a struct that is
// reached twice at one depth, since each of its fields is then reached
// twice. A struct already searched at a shallower depth is skipped.
//
// reflect tells structs apart by their type, so two named types with the
// same fields are two structs here too. t is a struct.
func columnFieldByName(t types.Type, name string) ([]int, bool) {
	type scan struct {
		typ   types.Type
		st    *types.Struct
		index []int
	}
	var visited []types.Type
	next := []scan{{t, t.Underlying().(*types.Struct), nil}}
	var nextCount map[int]int
	for len(next) > 0 {
		current := next
		count := nextCount
		next, nextCount = nil, nil
		var found []int
		ok := false
		for at, c := range current {
			if slices.ContainsFunc(visited, func(v types.Type) bool { return types.Identical(v, c.typ) }) {
				continue
			}
			visited = append(visited, c.typ)
			for i := range c.st.NumFields() {
				f := c.st.Field(i)
				if f.Name() == name {
					if count[at] > 1 || ok {
						return nil, false
					}
					found, ok = append(slices.Clone(c.index), i), true
					continue
				}
				if ok || !f.Embedded() {
					continue
				}
				inner := f.Type()
				if p, isPointer := inner.Underlying().(*types.Pointer); isPointer {
					inner = p.Elem()
				}
				s, isStruct := inner.Underlying().(*types.Struct)
				if !isStruct {
					continue
				}
				if k := slices.IndexFunc(next, func(n scan) bool { return types.Identical(n.typ, inner) }); k >= 0 {
					nextCount[k] = 2
					continue
				}
				if nextCount == nil {
					nextCount = map[int]int{}
				}
				nextCount[len(next)] = 1
				if count[at] > 1 {
					nextCount[len(next)] = 2
				}
				next = append(next, scan{inner, s, append(slices.Clone(c.index), i)})
			}
		}
		if ok {
			return found, true
		}
	}

	return nil, false
}

// ColumnID returns the index of the field that reflect's FieldByName finds
// for ID in t, a struct, whether or not it is a column. The framework's
// factories read a parent's ID with it.
func ColumnID(t types.Type) ([]int, bool) {
	return columnFieldByName(t, "ID")
}
