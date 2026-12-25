// Package declared reads a searchable model from its Go type the way
// go.laravel.com/search's New reads those of laravel.Options.Searchable: its
// search tags, or those of the struct that its SearchDocument method returns,
// and its optional methods.
//
//declscope:core
package declared

import (
	"cmp"
	"fmt"
	"go/types"
	"reflect"
	"slices"

	"github.com/mpyw/laravel-go-lint/internal/model/schema"
	"github.com/mpyw/laravel-go-lint/internal/suggest"
)

// A Model is a searchable model.
type Model struct {
	// Problems are the errors that New returns for the model, without their
	// "search: " prefix. New returns those of all the tags together, and the
	// first of the methods' once the tags are right.
	Problems []Problem

	typ types.Type //declscope:shared // method.go and tag.go name it
	// tagged is the struct whose tags declare the index: typ, or, when document
	// is true, the one that SearchDocument returns.
	tagged   types.Type //declscope:shared // method.go sets it, and tag.go names it
	document bool       //declscope:shared // method.go sets it
	// unread reports that New refuses the tags, or a SearchDocument that would
	// give them, so that no search of the model runs.
	unread  bool //declscope:shared // method.go sets it
	key     string
	columns []schema.ColumnField
	fields  map[string]tagField
}

// A Problem is an error of New's, and the hint after it, or "".
type Problem struct{ Words, Hint string }

// Read returns the searchable model t, or nil when the framework can't use t as
// a model, or reads it in a way that isn't known. modeltag and modelcolumn report
// what is wrong with a model as such.
func Read(reader *schema.Reader, t types.Type) *Model {
	s := reader.Read(t)
	if s == nil || !s.Usable() || s.JoinRow {
		return nil
	}
	m := &Model{typ: t, tagged: t, fields: map[string]tagField{}}
	m.readDocumentMethod(s.Name)
	if !m.unread {
		m.readFields()
	}
	m.readMethods(reader, s)

	return m
}

// problem adds an error of New's, with a hint or "". One with a type whose text isn't
// known is left out.
//
//declscope:shared // method.go and tag.go add theirs
func (m *Model) problem(hint, format string, args ...any) {
	if words := schema.TypeWords(format, args...); words != "" {
		m.Problems = append(m.Problems, Problem{words, hint})
	}
}

// readFields mirrors declare (search/tags.go:23). The two errors of a tag that does
// nothing where it is aren't reported (search/tags.go:47, :62), but New refuses the
// model for them.
func (m *Model) readFields() {
	model, _ := schema.ColumnFields(m.typ)
	id, _ := schema.ColumnID(m.typ)
	m.key = model[columnAt(model, id)].Column

	columns, ok := schema.ColumnFields(m.tagged)
	if !ok {
		m.unread = true
		return
	}
	m.columns = columns
	searched := false
	for _, f := range visibleFields(m.tagged) {
		tag, ok := reflect.StructTag(f.tag).Lookup("search")
		if !ok {
			continue
		}
		at := columnAt(columns, f.index)
		if at < 0 {
			m.unread = true
			continue
		}
		// A document struct holds the key under the key's column.
		field, ok := m.readTag(f.field, tag, columns[at].Column == m.key)
		if !ok {
			m.unread = true
			continue
		}
		m.fields[columns[at].Column] = field
		searched = searched || field.text
	}
	if m.document && slices.ContainsFunc(visibleFields(m.typ), func(f visibleField) bool {
		_, ok := reflect.StructTag(f.tag).Lookup("search")
		return ok
	}) {
		m.unread = true
	}
	if !m.unread && !searched {
		m.unread = true
		m.problem("", `%s has no field that a search matches: tag the fields to search with search:"text", search:"prefix", or search:"fulltext", such as a Title string field`, m.tagged)
	}
}

// columnAt returns the place in columns of the one whose field is at index, or -1.
func columnAt(columns []schema.ColumnField, index []int) int {
	return slices.IndexFunc(columns, func(c schema.ColumnField) bool { return slices.Equal(c.Index, index) })
}

// A Use is what a search does with a column, and the tag option that allows it.
type Use struct{ action, option string }

// The uses of a column.
var (
	Filter = Use{"filter", "filterable"}
	Sort   = Use{"sort", "sortable"}
)

// Refused returns the error of each search that uses column so, without its
// "search: " prefix, and the hint after it. The error's words are "" when there is
// none, or when no search of the model runs at all (check, search/query.go:399).
// Unnamed is the method that takes column when it is given none, or "" when the call
// names column.
func (m *Model) Refused(column string, use Use, unnamed string) Problem {
	if m.unread || m.allows(column, use) {
		return Problem{}
	}
	if at := slices.IndexFunc(m.columns, func(c schema.ColumnField) bool { return c.Column == column }); at >= 0 {
		return Problem{Words: schema.TypeWords("a search of `%s` can't %s on `%s`, which isn't tagged `search:%q`; add `%[4]s` to the search tag of `%[6]s`'s `%[5]s` field", m.typ, use.action, column, use.option, m.columns[at].Field.Name(), m.tagged)}
	}
	near := suggest.Nearest(column, m.allowed(use))
	if m.document {
		return Problem{schema.TypeWords("`%s` has no field for `%s`; `%s`'s SearchDocument returns a `%[1]s`, whose fields replace the model's in the index, so add the field to `%[1]s`, tagged `search:%[4]q`", m.tagged, column, m.typ, use.option), suggest.Hint(near)}
	}
	fix := suggest.Hint(near)
	if unnamed != "" {
		fix = fmt.Sprintf("give %s a column, such as %q: without one, it sorts by %s", unnamed, cmp.Or(near, m.key), column)
	}

	return Problem{schema.TypeWords("`%s` has no column `%s`", m.tagged, column), fix}
}

// Runs reports whether a search of the model gets to its own mistakes: New refuses no
// tag of the model, so that the model can be listed.
func (m *Model) Runs() bool { return !m.unread }

// allows reports whether a search may use column so. The key's needs no tag.
func (m *Model) allows(column string, use Use) bool {
	field := m.fields[column]

	return column == m.key || use == Filter && field.filters || use == Sort && field.sorts
}

// allowed returns the columns that a search may use so.
func (m *Model) allowed(use Use) []string {
	names := []string{m.key}
	for _, c := range m.columns {
		if c.Column != m.key && m.allows(c.Column, use) {
			names = append(names, c.Column)
		}
	}

	return names
}
