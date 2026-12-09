// Package modeltag defines an analyzer that reports model and db struct
// tags that go.laravel.com/model would panic on: when it reads the model's
// schema, or when it first uses a relationship whose tag names something
// the models don't have.
package modeltag

import (
	"cmp"
	"fmt"
	"go/ast"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/mpyw/laravel-go-lint/internal/schema"
	"github.com/mpyw/laravel-go-lint/internal/tables"
)

// Analyzer reports model and db struct tags that the framework would panic
// on.
var Analyzer = &analysis.Analyzer{
	Name:     "modeltag",
	Doc:      "report model and db struct tags that go.laravel.com/model would panic on",
	URL:      "https://github.com/mpyw/laravel-go-lint#modeltag",
	Requires: []*analysis.Analyzer{inspect.Analyzer, tables.Analyzer},
	Run:      run,
}

func run(pass *analysis.Pass) (any, error) {
	insp := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	reader := schema.NewReader(pass.ResultOf[tables.Analyzer].(tables.Tables).Lookup)
	for cur := range insp.Root().Preorder((*ast.TypeSpec)(nil)) {
		spec := cur.Node().(*ast.TypeSpec)
		st, ok := spec.Type.(*ast.StructType)
		if !ok || spec.TypeParams != nil || !hasTags(st) {
			continue
		}
		obj, ok := pass.TypesInfo.Defs[spec.Name].(*types.TypeName)
		if !ok {
			// Unreachable: go/types records a TypeName for every type it
			// declares, a blank one's too, except one declared twice. That
			// is a type error, and the analysis doesn't run on a package
			// with one.
			continue
		}
		m := reader.Read(obj.Type())
		if m == nil {
			continue
		}
		t := &tags{pass: pass, reader: reader, model: m, fields: fieldsOf(pass.TypesInfo, st)}
		t.check()
	}

	return nil, nil
}

// hasTags reports whether st has a field with a model or db tag, so that
// it reads as a model or a row.
func hasTags(st *ast.StructType) bool {
	for _, f := range st.Fields.List {
		if f.Tag != nil && (strings.Contains(f.Tag.Value, "model:") || strings.Contains(f.Tag.Value, "db:")) {
			return true
		}
	}

	return false
}

// fieldsOf maps the fields that st declares to their syntax.
func fieldsOf(info *types.Info, st *ast.StructType) map[*types.Var]*ast.Field {
	fields := map[*types.Var]*ast.Field{}
	for _, f := range st.Fields.List {
		if len(f.Names) == 0 {
			if v, ok := embeddedVar(info, f); ok {
				fields[v] = f
			}
		}
		for _, n := range f.Names {
			if v, ok := info.Defs[n].(*types.Var); ok {
				fields[v] = f
			}
		}
	}

	return fields
}

// embeddedVar finds the field object of an embedded field, which
// types.Info records under the type's name.
func embeddedVar(info *types.Info, f *ast.Field) (*types.Var, bool) {
	expr := f.Type
	if star, ok := expr.(*ast.StarExpr); ok {
		expr = star.X
	}
	// The parser takes only T, pkg.T and those with type arguments for an
	// embedded field, behind at most one *.
	var id *ast.Ident
	switch e := expr.(type) {
	case *ast.Ident:
		id = e
	case *ast.SelectorExpr:
		id = e.Sel
	case *ast.IndexExpr:
		return embeddedVar(info, &ast.Field{Type: e.X})
	case *ast.IndexListExpr:
		return embeddedVar(info, &ast.Field{Type: e.X})
	}
	v, ok := info.Defs[id].(*types.Var)

	return v, ok
}

type tags struct {
	pass   *analysis.Pass
	reader *schema.Reader
	model  *schema.Model
	fields map[*types.Var]*ast.Field
}

func (t *tags) check() {
	for _, issue := range t.model.Issues {
		t.report(issue.Field, "%s", issue.Message)
	}
	// The framework reads a relationship's tag only once it reads the
	// model, which it can't with a problem, such as no ID, or an issue.
	if !t.model.Usable() {
		return
	}
	for _, r := range t.model.Relations {
		if _, ok := t.fields[r.Field]; !ok {
			// The relationship is declared by the model this type embeds.
			continue
		}
		t.keys(r)
		t.through(r)
		t.inverse(r)
		t.relatedColumns(r)
		t.scope(r)
	}
}

// keys reports a key column that a relationship reads from a model's
// fields when the model has no field for it, as the framework's keyField
// panics on. It reports a column the tag names, and a default column only
// when every use of the relationship reads its field.
func (t *tags) keys(r *schema.Relation) {
	owner := t.model
	switch r.Kind {
	case schema.BelongsTo:
		t.keyField(r, owner, cmp.Or(r.Option("foreign_key"), r.Name+"_id"))
		if key := r.Option("owner_key"); key != "" {
			if related := t.read(r.Related); related != nil {
				t.keyField(r, related, key)
			}
		}
	case schema.HasOne, schema.HasMany:
		if key := r.Option("local_key"); key != "" {
			t.keyField(r, owner, key)
		}
		// Only Relate and CreateRelated read the related model's foreign
		// key field. A load selects its column, so a missing field for
		// the default column is no mistake. A morph_one or morph_many
		// relationship's are the related model's morph_to columns, which
		// that model's tag reports.
		if key := r.Option("foreign_key"); key != "" {
			if related := t.read(r.Related); related != nil {
				t.keyField(r, related, key)
			}
		}
	case schema.MorphOne, schema.MorphMany:
		if key := r.Option("local_key"); key != "" {
			t.keyField(r, owner, key)
		}
	case schema.MorphTo:
		// Loading, Has, Associate and Associated all read both fields.
		t.keyField(r, owner, r.Name+"_type")
		t.keyField(r, owner, r.Name+"_id")
	}
}

func (t *tags) keyField(r *schema.Relation, m *schema.Model, column string) {
	if !m.HasColumn(column) {
		t.report(r.Field, "the %s relationship reads %s's %s column, but %s has no field for it", r.Name, m.Name, column, m.Name)
	}
}

// through reports a through relationship whose hops the framework can't
// follow.
func (t *tags) through(r *schema.Relation) {
	hops := r.Through()
	if !r.Kind.Through() || len(hops) != 2 {
		return
	}
	first := t.hop(r, t.model, hops[0])
	if first == nil {
		return
	}
	intermediate := t.read(first.Related)
	if intermediate == nil {
		return
	}
	second := t.hop(r, intermediate, hops[1])
	if second == nil {
		return
	}
	got, want := t.reader.ModelOf(second.Related), t.reader.ModelOf(r.Related)
	if got != nil && want != nil && !types.Identical(got, want) {
		t.report(r.Field, "%s.%s reads %s models, but %s's %s reads %s models", t.model.Name, r.Field.Name(), typeString(want), intermediate.Name, second.Name, typeString(second.Related))
	}
}

func (t *tags) hop(r *schema.Relation, m *schema.Model, name string) *schema.Relation {
	hop := m.Relation(name)
	if hop == nil {
		t.report(r.Field, "%s has no relationship %q: %s", m.Name, name, relations(m))
		return nil
	}
	switch hop.Kind {
	case schema.HasOne, schema.HasMany, schema.MorphOne, schema.MorphMany:
		if hop.Option("of_many") == "" {
			return hop
		}
	}
	t.report(r.Field, "%s.%s reaches its models through %s's %s, which is a %s relationship, but a through relationship reaches them through has_one, has_many, morph_one, or morph_many relationships without of_many", t.model.Name, r.Field.Name(), m.Name, hop.Name, hop.Kind)

	return nil
}

// inverse reports a morph_one or morph_many relationship whose name option
// isn't the related model's morph_to relationship for this model.
func (t *tags) inverse(r *schema.Relation) {
	if r.Kind != schema.MorphOne && r.Kind != schema.MorphMany {
		return
	}
	related := t.read(r.Related)
	if related == nil {
		return
	}
	name := r.Option("name")
	inverse := related.Relation(name)
	switch {
	case inverse == nil:
		t.report(r.Field, "%s has no relationship %q: %s", related.Name, name, relations(related))
	case inverse.Kind != schema.MorphTo:
		t.report(r.Field, "%s's %s names %s's %s, which is a %s relationship, not morph_to", t.model.Name, r.Name, related.Name, name, inverse.Kind)
	default:
		iface, ok := inverse.Related.Underlying().(*types.Interface)
		if ok && !types.Implements(types.NewPointer(t.model.Model), iface) {
			t.report(r.Field, "%s's %s reads %s's %s, which holds a %s, but *%s doesn't implement %[5]s", t.model.Name, r.Name, related.Name, name, typeString(inverse.Related), typeString(t.model.Model))
		}
	}
}

// relatedColumns reports a column of the related model, in an aggregate's
// tag or an of_many option, that the related model doesn't have.
func (t *tags) relatedColumns(r *schema.Relation) {
	if r.Kind == schema.MorphTo {
		return
	}
	related := t.read(r.Related)
	if related == nil {
		return
	}
	for _, a := range r.Aggregates {
		if name, ok := columnOf(related, a.Column); ok && !related.HasColumn(name) {
			t.report(a.Field, "%s has no column %q: its columns are %s", related.Name, name, strings.Join(related.Columns, ", "))
		}
	}
	if name, ok := columnOf(related, r.OfManyColumn()); ok && !related.HasColumn(name) {
		t.report(r.Field, "%s has no column %q: its columns are %s", related.Name, name, strings.Join(related.Columns, ", "))
	}
}

// columnOf mirrors schema.column: it returns the column that the framework
// looks up for column, after it cuts a JSON path, spaces and the model's
// table. It returns false for no column, and for another table's column,
// which the framework leaves alone.
func columnOf(m *schema.Model, column string) (string, bool) {
	if column == "" {
		return "", false
	}
	before, _, _ := strings.Cut(column, "->")
	table, name, qualified := strings.Cut(strings.TrimSpace(before), ".")
	switch {
	case !qualified:
		return table, true
	case m.Table != "" && table == m.Table:
		return name, true
	}

	return "", false
}

// scope reports a scope option that names no method of the related model
// that takes and returns a *model.Builder of it.
func (t *tags) scope(r *schema.Relation) {
	name := r.Option("scope")
	if name == "" || r.Kind == schema.MorphTo {
		return
	}
	// The framework reads the related model before its scope, and its
	// message names the model as reflect's Name does, which is "" for a
	// type without a name.
	related := t.read(r.Related)
	named, ok := types.Unalias(r.Related).(*types.Named)
	if related == nil || !ok {
		return
	}
	switch builder, found := t.scopeModel(r.Related, name); {
	case !found:
	case builder == nil:
		return
	case builder.Problem != "" && len(builder.Issues) == 0:
		// The scope's Builder reads its own model first, and panics on
		// it.
		t.report(r.Field, "%s", builder.Problem)
		return
	case !builder.Usable() || types.Identical(builder.Model, related.Model):
		return
	}
	t.report(r.Field, "%s.%s's tag has the option scope=%s, so %s has the method func (%[4]s) %[3]s(q *model.Builder[%[4]s]) *model.Builder[%[4]s]", t.model.Name, r.Field.Name(), name, named.Obj().Name())
}

// scopeModel mirrors the framework's scopeOf: a method of *related called
// name, from a *Builder to the same *Builder. found reports whether there
// may be such a method, and m is the schema of its Builder's model, or nil
// when the analysis can't read it.
func (t *tags) scopeModel(related types.Type, name string) (m *schema.Model, found bool) {
	// reflect's MethodByName finds only exported methods.
	if !ast.IsExported(name) {
		return nil, false
	}
	obj, _, _ := types.LookupFieldOrMethod(types.NewPointer(related), false, nil, name)
	fn, ok := obj.(*types.Func)
	// reflect has no generic methods, so MethodByName doesn't find one.
	if !ok || fn.Signature().TypeParams().Len() > 0 {
		return nil, false
	}
	sig := fn.Signature()
	if sig.Params().Len() != 1 || sig.Results().Len() != 1 || sig.Variadic() {
		return nil, false
	}
	in := sig.Params().At(0).Type()
	if !types.Identical(in, sig.Results().At(0).Type()) {
		return nil, false
	}
	p, ok := in.(*types.Pointer)
	if !ok {
		return nil, false
	}
	builder, ok := types.Unalias(p.Elem()).(*types.Named)
	if !ok || builder.Obj().Pkg() == nil || builder.Obj().Pkg().Path() != "go.laravel.com/model" || builder.Obj().Name() != "Builder" || builder.TypeArgs().Len() != 1 {
		// A struct that embeds a Builder has its methods too.
		st, ok := p.Elem().Underlying().(*types.Struct)
		return nil, ok && embeds(st)
	}

	return t.reader.Read(builder.TypeArgs().At(0)), true
}

func embeds(st *types.Struct) bool {
	for f := range st.Fields() {
		if f.Embedded() {
			return true
		}
	}

	return false
}

func relations(m *schema.Model) string {
	if len(m.Relations) == 0 {
		return "it has none, so tag a field such as model:\"has_many\""
	}

	return "its relationships are " + strings.Join(m.RelationNames(), ", ")
}

func (t *tags) read(typ types.Type) *schema.Model {
	m := t.reader.Read(typ)
	if m == nil || !m.Usable() {
		return nil
	}

	return m
}

func (t *tags) report(v *types.Var, format string, args ...any) {
	f, ok := t.fields[v]
	if !ok {
		return
	}
	var at ast.Node = f
	if f.Tag != nil {
		at = f.Tag
	}
	t.pass.Report(analysis.Diagnostic{Pos: at.Pos(), End: at.End(), Message: fmt.Sprintf(format, args...)})
}

func typeString(t types.Type) string {
	return schema.TypeString(t)
}
