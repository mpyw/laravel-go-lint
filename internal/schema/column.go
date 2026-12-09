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
	st, ok := t.Underlying().(*types.Struct)
	if !ok {
		return false
	}
	index, ok := columnFieldByName(st, "ID")

	return ok && slices.ContainsFunc(columns, func(c column) bool { return slices.Equal(c.index, index) })
}

// columnFieldByName mirrors reflect's FieldByName: the shallowest field called
// name, through embedded structs and pointers to them, unless two are as
// shallow. Methods don't count, as they do for types.LookupFieldOrMethod.
func columnFieldByName(st *types.Struct, name string) ([]int, bool) {
	type candidate struct {
		st    *types.Struct
		index []int
	}
	level := []candidate{{st, nil}}
	seen := map[*types.Struct]bool{}
	for len(level) > 0 {
		var found [][]int
		var next []candidate
		for _, c := range level {
			if seen[c.st] {
				continue
			}
			seen[c.st] = true
			for i := range c.st.NumFields() {
				f := c.st.Field(i)
				at := append(slices.Clone(c.index), i)
				if f.Name() == name {
					found = append(found, at)
					continue
				}
				if !f.Embedded() {
					continue
				}
				inner := f.Type()
				if p, ok := inner.Underlying().(*types.Pointer); ok {
					inner = p.Elem()
				}
				if s, ok := inner.Underlying().(*types.Struct); ok {
					next = append(next, candidate{s, at})
				}
			}
		}
		switch len(found) {
		case 0:
			level = next
		case 1:
			return found[0], true
		default:
			return nil, false
		}
	}

	return nil, false
}
