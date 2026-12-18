package schema

import (
	"fmt"
	"go/types"
	"reflect"
	"slices"
	"strings"

	"go.laravel.com/str"
)

// A Relation is a field tagged with a relationship kind.
type Relation struct {
	// Name is the field's name in snake case, which calls pass.
	Name  string
	Field *types.Var
	Kind  Kind
	// Related is the model type of the field: the struct it points to or
	// holds, which may hold a join row, or a morph_to field's interface.
	Related types.Type
	// options are the tag's options in order.
	options    []relationOption
	Aggregates []Aggregate
}

// A relationOption is one tag option, as in foreign_key=author_id.
type relationOption struct {
	key, value string
}

// Option returns the value of the tag option key, or "".
func (r *Relation) Option(key string) string {
	// The framework keeps the last of a repeated option.
	for _, o := range slices.Backward(r.options) {
		if o.key == key {
			return o.value
		}
	}

	return ""
}

// Through returns a through relationship's two relationships, or nil.
func (r *Relation) Through() []string {
	if v := r.Option("through"); v != "" {
		return strings.Split(v, ".")
	}

	return nil
}

// OfManyColumn returns the column of an of_many=max:column or min:column
// option, or "".
func (r *Relation) OfManyColumn() string {
	fn, column, _ := strings.Cut(r.Option("of_many"), ":")
	if fn == "max" || fn == "min" {
		return column
	}

	return ""
}

// Has reports whether the relationship has a field for the aggregate fn of
// column.
func (r *Relation) Has(fn, column string) bool {
	return slices.ContainsFunc(r.Aggregates, func(a Aggregate) bool { return a.Fn == fn && a.Column == column })
}

// relationTagOptions are the tag options each kind takes.
var relationTagOptions = map[Kind][]string{
	BelongsTo:      {"foreign_key", "owner_key", "scope"},
	HasOne:         {"foreign_key", "local_key", "of_many", "scope"},
	HasMany:        {"foreign_key", "local_key", "scope"},
	BelongsToMany:  {"table", "parent_column", "related_column", "scope"},
	MorphTo:        {},
	MorphOne:       {"name", "local_key", "of_many", "scope"},
	MorphMany:      {"name", "local_key", "scope"},
	MorphToMany:    {"name", "table", "related_column", "scope"},
	MorphedByMany:  {"name", "table", "parent_column", "scope"},
	HasOneThrough:  {"through", "of_many", "scope"},
	HasManyThrough: {"through", "scope"},
}

// relationsOf mirrors the framework's relationsOf: it reads the fields of
// st that have a model tag, and returns an Issue where the framework
// panics. owner is the model's name.
//
//declscope:shared // read.go reads a model's relationships with it
func relationsOf(owner string, st *types.Struct) ([]*Relation, []Issue) {
	var relations []*Relation
	var issues []Issue
	var aggregates []aggregateTag
	var broken []string
	for i := range st.NumFields() {
		f := st.Field(i)
		tag, ok := reflect.StructTag(st.Tag(i)).Lookup("model")
		if !ok {
			continue
		}
		if a, ok := aggregateTagOf(f, tag); ok {
			aggregates = append(aggregates, a)
			continue
		}

		kind, opts, _ := strings.Cut(tag, ",")
		r := &Relation{Name: str.Snake(f.Name()), Field: f, Kind: Kind(kind)}
		problem := ""
		r.Related, problem = relatedTypeOfRelation(f, r.Kind)
		if problem == "" {
			problem = readRelationOptions(r, opts)
		}
		if problem != "" {
			// A problem finishes "Owner.Field ...", or "Owner.Field's ...".
			if !strings.HasPrefix(problem, "'s ") {
				problem = " " + problem
			}
			issues = append(issues, Issue{f, owner + "." + f.Name() + problem, !TypeSpellable(f.Type())})
			broken = append(broken, r.Name)
			continue
		}
		relations = append(relations, r)
	}

	for _, a := range aggregates {
		// The framework panics on the broken relationship first, and
		// once it's fixed, an aggregate of it may be right.
		if aggregateOfAny(a, broken) {
			continue
		}
		if issue, ok := attachAggregate(owner, a, relations); ok {
			issues = append(issues, issue)
		}
	}

	return relations, issues
}

// readRelationOptions mirrors the framework's reading of a relationship
// tag's options, and returns the problem it panics with, or "".
func readRelationOptions(r *Relation, opts string) string {
	takes := relationTagOptions[r.Kind]
	for opt := range strings.SplitSeq(opts, ",") {
		if opt == "" {
			continue
		}
		key, value, _ := strings.Cut(opt, "=")
		if len(takes) == 0 {
			return fmt.Sprintf("'s tag has the option %q, but a %s relationship takes no options", opt, r.Kind)
		}
		if !slices.Contains(takes, key) || value == "" {
			return fmt.Sprintf("'s tag has the option %q, but a %s relationship takes %s, each with a value", opt, r.Kind, strings.Join(takes, ", "))
		}
		fn, column, _ := strings.Cut(value, ":")
		if key == "of_many" && value != "latest" && value != "oldest" && ((fn != "max" && fn != "min") || column == "") {
			return fmt.Sprintf("'s tag has the option of_many=%s, but of_many is latest, oldest, max:column, or min:column", value)
		}
		r.options = append(r.options, relationOption{key, value})
	}
	if r.Option("name") == "" && slices.Contains(takes, "name") {
		return fmt.Sprintf("is a %s relationship, so its tag names the morph_to relationship or the join table's columns it reads, as in model:\"%s,name=commentable\"", r.Kind, r.Kind)
	}
	if r.Kind.Through() && len(r.Through()) != 2 {
		return fmt.Sprintf("is a %s relationship, so its tag names this model's relationship to the intermediate model and that model's relationship to the related model, as in model:\"%s,through=environments.deployments\"", r.Kind, r.Kind)
	}

	return ""
}

// relatedTypeOfRelation mirrors the framework's relatedType: the field's
// model type for its kind, or the problem the framework panics with.
func relatedTypeOfRelation(f *types.Var, kind Kind) (types.Type, string) {
	var related types.Type
	t := f.Type()
	switch kind {
	case MorphTo:
		if !types.IsInterface(t) {
			return nil, fmt.Sprintf("is a morph_to relationship, so it's an interface that its models implement, such as Commentable, but it's a %s", TypeString(t))
		}
		return t, ""
	case BelongsTo, HasOne, MorphOne, HasOneThrough:
		p, ok := t.Underlying().(*types.Pointer)
		if !ok || !isStructType(p.Elem()) {
			return nil, fmt.Sprintf("is a %s relationship, so it's a pointer to a model, but it's a %s", kind, TypeString(t))
		}
		related = p.Elem()
	case HasMany, BelongsToMany, MorphMany, MorphToMany, MorphedByMany, HasManyThrough:
		s, ok := t.Underlying().(*types.Slice)
		if !ok || !isStructType(s.Elem()) {
			return nil, fmt.Sprintf("is a %s relationship, so it's a slice of models, but it's a %s", kind, TypeString(t))
		}
		related = s.Elem()
	default:
		return nil, fmt.Sprintf("'s tag is model:%q, but a model tag is belongs_to, has_one, has_many, belongs_to_many, morph_to, morph_one, morph_many, morph_to_many, morphed_by_many, has_one_through, has_many_through, count, or an aggregate such as sum=posts.votes", kind)
	}
	if !kind.Joined() && holdsJoinRow(related) {
		return nil, fmt.Sprintf("is a %s relationship, but %s holds a join row, which only a belongs_to_many relationship has", kind, TypeString(related))
	}

	return related, ""
}
