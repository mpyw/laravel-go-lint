// Package fix says what to change where go.laravel.com/model panics in words that don't
// show it: a factory's method panics in the words of the model function that it calls, and
// some words name a function that takes another kind of relationship. Each function
// returns a hint, or "" when more than one change could be meant, or when the change would
// panic too.
package fix

import (
	"cmp"
	"fmt"
	"go/types"
	"slices"
	"strings"

	lstr "go.laravel.com/str"
	"golang.org/x/tools/go/analysis"

	"github.com/mpyw/laravel-go-lint/internal/model/calls"
	"github.com/mpyw/laravel-go-lint/internal/model/schema"
	"github.com/mpyw/laravel-go-lint/internal/queue/jobtype"
	"github.com/mpyw/laravel-go-lint/internal/suggest"
)

// A Site is a call that the framework panics on.
type Site struct {
	Reader *schema.Reader
	Call   calls.Call
	// Model is the schema of the call's T, which has the relationship that it names.
	Model *schema.Model
}

// filters are the methods of a Builder that take a path and keep models by it, with those
// that take a function of the related models too.
var filters = map[string]string{
	"Has": "HasWhere", "OrHas": "OrHasWhere",
	"DoesntHave": "DoesntHaveWhere", "OrDoesntHave": "OrDoesntHaveWhere",
}

// PastMorph is the hint for a path that goes past name, a morph_to relationship. The
// framework says to call WithWhere, which loads and doesn't filter. A function that loads
// into a model that is there, such as Load, has no hint: LoadWhere takes one model, and a
// second call drops what the first loaded.
func (s Site) PastMorph(name string) string {
	model := "M is a model that " + name + " holds: "
	switch where := filters[s.Call.Name]; {
	case s.Call.Name == "With":
		return model + "add a WithWhere for each"
	case where != "":
		return model + "to filter, call " + where + " and q.Has instead"
	}

	return ""
}

// Joinless is the hint for a call that writes a join table, through r, which has none.
func (s Site) Joinless(r *schema.Relation) string {
	own := r.Kind == schema.BelongsTo || r.Kind == schema.MorphTo
	switch {
	case s.Call.Name == "UpdateJoinRow":
		// Its values are of no column that is there.
		return ""
	case s.Call.Factory == "HasWith":
		if !s.settable(r) {
			return ""
		}

		return "call Has instead: " + r.Name + " has no join table for the values of HasWith"
	case s.Call.Factory != "" && own:
		return s.parent(r)
	}
	owner, columns := s.link(r)
	if owner == nil {
		return ""
	}
	set := fmt.Sprintf("set %s's %s", owner.Name, strings.Join(columns, " and "))
	if s.Call.Factory != "" {
		// The factory's model has its key once Create has inserted it.
		return set + " in AfterCreating instead"
	}

	return set + " instead"
}

// parent is the hint to give r's model with a factory's For.
func (s Site) parent(r *schema.Relation) string {
	if r.Kind == schema.BelongsTo && !s.usable(r.Related) {
		return ""
	}

	return "call For instead, with the parent"
}

// OwnKey is the hint for a Relate through r, a belongs_to or morph_to relationship. The
// framework says to use Associate, which a factory doesn't have.
func (s Site) OwnKey(r *schema.Relation) string {
	if s.Call.Factory == "" {
		return ""
	}

	return s.parent(r)
}

// NotParent is the hint for given, a model that For or Associate takes as the parent
// through r, which isn't belongs_to or morph_to. Either another relationship holds given,
// or r does, and then given refers to the call's model. byFactory reports that For is
// given a factory of the model, not one that exists.
func (s Site) NotParent(r *schema.Relation, given types.Type, byFactory bool) string {
	parents := parentsOf(s.Model, given)
	switch {
	case !s.usable(given) || len(parents) > 1:
		return ""
	case len(parents) == 1:
		return fmt.Sprintf("name %q instead, which refers to a %s", parents[0].Name, schema.TypeString(given))
	case !types.Identical(s.Reader.ModelOf(r.Related), given) || !s.settable(r):
		return ""
	case s.Call.Name == "Associate" && !r.Kind.Joined():
		owner, columns := s.link(r)

		return fmt.Sprintf("call Relate instead, which sets %s's %s", owner.Name, strings.Join(columns, " and "))
	case byFactory:
		return "call Has instead: For creates a parent"
	}

	return ""
}

// parentsOf returns the belongs_to and morph_to relationships of m that can refer to a t.
func parentsOf(m *schema.Model, t types.Type) []*schema.Relation {
	var parents []*schema.Relation
	for _, r := range m.Relations {
		fits := false
		switch r.Kind {
		case schema.BelongsTo:
			fits = types.Identical(r.Related, t)
		case schema.MorphTo:
			// The type of a morph_to field is an interface.
			fits = types.Implements(types.NewPointer(t), r.Related.Underlying().(*types.Interface))
		}
		// The framework finds the last of two with one name.
		if fits && m.Relation(r.Name) == r {
			parents = append(parents, r)
		}
	}

	return parents
}

// Children is the hint for a factory of another model than r holds. The framework names
// Relate, which the factory's method calls.
func (s Site) Children(r *schema.Relation) string {
	if s.Call.Factory == "" {
		return ""
	}

	return schema.TypeWords("give "+s.Call.Factory+" a factory of %s, or name another relationship", s.Reader.ModelOf(r.Related))
}

// RelatedType is the hint for a Related whose type argument isn't what r holds. The
// framework speaks of a function, as it does for the calls that take one.
func (s Site) RelatedType(r *schema.Relation) string {
	if s.Call.Name != "Related" {
		return ""
	}

	return schema.TypeWords("make the type argument of Related %s, or name another relationship", r.Related)
}

// Nameless is the hint for a call that takes models and no name of a relationship, given
// keys. The framework names the function that takes both.
func (s Site) Nameless(key types.Type) string {
	at := strings.LastIndex(s.Call.Spec.Infers, ".")
	named := s.Call.Spec.Infers[at+1:]
	if named == cmp.Or(s.Call.Factory, s.Call.Name) {
		return ""
	}
	switch key.Underlying().(type) {
	case *types.Basic, *types.Array:
	default:
		// A slice is one key to the named function too.
		return ""
	}

	return "call " + named + ": the relationship's name first, then the IDs"
}

// Unnamed is the hint for a Latest or an Oldest that is given no column. The framework
// speaks of created_at, which the call doesn't name.
func (s Site) Unnamed(column string) string {
	hint := s.Call.Name + "() orders by " + column + ": name another column"
	near := suggest.Nearest(column, s.Model.Columns)
	switch {
	case s.columnIs(near, isTime):
		return hint + fmt.Sprintf(", such as %q", near)
	case s.columnIs("id", isInteger):
		return hint + `, such as "id"`
	}

	return hint
}

func (s Site) columnIs(column string, is func(types.Type) bool) bool {
	t, ok := s.Model.ColumnType(column)

	return ok && is(pointee(t))
}

// hookSignatures are the framework's hooks (model/hooks.go:23-54), with the parameters
// named that jobtype.Source doesn't name.
var hookSignatures = map[string]string{
	"Creating": "(context.Context) error",
	"Updating": "(context.Context, values db.Values) error",
	"Deleting": "(context.Context) error",
}

// Hook is the hint for m, whose Problem is a method named as a hook of the framework's
// that has another signature.
func Hook(pass *analysis.Pass, m *schema.Model) string {
	t := types.NewPointer(m.Type)
	// Another Problem has no method. Reflect finds none with type parameters of its own.
	if jobtype.Method(t, m.WrongHook) == nil {
		return ""
	}

	return jobtype.Redeclare(pass, t, m.WrongHook, hookSignatures[m.WrongHook])
}

// WithoutJoinRow is the hint for m, a type that holds a join row, where the framework takes
// only the model that m embeds.
func WithoutJoinRow(m *schema.Model) string {
	return schema.TypeWords("use %s, which has no join row", m.Model)
}

// settable reports whether a write through r can set the keys of the related model: it has
// a field for each, whose type can hold the value. The framework panics on a field that
// isn't there, and returns an error for a value that doesn't fit (model/write.go:211-240).
func (s Site) settable(r *schema.Relation) bool {
	if r.Kind.Joined() {
		return true
	}
	owner, columns := s.link(r)
	local := s.Model.Key
	if key := r.Option("local_key"); key != "" {
		local, _ = s.Model.ColumnType(key)
	}
	if owner == nil || local == nil {
		return false
	}
	// A morph_to relationship's first column holds a name.
	values := []types.Type{types.Typ[types.String], local}
	for i, value := range values[len(values)-len(columns):] {
		field, ok := owner.ColumnType(columns[i])
		if !ok || !holds(pointee(field), pointee(value)) {
			return false
		}
	}

	return true
}

// link returns the model whose columns say what r's rows are of, and those columns, or nil
// for a relationship through another table, or to a model that can't be read.
func (s Site) link(r *schema.Relation) (*schema.Model, []string) {
	switch r.Kind {
	case schema.BelongsTo:
		return s.Model, []string{cmp.Or(r.Option("foreign_key"), r.Name+"_id")}
	case schema.MorphTo:
		return s.Model, []string{r.Name + "_type", r.Name + "_id"}
	}
	if r.Kind.Joined() || r.Kind.Through() || !s.usable(r.Related) {
		return nil, nil
	}
	related := s.Reader.Read(r.Related)
	if name := r.Option("name"); name != "" {
		return related, []string{name + "_type", name + "_id"}
	}

	return related, []string{cmp.Or(r.Option("foreign_key"), lstr.Snake(s.Model.Name)+"_id")}
}

func (s Site) usable(t types.Type) bool {
	m := s.Reader.Read(t)

	return m != nil && m.Usable()
}

// holds reports whether the framework's assign (model/hooks.go) can set a field of a type
// to a value of another: of the same type, or two numbers, or two texts.
func holds(field, value types.Type) bool {
	return types.Identical(field, value) || isNumber(field) && isNumber(value) || isText(field) && isText(value)
}

func isNumber(t types.Type) bool { return isBasic(t, types.IsInteger|types.IsFloat) }

func isText(t types.Type) bool { return isBasic(t, types.IsString) }

func isInteger(t types.Type) bool { return isBasic(t, types.IsInteger) }

func isBasic(t types.Type, info types.BasicInfo) bool {
	b, ok := t.Underlying().(*types.Basic)

	return ok && b.Info()&info != 0
}

func isTime(t types.Type) bool {
	return types.TypeString(types.Unalias(t), nil) == "time.Time"
}

func pointee(t types.Type) types.Type {
	if p, ok := t.Underlying().(*types.Pointer); ok {
		return p.Elem()
	}

	return t
}

// Inverse is the hint for the name option of a relationship of owner's to related, which
// names another relationship than a morph_to one: the only one of related that owner can be
// in.
func Inverse(owner, related *schema.Model) string {
	fits := slices.DeleteFunc(parentsOf(related, owner.Model), func(r *schema.Relation) bool { return r.Kind != schema.MorphTo })
	if len(fits) != 1 {
		return ""
	}

	return "write name=" + fits[0].Name
}

// KeyField is the hint for a belongs_to or morph_to relationship r of owner's whose column,
// which the tag doesn't name, has no field: the field that the column's name asks for.
func KeyField(owner *schema.Model, r *schema.Relation, column string) string {
	if strings.HasSuffix(r.Name, "_id") {
		// The relationship has the name that its column should have.
		return ""
	}
	name := lstr.Studly(column)
	if words, ok := strings.CutSuffix(name, "Id"); ok {
		name = words + "ID"
	}
	field, _, _ := types.LookupFieldOrMethod(owner.Type, true, r.Field.Pkg(), name)
	if field != nil || lstr.Snake(name) != column {
		return ""
	}
	hint := fmt.Sprintf("add the field %s to %s", name, owner.Name)
	if r.Kind == schema.BelongsTo {
		// A morph_to relationship takes no options.
		hint += ", or name its column with foreign_key"
	}

	return hint
}
