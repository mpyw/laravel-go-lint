package schema

import (
	"fmt"
	"go/types"
	"slices"
	"strings"

	"go.laravel.com/str"
)

// An Aggregate is a field tagged with an aggregate of a relationship's
// rows: model:"count" or one such as model:"sum=posts.votes".
type Aggregate struct {
	Fn     string
	Column string
	Field  *types.Var
}

// aggregateKinds are the functions of an aggregate field's tag, with the
// kinds of field each fills.
var aggregateKinds = map[string]string{
	"count":  "an integer",
	"sum":    "a number",
	"avg":    "a float",
	"min":    "a value",
	"max":    "a value",
	"exists": "a bool",
}

// An aggregateTag is an aggregate field's tag, read before its
// relationship is known.
//
//declscope:shared // relation.go holds the tags until it has every relationship
type aggregateTag struct {
	//declscope:private // only aggregate.go reads a tag's parts
	fn, relation, column string
	//declscope:private // only aggregate.go reads a tag's parts
	field *types.Var
	//declscope:private // only aggregate.go reads a tag's parts
	tag string
}

// aggregateTagOf reads f's model tag as an aggregate's, as the framework's
// relationsOf does, and reports whether it is one.
//
//declscope:shared // relation.go tells aggregates from relationships with it
func aggregateTagOf(f *types.Var, tag string) (aggregateTag, bool) {
	kind, _, _ := strings.Cut(tag, ",")
	if kind == "count" {
		return aggregateTag{fn: "count", field: f, tag: tag}, true
	}
	if fn, target, ok := strings.Cut(kind, "="); ok && fn != "count" && aggregateKinds[fn] != "" {
		relation, column, _ := strings.Cut(target, ".")
		return aggregateTag{fn, relation, column, f, tag}, true
	}

	return aggregateTag{}, false
}

// aggregateOfAny reports whether a aggregates one of the relationships
// called names.
//
//declscope:shared // relation.go skips the aggregates of broken relationships
func aggregateOfAny(a aggregateTag, names []string) bool {
	relation := a.relation
	if a.fn == "count" {
		relation, _ = strings.CutSuffix(str.Snake(a.field.Name()), "_count")
	}

	return slices.Contains(names, relation)
}

// attachAggregate mirrors the second half of the framework's relationsOf,
// which gives each aggregate field to its relationship, and reports the
// field the framework panics on, if it does.
//
//declscope:shared // relation.go gives each aggregate to its relationship with it
func attachAggregate(owner string, a aggregateTag, relations []*Relation) (Issue, bool) {
	if problem := aggregateProblem(owner, a, relations); problem != "" {
		return Issue{a.field, problem, !typeSpellable(a.field.Type())}, true
	}

	return Issue{}, false
}

// aggregateProblem gives a to its relationship and returns "", or returns
// the problem the framework panics with.
func aggregateProblem(owner string, a aggregateTag, relations []*Relation) string {
	if a.fn == "count" {
		of, isCount := strings.CutSuffix(str.Snake(a.field.Name()), "_count")
		i := slices.IndexFunc(relations, func(r *Relation) bool { return r.Name == of })
		if !isCount || i < 0 {
			return fmt.Sprintf("%s.%s is a count, so its name is a relationship's followed by Count, such as CommentsCount for Comments", owner, a.field.Name())
		}
		if relations[i].Kind == MorphTo {
			return fmt.Sprintf("%s.%s counts a morph_to relationship, which refers to one model, so it has no count: filter with Has instead", owner, a.field.Name())
		}
		a.relation = of
	}
	i := slices.IndexFunc(relations, func(r *Relation) bool { return r.Name == a.relation })
	if i < 0 || (a.fn == "count" || a.fn == "exists") != (a.column == "") {
		return fmt.Sprintf("%s.%s is tagged model:%q, but an aggregate names a relationship and its model's column, as in sum=posts.votes, or a relationship alone for exists, as in exists=posts", owner, a.field.Name(), a.tag)
	}
	if relations[i].Kind == MorphTo {
		return fmt.Sprintf("%s.%s aggregates a morph_to relationship, which refers to one model: filter with Has instead", owner, a.field.Name())
	}
	if !fitsAggregate(a.fn, a.field.Type()) {
		return fmt.Sprintf("%s.%s is tagged model:%q, so it's %s or a pointer to one, but it's a %s", owner, a.field.Name(), a.tag, aggregateKinds[a.fn], typeString(a.field.Type()))
	}
	relations[i].Aggregates = append(relations[i].Aggregates, Aggregate{a.fn, a.column, a.field})

	return ""
}

// fitsAggregate mirrors the framework's fitsAggregate, by the kind of the
// field's type, or of what it points to.
func fitsAggregate(fn string, t types.Type) bool {
	if p, ok := t.Underlying().(*types.Pointer); ok {
		t = p.Elem()
	}
	b, basic := t.Underlying().(*types.Basic)
	info := types.BasicInfo(0)
	if basic {
		info = b.Info()
	}
	// reflect's integer kinds leave out uintptr.
	integer := basic && info&types.IsInteger != 0 && b.Kind() != types.Uintptr
	switch fn {
	case "count":
		return integer
	case "sum":
		return integer || info&types.IsFloat != 0
	case "avg":
		return info&types.IsFloat != 0
	case "exists":
		return info&types.IsBoolean != 0
	}

	return true
}
