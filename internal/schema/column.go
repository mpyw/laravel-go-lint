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
	obj, index, _ := types.LookupFieldOrMethod(t, false, nil, "ID")
	if _, ok := obj.(*types.Var); !ok {
		return false
	}

	return slices.ContainsFunc(columns, func(c column) bool { return slices.Equal(c.index, index) })
}

// embedColumns mirrors the framework's embedsOf: a db:",embed" field's
// column, and those of embedded structs.
//
//declscope:shared // read.go reads a model's embeds with it
func embedColumns(st *types.Struct) []string {
	var embeds []string
	for i := range st.NumFields() {
		f := st.Field(i)
		tag, options, _ := strings.Cut(reflect.StructTag(st.Tag(i)).Get("db"), ",")
		switch {
		case slices.Contains(strings.Split(options, ","), "embed"):
			embeds = append(embeds, cmp.Or(tag, str.Snake(f.Name())))
		case f.Embedded() && tag == "":
			inner := f.Type()
			if p, ok := inner.Underlying().(*types.Pointer); ok {
				inner = p.Elem()
			}
			if s, ok := inner.Underlying().(*types.Struct); ok && !isTime(inner) {
				embeds = append(embeds, embedColumns(s)...)
			}
		}
	}

	return embeds
}
