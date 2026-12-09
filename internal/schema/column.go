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
	name  string
	index []int
	depth int
}

// columnsOf returns t's columns as db.Fields gives them, whether one of
// them is the model's key, and the db tags that db.Fields panics on.
//
//declscope:shared // read.go reads a model's columns with it
func columnsOf(t types.Type, st *types.Struct) ([]string, bool, []Issue) {
	columns, issues := fieldColumns(nameOf(t), st, nil, 0)
	kept := dedupeColumns(columns)
	names := make([]string, len(kept))
	for i, c := range kept {
		names[i] = c.name
	}

	return names, hasIDColumn(t, kept), issues
}

// firstColumnOf returns the first of t's columns, as db.Fields gives
// them, or "".
//
//declscope:shared // embed.go suggests an embed's first column
func firstColumnOf(t types.Type, st *types.Struct) string {
	columns, _ := fieldColumns(nameOf(t), st, nil, 0)
	if kept := dedupeColumns(columns); len(kept) > 0 {
		return kept[0].name
	}

	return ""
}

// fieldColumns mirrors db.Fields: a field's column is its db tag's name or
// its name in snake case, an embedded struct's fields are the model's own,
// and a db:",embed" field spans its struct's columns, each prefixed.
func fieldColumns(owner string, st *types.Struct, index []int, depth int) ([]column, []Issue) {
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
			if inner, ok := embedded.Underlying().(*types.Struct); ok && !isTime(embedded) && allocatable {
				cs, is := fieldColumns(nameOf(embedded), inner, at, depth+1)
				out, issues = append(out, cs...), append(issues, is...)
				continue
			}
		}
		if !f.Exported() {
			continue
		}
		name := cmp.Or(tag, str.Snake(f.Name()))
		if slices.Contains(strings.Split(options, ","), "embed") {
			inner, ok := f.Type().Underlying().(*types.Struct)
			if !ok || isTime(f.Type()) {
				issues = append(issues, Issue{f, fmt.Sprintf(`%s.%s is tagged db:",embed", so it's a struct whose fields are columns, but it's a %s`, owner, f.Name(), typeString(f.Type()))})
				continue
			}
			cs, is := fieldColumns(nameOf(f.Type()), inner, at, 0)
			issues = append(issues, is...)
			for _, c := range dedupeColumns(cs) {
				out = append(out, column{name + "_" + c.name, c.index, depth})
			}
			continue
		}
		out = append(out, column{name, at, depth})
	}

	return out, issues
}

// dedupeColumns keeps one column of each name, the shallowest, or the
// first of those as deep, as db.Fields does.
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

// hasIDColumn mirrors the framework's key: the field that reflect's
// FieldByName finds for ID, which must also be a column.
func hasIDColumn(t types.Type, columns []column) bool {
	index, ok := columnFieldByName(t, "ID")

	return ok && slices.ContainsFunc(columns, func(c column) bool { return slices.Equal(c.index, index) })
}

// columnFieldByName mirrors reflect's FieldByName, which the framework
// finds a model's key with: a breadth-first search, one depth at a time,
// for the one field called name at the shallowest depth that has any. Two
// at that depth annihilate each other, and so does a struct that is
// reached twice at one depth, since each of its fields is then reached
// twice. A struct already searched at a shallower depth is skipped.
//
// reflect tells structs apart by their type, so two named types with the
// same fields are two structs here too.
func columnFieldByName(t types.Type, name string) ([]int, bool) {
	type scan struct {
		typ   types.Type
		st    *types.Struct
		index []int
	}
	var visited []types.Type
	st, ok := t.Underlying().(*types.Struct)
	if !ok {
		return nil, false
	}
	next := []scan{{t, st, nil}}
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
