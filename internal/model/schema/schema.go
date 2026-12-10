// Package schema reads a model's schema from its Go type the way
// go.laravel.com/model reads it with reflection: its columns, the columns
// its embedded structs span, and its relationships with their aggregates.
//
// Each rule here mirrors one in the framework, which panics when a program
// breaks it. The analyzers report only what the framework would panic on,
// so a rule that this package can't follow exactly leaves the model
// unknown rather than guessing.
//
//declscope:core
//declscope:shared // the model every file of the package reads and fills
package schema

import (
	"go/types"
	"slices"
	"strings"
)

// A Model is the schema the framework reads for a Go type.
type Model struct {
	// Type is the type the schema is read for.
	Type types.Type
	// Model is the model whose table the schema reads: Type, or the model
	// that Type embeds when Type holds a join row.
	Model types.Type
	// Name is the model's name, as the framework's messages give it.
	Name string
	// table is the model's table, or "" when the model names its own with
	// a TableName method whose result isn't known.
	table string
	// JoinRow reports whether Type holds a join row, as in
	// struct { Role; Join Membership `model:"join"` }.
	JoinRow bool
	// Problem says why the framework panics reading Type as a model, or is
	// empty. It is set only when that panic comes before any of Issues.
	Problem string
	// opaque reports that the framework panics, or overflows its stack,
	// reading Type, in words this package can't tell: with two wrong
	// hooks, on a RouteKeyName whose result isn't known, on embedded
	// structs that reach themselves, or on a type that reflect may write
	// otherwise. It is set only when that comes before any of Issues.
	// Problem is then empty, and the model isn't Usable.
	opaque bool
	// Issues are the mistakes in Type's model and db tags, each of which
	// makes the framework panic when it reads the schema.
	Issues []Issue
	// Columns are the model's columns, in the order of its fields.
	Columns []string
	// columnTypes are the types of Columns' fields.
	columnTypes []types.Type
	// Key is the type of the model's key, its ID field, or nil.
	Key types.Type
	// embeds are the columns that db:",embed" fields and embedded structs
	// name, which some writes and Where accept for every column they span.
	embeds    []embed
	Relations []*Relation
}

// An Issue is a field whose tag the framework can't read, with the
// framework's message, less its "model: " or "db: " prefix.
type Issue struct {
	Field   *types.Var
	Message string
	// unspelled reports that Message names a type that reflect may write
	// otherwise, so the read stops there without the Issue.
	unspelled bool
}

// Usable reports whether the schema reads without a panic, so that the
// framework gets as far as checking the names a call passes.
func (m *Model) Usable() bool {
	return m.Problem == "" && !m.opaque && len(m.Issues) == 0
}

// HasColumn reports whether column is one of the model's columns.
func (m *Model) HasColumn(column string) bool {
	return slices.Contains(m.Columns, column)
}

// ColumnType returns the type of the field that holds column, and false
// when column isn't one of the model's.
func (m *Model) ColumnType(column string) (types.Type, bool) {
	i := slices.Index(m.Columns, column)
	if i < 0 {
		return nil, false
	}

	return m.columnTypes[i], true
}

// ReadColumn mirrors the framework's schema.column, which checks the
// column a read names. It returns the column the framework looks up, after
// it cuts a JSON path, spaces and the model's table. It returns false for
// another table's column, which the framework leaves alone, and for a
// qualified column when the model's table isn't known.
func (m *Model) ReadColumn(column string) (string, bool) {
	before, _, _ := strings.Cut(column, "->")
	table, name, qualified := strings.Cut(strings.TrimSpace(before), ".")
	switch {
	case !qualified:
		return table, true
	case m.table != "" && table == m.table:
		return name, true
	}

	return "", false
}

// HasEmbed reports whether column names an embedded struct's columns.
func (m *Model) HasEmbed(column string) bool {
	return slices.ContainsFunc(m.embeds, func(e embed) bool { return e.column == column })
}

// EmbedFirst returns the first column that the embed called column spans,
// or "" when column names none, or when the embed spans no columns. The
// framework's message names that column, so with none it raises an index
// out of range instead, which isn't a report.
func (m *Model) EmbedFirst(column string) string {
	for _, e := range m.embeds {
		if e.column == column {
			return e.first
		}
	}

	return ""
}

// Relation returns the relationship called name, or nil. When two fields
// have that name in snake case, as UserID and UserId do, the framework
// finds the last.
func (m *Model) Relation(name string) *Relation {
	for _, r := range slices.Backward(m.Relations) {
		if r.Name == name {
			return r
		}
	}

	return nil
}

// RelationNames returns the names of the model's relationships.
func (m *Model) RelationNames() []string {
	names := make([]string, len(m.Relations))
	for i, r := range m.Relations {
		names[i] = r.Name
	}

	return names
}

// A Kind is a relationship's kind, the first word of its model tag.
type Kind string

// The kinds the framework knows.
const (
	BelongsTo      Kind = "belongs_to"
	HasOne         Kind = "has_one"
	HasMany        Kind = "has_many"
	BelongsToMany  Kind = "belongs_to_many"
	MorphTo        Kind = "morph_to"
	MorphOne       Kind = "morph_one"
	MorphMany      Kind = "morph_many"
	MorphToMany    Kind = "morph_to_many"
	MorphedByMany  Kind = "morphed_by_many"
	HasOneThrough  Kind = "has_one_through"
	HasManyThrough Kind = "has_many_through"
)

// Joined reports whether the kind links its models through a join table.
func (k Kind) Joined() bool {
	return k == BelongsToMany || k == MorphToMany || k == MorphedByMany
}

// Through reports whether the kind reaches its models through another
// model.
func (k Kind) Through() bool {
	return k == HasOneThrough || k == HasManyThrough
}

// HasTypeParam reports whether t mentions a type parameter, so that what
// it is depends on an instantiation the analysis doesn't see.
func HasTypeParam(t types.Type) bool {
	return hasTypeParamIn(t, map[types.Type]bool{})
}

// hasTypeParamIn is HasTypeParam, which looks into the fields of a type
// declared inside a generic function, as in type row struct{ Owner *T }.
//
//declscope:private // HasTypeParam's recursion
func hasTypeParamIn(t types.Type, seen map[types.Type]bool) bool {
	if seen[t] {
		return false
	}
	seen[t] = true
	switch t := types.Unalias(t).(type) {
	case *types.TypeParam:
		return true
	case *types.Named:
		for a := range t.TypeArgs().Types() {
			if hasTypeParamIn(a, seen) {
				return true
			}
		}
		return hasTypeParamIn(t.Underlying(), seen)
	case *types.Struct:
		for f := range t.Fields() {
			if hasTypeParamIn(f.Type(), seen) {
				return true
			}
		}
	case *types.Pointer:
		return hasTypeParamIn(t.Elem(), seen)
	case *types.Slice:
		return hasTypeParamIn(t.Elem(), seen)
	case *types.Array:
		return hasTypeParamIn(t.Elem(), seen)
	case *types.Map:
		return hasTypeParamIn(t.Key(), seen) || hasTypeParamIn(t.Elem(), seen)
	}

	return false
}

func isStruct(t types.Type) bool {
	_, ok := t.Underlying().(*types.Struct)
	return ok
}

func isTime(t types.Type) bool {
	n, ok := types.Unalias(t).(*types.Named)
	return ok && n.Obj().Pkg() != nil && n.Obj().Pkg().Path() == "time" && n.Obj().Name() == "Time"
}

// nameOf mirrors reflect's Type.Name: a named type's name, with an
// instance's type arguments, or "".
func nameOf(t types.Type) string {
	n, ok := types.Unalias(t).(*types.Named)
	if !ok {
		return ""
	}
	if n.Obj().Pkg() == nil {
		return n.Obj().Name()
	}

	// TypeString writes the package's name, a dot, and the type's name.
	return TypeString(n)[len(n.Obj().Pkg().Name())+1:]
}
