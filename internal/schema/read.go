package schema

import (
	"fmt"
	"go/types"

	"go.laravel.com/str"
)

// A Reader reads schemas, each type's once.
type Reader struct {
	read map[types.Type]*Model
	// tableName returns what a TableName method returns, if it's known.
	tableName func(*types.Func) (string, bool)
}

// NewReader returns a Reader with nothing read yet. tableName returns the
// table that a model's TableName method returns, when it can tell.
func NewReader(tableName func(*types.Func) (string, bool)) *Reader {
	return &Reader{read: map[types.Type]*Model{}, tableName: tableName}
}

// Read returns t's schema, or nil when t isn't a type the framework would
// read the same way every time, such as a type parameter.
func (r *Reader) Read(t types.Type) *Model {
	t = types.Unalias(t)
	// reflect names an instance such as Box[int] with its type arguments,
	// spelled in a way this package doesn't mirror, so its table and its
	// messages aren't known.
	if n, ok := t.(*types.Named); ok && n.TypeArgs().Len() > 0 || HasTypeParam(t) {
		return nil
	}
	if m, ok := r.read[t]; ok {
		return m
	}
	m := readModel(t)
	m.Table = r.table(t, m.Name)
	r.read[t] = m

	return m
}

// ModelOf returns the model that t reads, as Model.Model, or nil.
func (r *Reader) ModelOf(t types.Type) types.Type {
	if m := r.Read(t); m != nil {
		return m.Model
	}

	return nil
}

// table mirrors the framework's table: the model's name made plural in
// snake case, unless the type has a TableName method.
func (r *Reader) table(t types.Type, name string) string {
	obj, _, _ := types.LookupFieldOrMethod(types.NewPointer(t), false, nil, "TableName")
	fn, ok := obj.(*types.Func)
	// The framework asks for interface{ TableName() string }, so a
	// TableName of another signature leaves the table alone.
	if !ok {
		return str.Plural(str.Snake(name))
	}
	sig := fn.Signature()
	if sig.Params().Len() != 0 || sig.Results().Len() != 1 || types.Unalias(sig.Results().At(0).Type()) != types.Typ[types.String] {
		return str.Plural(str.Snake(name))
	}
	if r.tableName != nil {
		if table, ok := r.tableName(fn); ok {
			return table
		}
	}

	return ""
}

// readModel mirrors the framework's readSchema.
func readModel(t types.Type) *Model {
	m := &Model{Type: t, Model: t, Name: nameOf(t)}
	if p, ok := t.Underlying().(*types.Pointer); ok && isStruct(p.Elem()) {
		m.Problem = fmt.Sprintf("a model is a struct value with an ID field, not a pointer: use %s instead of %s", typeString(p.Elem()), typeString(t))
		return m
	}
	st, ok := t.Underlying().(*types.Struct)
	if !ok {
		m.Problem = fmt.Sprintf("a model is a struct with an ID field, but %s is a %s", typeString(t), readKind(t))
		return m
	}

	relationsFrom := st
	if holdsJoinRow(t) {
		embedded, ok := joinRowModel(st)
		if !ok {
			m.Problem = fmt.Sprintf("%s holds a join row, so it embeds the related model and has one other field, a struct tagged model:\"join\", as in struct { Role; Join Membership `model:\"join\"` }", typeString(t))
			return m
		}
		m.JoinRow, m.Model, m.Name = true, embedded.Type(), nameOf(embedded.Type())
		relationsFrom = embedded.Type().Underlying().(*types.Struct)
	}

	columns, hasID, issues := columnsOf(t, st)
	m.Columns, m.Issues = columns, issues
	if !hasID {
		m.Problem = fmt.Sprintf("a model's key is its ID field, but %s has no ID column", typeString(t))
	}
	m.embeds = embedsOf(st)
	relations, issues := relationsOf(m.Name, relationsFrom)
	m.Relations = relations
	m.Issues = append(m.Issues, issues...)

	return m
}

// readKind mirrors reflect's Kind names for the kinds a model can't be.
func readKind(t types.Type) string {
	switch u := t.Underlying().(type) {
	case *types.Basic:
		return u.Name()
	case *types.Pointer:
		return "ptr"
	case *types.Slice:
		return "slice"
	case *types.Array:
		return "array"
	case *types.Map:
		return "map"
	case *types.Chan:
		return "chan"
	case *types.Signature:
		return "func"
	case *types.Interface:
		return "interface"
	}

	return "struct"
}
