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
	"unicode"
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
	// Table is the model's table, or "" when the model names its own with
	// a TableName method whose result isn't known.
	Table string
	// JoinRow reports whether Type holds a join row, as in
	// struct { Role; Join Membership `model:"join"` }.
	JoinRow bool
	// Problem says why the framework panics reading Type as a model, or is
	// empty.
	Problem string
	// Issues are the mistakes in Type's model and db tags, each of which
	// makes the framework panic when it reads the schema.
	Issues []Issue
	// Columns are the model's columns, in the order of its fields.
	Columns []string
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
}

// Usable reports whether the schema reads without a panic, so that the
// framework gets as far as checking the names a call passes.
func (m *Model) Usable() bool {
	return m.Problem == "" && len(m.Issues) == 0
}

// HasColumn reports whether column is one of the model's columns.
func (m *Model) HasColumn(column string) bool {
	return slices.Contains(m.Columns, column)
}

// HasEmbed reports whether column names an embedded struct's columns.
func (m *Model) HasEmbed(column string) bool {
	return slices.ContainsFunc(m.embeds, func(e embed) bool { return e.column == column })
}

// EmbedFirst returns the first column that the embed called column spans,
// or "" when column names none.
func (m *Model) EmbedFirst(column string) string {
	for _, e := range m.embeds {
		if e.column == column {
			return e.first
		}
	}

	return ""
}

// Relation returns the relationship called name, or nil.
func (m *Model) Relation(name string) *Relation {
	i := slices.IndexFunc(m.Relations, func(r *Relation) bool { return r.Name == name })
	if i < 0 {
		return nil
	}

	return m.Relations[i]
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

// nameOf mirrors reflect's Type.Name: a named type's name, or "".
func nameOf(t types.Type) string {
	if n, ok := types.Unalias(t).(*types.Named); ok {
		return n.Obj().Name()
	}

	return ""
}

// typeString writes t as reflect does, qualified by package name.
func typeString(t types.Type) string {
	return TypeString(t)
}

// TypeString writes t as reflect's String does: qualified by package
// name, and with any written interface {}.
func TypeString(t types.Type) string {
	s := types.TypeString(t, func(p *types.Package) string { return p.Name() })
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		word := func(c byte) bool {
			return c == '_' || c == '.' || unicode.IsLetter(rune(c)) || unicode.IsDigit(rune(c))
		}
		if strings.HasPrefix(s[i:], "any") && (i == 0 || !word(s[i-1])) && (i+3 == len(s) || !word(s[i+3])) {
			b.WriteString("interface {}")
			i += 2
			continue
		}
		b.WriteByte(s[i])
	}

	return b.String()
}
