package schema

import (
	"fmt"
	"go/types"
	"reflect"
	"slices"
	"strings"

	"go.laravel.com/str"
)

// A Reader reads schemas, each type's once.
type Reader struct {
	read map[types.Type]*Model
	// constant returns the string a method such as TableName returns, if
	// it's known.
	constant func(*types.Func) (string, bool)
}

// NewReader returns a Reader with nothing read yet. constant returns the
// string that a model's TableName or RouteKeyName method returns, when it
// can tell.
func NewReader(constant func(*types.Func) (string, bool)) *Reader {
	return &Reader{read: map[types.Type]*Model{}, constant: constant}
}

// Read returns t's schema, or nil when t isn't a type the framework would
// read the same way every time, such as a type parameter.
func (r *Reader) Read(t types.Type) *Model {
	t = types.Unalias(t)
	// An instance such as Box[int] isn't read: nothing here follows its
	// type arguments into the fields, so stay silent on it. Neither is a
	// type declared in a generic function, whose name isn't known.
	if n, ok := t.(*types.Named); ok && (n.TypeArgs().Len() > 0 || !TypeSpellable(n)) || HasTypeParam(t) {
		return nil
	}
	if m, ok := r.read[t]; ok {
		return m
	}
	m := r.readModel(t)
	m.table = r.table(t, m.Name)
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
	fn := readStringMethod(t, "TableName")
	if fn == nil {
		return str.Plural(str.Snake(name))
	}
	if table, ok := r.constantOf(fn); ok {
		return table
	}

	return ""
}

func (r *Reader) constantOf(fn *types.Func) (string, bool) {
	if r.constant == nil {
		return "", false
	}

	return r.constant(fn)
}

// readStringMethod returns the method of *t called name, when it is
// func() string, which the framework asks for as an interface such as
// interface{ TableName() string }, or nil.
func readStringMethod(t types.Type, name string) *types.Func {
	obj, _, _ := types.LookupFieldOrMethod(types.NewPointer(t), false, nil, name)
	fn, ok := obj.(*types.Func)
	if !ok {
		return nil
	}
	sig := fn.Signature()
	// A method with type parameters implements no interface.
	if sig.TypeParams().Len() > 0 || sig.Params().Len() != 0 || sig.Results().Len() != 1 || types.Unalias(sig.Results().At(0).Type()) != types.Typ[types.String] {
		return nil
	}

	return fn
}

// A reading is a model read in the order of the framework's readSchema,
// which panics at the first step that fails. A step either adds Issues,
// which the framework panics on in their order, or stops the read.
type reading struct {
	*Model
	stopped bool
}

// stop ends the read where the framework panics with problem, or, when
// spelled is false, in words this package can't tell. Issues found
// before come first, so then the model has no Problem.
func (r *reading) stop(problem string, spelled bool) {
	if r.stopped {
		return
	}
	r.stopped = true
	switch {
	case len(r.Issues) > 0:
	case spelled:
		r.Problem = problem
	default:
		r.opaque = true
	}
}

// add adds a step's issues, up to the first that this package can't
// spell, where it stops the read.
func (r *reading) add(issues []Issue) {
	for _, issue := range issues {
		if r.stopped {
			return
		}
		if issue.unspelled {
			r.stop("", false)
			return
		}
		r.Issues = append(r.Issues, issue)
	}
}

// readModel mirrors the framework's readSchema, step by step.
func (r *Reader) readModel(t types.Type) *Model {
	m := &reading{Model: &Model{Type: t, Model: t, Name: typeName(t)}}
	if p, ok := t.Underlying().(*types.Pointer); ok && isStructType(p.Elem()) {
		m.stop(fmt.Sprintf("a model is a struct value with an ID field, not a pointer: use %s instead of %s", TypeString(p.Elem()), TypeString(t)), TypeSpellable(t))
		return m.Model
	}
	st, ok := t.Underlying().(*types.Struct)
	if !ok {
		m.stop(fmt.Sprintf("a model is a struct with an ID field, but %s is a %s", TypeString(t), ReadKind(t)), TypeSpellable(t))
		return m.Model
	}

	relationsFrom := t
	if holdsJoinRow(t) {
		embedded, join, ok := joinRowModel(st)
		if !ok {
			m.stop(fmt.Sprintf("%s holds a join row, so it embeds the related model and has one other field, a struct tagged model:\"join\", as in struct { Role; Join Membership `model:\"join\"` }", TypeString(t)), TypeSpellable(t))
			return m.Model
		}
		m.JoinRow, m.Model.Model, m.Name = true, embedded.Type(), typeName(embedded.Type())
		// Every message of a join row names one of the two.
		if !TypeSpellable(t) || !TypeSpellable(embedded.Type()) {
			m.stop("", false)
		}
		relationsFrom = embedded.Type()
		// The framework reads the join row's columns with db.Fields.
		_, issues, ok := fieldColumns(join.Type(), nil, 0, nil)
		m.add(issues)
		if !ok {
			m.stop("", false)
		}
	}

	if name, problem, spelled := checkHooks(t); problem != "" || !spelled {
		m.stop(problem, spelled)
		m.WrongHook = name
	}

	embeds, ok := embedsOf(t, nil)
	m.embeds = embeds
	if !ok {
		m.stop("", false)
	}

	columns, fieldTypes, key, issues, ok := columnsOf(t)
	m.Columns, m.columnTypes = columns, fieldTypes
	m.add(issues)
	if !ok {
		m.stop("", false)
	}
	if key != nil {
		field, tag := columnFieldByIndex(st, key)
		m.Key = field.Type()
		if issue, ok := readKeyIssue(typeName(t), field, tag); ok {
			m.add([]Issue{issue})
		}
	} else {
		m.stop(fmt.Sprintf("a model's key is its ID field, but %s has no ID column", TypeString(t)), TypeSpellable(t))
	}

	r.routeColumn(m)

	relations, issues := relationsOf(m.Name, relationsFrom.Underlying().(*types.Struct))
	m.Relations = relations
	m.add(issues)

	return m.Model
}

// readKeyIssue mirrors the framework's keyGeneratorFor, which panics on a key
// tagged uuid or ulid whose type can't hold one. model is the name of the
// type read, and f the key, tagged tag.
func readKeyIssue(model string, f *types.Var, tag string) (Issue, bool) {
	_, raw, _ := strings.Cut(reflect.StructTag(tag).Get("db"), ",")
	options := strings.Split(raw, ",")
	uuid, ulid := slices.Contains(options, "uuid"), slices.Contains(options, "ulid")
	b, basic := f.Type().Underlying().(*types.Basic)
	isString := basic && b.Kind() == types.String
	n, named := types.Unalias(f.Type()).(*types.Named)
	isUUID := named && n.Obj().Pkg() != nil && n.Obj().Pkg().Path() == "github.com/google/uuid" && n.Obj().Name() == "UUID"
	var message string
	switch {
	case uuid && ulid:
		message = fmt.Sprintf("%s.%s can't be tagged with both uuid and ulid", model, f.Name())
	case ulid && !isString:
		message = fmt.Sprintf("%s.%s is tagged db:\",ulid\", so its type must be string (or a defined string type), not %s", model, f.Name(), TypeString(f.Type()))
	case uuid && !isUUID && !isString:
		message = fmt.Sprintf("%s.%s is tagged db:\",uuid\", so its type must be uuid.UUID or string, not %s", model, f.Name(), TypeString(f.Type()))
	default:
		return Issue{}, false
	}

	return Issue{f, message, !TypeSpellable(f.Type())}, true
}

// routeColumn mirrors the framework's routeColumn, which panics when the
// model's RouteKeyName names a column it doesn't have.
func (r *Reader) routeColumn(m *reading) {
	fn := readStringMethod(m.Type, "RouteKeyName")
	if fn == nil {
		return
	}
	column, ok := r.constantOf(fn)
	switch {
	case !ok:
		m.stop("", false)
	case !m.HasColumn(column):
		m.stop(fmt.Sprintf("%s's RouteKeyName names %q, which isn't one of its columns", m.Name, column), true)
	}
}

// ReadKind mirrors the name of t's reflect.Kind.
func ReadKind(t types.Type) string {
	switch u := t.Underlying().(type) {
	case *types.Basic:
		if u.Kind() == types.UnsafePointer {
			return "unsafe.Pointer"
		}
		// byte and rune are the kinds uint8 and int32.
		return types.Typ[u.Kind()].Name()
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
