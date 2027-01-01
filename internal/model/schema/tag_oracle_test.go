//go:build schemaoracle

// The file has one subject, the generated model tags.
//
//declscope:namespace tag

package schema

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/mpyw/laravel-go-lint/internal/generated"
	"github.com/mpyw/laravel-go-lint/internal/random"
)

// The tag oracle generates models whose fields have model tags, of
// relationships and of aggregates, and holds relationsOf to the framework. The
// models of TestReaderAgreesWithTheFramework have no such tag.

// tagTypes declares the types that the fields of a generated model have.
const tagTypes = `
type Post struct{ ID int64 }

type PostRow struct {
	Post
	Join Pivot ` + "`model:\"join\"`" + `
}

type Pivot struct{ Level string }

type Ownable interface{ owned() }

type (
	Posts   []Post
	PostPtr *Post
	Count   int
	Ratio   float32
	Done    bool
	PtrInt  *int
)
`

// A tagField is a field of a generated model, with its name, its type, and
// its tag.
type tagField struct{ name, typ, tag string }

func (f tagField) String() string {
	return fmt.Sprintf("\t%s %s `model:%q`\n", f.name, f.typ, f.tag)
}

// A tagModel is a generated model.
type tagModel struct {
	keyless              bool
	relations, aggregate []tagField
	// repaired has a right field for each of relations, in place of a wrong one.
	repaired []tagField
	// aggregatesFirst writes the aggregates before the relationships.
	aggregatesFirst bool
}

func (m tagModel) String() string {
	fields := slices.Concat(m.relations, m.aggregate)
	if m.aggregatesFirst {
		fields = slices.Concat(m.aggregate, m.relations)
	}

	return tagStruct(m.keyless, fields)
}

func tagStruct(keyless bool, fields []tagField) string {
	var b strings.Builder
	b.WriteString("type M struct {\n")
	if !keyless {
		b.WriteString("\tID int64\n")
	}
	for _, f := range fields {
		b.WriteString(f.String())
	}
	b.WriteString("}\n")

	return b.String()
}

// tagRelations are the relationships' fields, with their names in snake case. Two
// have the same one.
var tagRelations = [][2]string{{"Posts", "posts"}, {"Author", "author"}, {"Owner", "owner"}, {"URLPath", "url_path"}, {"UrlPath", "url_path"}}

// tagOptions are the options that a relationship of a kind needs.
var tagOptions = map[Kind]string{
	MorphOne: ",name=owner", MorphMany: ",name=owner", MorphToMany: ",name=owner", MorphedByMany: ",name=owner",
	HasOneThrough: ",through=posts.author", HasManyThrough: ",through=posts.author",
}

// tagKeys are options that some of the kinds take, besides scope.
var tagKeys = map[Kind][]string{
	BelongsTo: {"foreign_key", "owner_key"}, HasOne: {"local_key", "of_many", "of_many"}, HasMany: {"foreign_key"}, BelongsToMany: {"table"},
	MorphOne: {"name", "of_many"}, MorphToMany: {"name"}, HasOneThrough: {"through", "of_many"}, HasManyThrough: {"through"},
}

// tagRelationOf draws a relationship, right more often than not.
func tagRelationOf(r random.Rand, name string) tagField {
	kind := random.Pick(r, HasMany, BelongsTo, HasOne, BelongsToMany, MorphTo, MorphOne, MorphMany, MorphToMany, MorphedByMany, HasOneThrough, HasManyThrough)
	f := tagField{name: name}
	switch kind {
	case MorphTo:
		f.typ = random.Pick(r, "Ownable", "any")
	case BelongsTo, HasOne, MorphOne, HasOneThrough:
		f.typ = random.Pick(r, "*Post", "PostPtr")
	case BelongsToMany, MorphToMany, MorphedByMany:
		f.typ = random.Pick(r, "[]Post", "[]PostRow", "Posts")
	default:
		f.typ = random.Pick(r, "[]Post", "Posts")
	}
	if r.OneIn(8) {
		f.typ = random.Pick(r, "[]Post", "*Post", "Post", "[]*Post", "**Post", "[]PostRow", "*PostRow", "Ownable", "int", "[2]Post", "map[string]Post")
	}
	f.tag = string(kind) + tagOptions[kind]
	if r.OneIn(10) {
		f.tag = string(kind)
	}
	for range max(0, r.IntN(5)-2) {
		key := random.Pick(r, append([]string{"scope"}, tagKeys[kind]...)...)
		if r.OneIn(5) {
			key = random.Pick(r, "owner_key", "of_many", "through", "name", "bogus")
		}
		value := "=" + random.Pick(r, "a", "latest", "oldest", "max:votes", "min:at", "a.b", "a.b.c", "max:", "avg:x", "")
		f.tag += "," + random.Pick(r, key+value, key+value, key+value, key+value, "", key)
	}
	if r.OneIn(12) {
		// No kind, though some look like an aggregate.
		f.tag = random.Pick(r, "", "hasmany", "count=posts", "median=posts.votes", "sum", " count")
	}

	return f
}

// tagAggregateTypes are the types that an aggregate's field is given, besides one
// that fits its function.
var tagAggregateTypes = []string{
	"int", "*int8", "uint16", "uintptr", "*uintptr", "float32", "*float64", "bool", "*bool", "string",
	"complex64", "**int", "Count", "*Ratio", "Done", "PtrInt", "[]byte", "Post", "any", "[1]int",
}

// tagAggregateOf draws an aggregate, of one of the relationships more often than
// not. The framework finds a count's by the field's name.
func tagAggregateOf(r random.Rand, i int, relations []tagField) tagField {
	target := tagRelations[r.IntN(len(tagRelations))]
	if len(relations) > 0 && !r.OneIn(6) {
		name := relations[r.IntN(len(relations))].name
		target = tagRelations[slices.IndexFunc(tagRelations, func(t [2]string) bool { return t[0] == name })]
	}
	fn := random.Pick(r, "count", "sum", "avg", "min", "max", "exists")
	f := tagField{name: fmt.Sprintf("Agg%d", i)}
	f.typ = map[string]string{"count": "int", "sum": "int64", "avg": "float64", "min": "string", "max": "string", "exists": "bool"}[fn]
	if r.OneIn(2) {
		f.typ = random.Pick(r, tagAggregateTypes...)
	}
	switch fn {
	case "count":
		f.tag = random.Pick(r, "count", "count", "count,x")
		if !r.OneIn(8) {
			f.name = target[0] + "Count"
		}
	case "exists":
		f.tag = "exists=" + target[1] + random.Pick(r, "", "", "", "", ".votes")
	default:
		f.tag = fn + "=" + target[1] + random.Pick(r, ".votes", ".votes", ".votes", ".a.b", ",x", ".")
	}

	return f
}

func tagModelOf(r random.Rand) tagModel {
	m := tagModel{keyless: r.OneIn(20), aggregatesFirst: r.OneIn(3)}
	for _, at := range r.Perm(len(tagRelations))[:r.IntN(4)] {
		name := tagRelations[at][0]
		m.relations = append(m.relations, tagRelationOf(r, name))
		m.repaired = append(m.repaired, random.Pick(r,
			tagField{name, "[]Post", "has_many"}, tagField{name, "[]Post", "has_many"}, tagField{name, "Ownable", "morph_to"}))
	}
	for i := range r.IntN(4) {
		f := tagAggregateOf(r, i, m.relations)
		if !slices.ContainsFunc(m.aggregate, func(a tagField) bool { return a.name == f.name }) {
			m.aggregate = append(m.aggregate, f)
		}
	}

	return m
}

// leaving gives m without the mistakes of the fields that keep doesn't name: each
// relationship of broken but those is repaired, and no aggregate but those stays.
func (m tagModel) leaving(keep, broken []string) string {
	var fields []tagField
	for i, f := range m.relations {
		if !slices.Contains(keep, f.name) && slices.Contains(broken, f.name) {
			f = m.repaired[i]
		}
		fields = append(fields, f)
	}
	for _, f := range m.aggregate {
		if slices.Contains(keep, f.name) {
			fields = append(fields, f)
		}
	}

	return tagStruct(false, fields)
}

// ofAny says whether f is an aggregate of one of the relationships, or of another
// with the same name in snake case.
func (f tagField) ofAny(relations []string) bool {
	of, _, _ := strings.Cut(f.tag, ",")
	_, of, _ = strings.Cut(of, "=")
	of, _, _ = strings.Cut(of, ".")
	for _, rel := range tagRelations {
		if f.name == rel[0]+"Count" {
			of = rel[1]
		}
	}

	return slices.ContainsFunc(tagRelations, func(rel [2]string) bool {
		return rel[1] == of && slices.Contains(relations, rel[0])
	})
}

// tagOutcomes names each panic of the framework by a part of its words.
var tagOutcomes = []string{
	"so it's an interface", "so it's a pointer to a model", "so it's a slice of models", "but a model tag is", "holds a join row",
	"takes no options", "each with a value", "but of_many is", "names the morph_to", "the intermediate model",
	"is a count, so", "counts a morph_to", "but an aggregate names", "aggregates a morph_to",
	"it's an integer or", "it's a number or", "it's a float or", "it's a bool or", "has no ID column",
}

const tagMain = `package main

import (
	"encoding/json"
	"os"

	"example.com/app/w0"
)

func main() { _ = json.NewEncoder(os.Stdout).Encode(w0.Reads()) }
`

// tagReads is the code that gives the panic of each model that a field of Root
// holds, or "". The framework reads each through Root's relationship, since a
// model.Query of its own for each takes the compiler minutes.
const tagReads = `package w0

import (
	"fmt"
	"reflect"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

func Reads() (panics []string) {
	for f := range reflect.TypeFor[Root]().Fields() {
		if f.Name != "ID" {
			panics = append(panics, read(db.ColumnName(f.Name)))
		}
	}

	return panics
}

func read(relation string) (panicked string) {
	defer func() {
		if r := recover(); r != nil {
			panicked = fmt.Sprint(r)
		}
	}()
	model.Query[Root]().With(relation)

	return ""
}
`

// TestRelationsAgreeWithTheFramework holds the Reader to the framework on
// generated models.
func TestRelationsAgreeWithTheFramework(t *testing.T) {
	outcomes := map[string]int{}
	random.Batch(t, 2, 1000, tagModelOf, func(models []tagModel, fail random.Fail) {
		requireTagsAgree(t, models, outcomes, fail)
	})
	t.Logf("outcomes: %v", outcomes)
	for _, outcome := range slices.Concat(tagOutcomes, []string{
		"reads", "another issue", "an aggregate of a broken relationship", "a wrong aggregate beside a broken relationship", "two wrong aggregates",
	}) {
		if outcomes[outcome] < 5 {
			t.Errorf("only %d of the generated models give %q", outcomes[outcome], outcome)
		}
	}
}

// TestAggregateTypesAgreeWithTheFramework holds the Reader to the framework on
// each function with each of tagAggregateTypes. The generated models miss many of
// these pairs.
func TestAggregateTypesAgreeWithTheFramework(t *testing.T) {
	var models []tagModel
	for _, typ := range tagAggregateTypes {
		for _, f := range []tagField{
			{"PostsCount", typ, "count"}, {"Agg", typ, "sum=posts.votes"}, {"Agg", typ, "avg=posts.votes"},
			{"Agg", typ, "min=posts.votes"}, {"Agg", typ, "max=posts.votes"}, {"Agg", typ, "exists=posts"},
		} {
			posts := []tagField{{"Posts", "[]Post", "has_many"}}
			models = append(models, tagModel{relations: posts, repaired: posts, aggregate: []tagField{f}})
		}
	}
	requireTagsAgree(t, models, map[string]int{}, func(_ int, format string, args ...any) { t.Errorf(format, args...) })
}

// requireTagsAgree requires three things of the Reader for each model:
//   - Its first Issue is the framework's panic.
//   - Each Issue is the panic once the other mistakes are gone. So an aggregate of
//     a broken relationship has none when it is right with the relationship
//     repaired.
//   - The framework reads the fields without an Issue once the others are repaired
//     or gone, so no Issue is missing. An aggregate of a broken relationship is
//     gone too, since it may be wrong.
//
// The Reader itself says which relationships are broken. That hides no mistake of
// its own: one that it calls broken has an Issue, which the second point checks,
// and one that it misses is among the fields of the third.
func requireTagsAgree(t *testing.T, models []tagModel, outcomes map[string]int, fail random.Fail) {
	t.Helper()
	type read struct {
		at         int
		src, words string
	}
	var reads []read
	for i, m := range models {
		pkg := generated.Imports{}.Check(t, "example.com/app/w0", "package w0\n"+tagTypes+m.String())
		got := NewReader(nil).Read(pkg.Types.Scope().Lookup("M").Type())
		if got.opaque {
			fail(i, "the Reader can't spell a type, in\n%s", m)
			continue
		}
		if len(got.Issues) == 0 {
			reads = append(reads, read{i, m.String(), got.Problem})
			if got.Problem == "" {
				outcomes["reads"]++
			}
			continue
		}
		reads = append(reads, read{i, m.String(), got.Issues[0].Message})
		var wrong, broken, silent []string
		for _, issue := range got.Issues {
			wrong = append(wrong, issue.Field.Name())
		}
		for _, f := range m.relations {
			if slices.Contains(wrong, f.name) {
				broken = append(broken, f.name)
			} else {
				silent = append(silent, f.name)
			}
		}
		for _, f := range m.aggregate {
			if f.ofAny(broken) {
				outcomes["an aggregate of a broken relationship"]++
			} else if !slices.Contains(wrong, f.name) {
				silent = append(silent, f.name)
			} else if len(broken) > 0 {
				outcomes["a wrong aggregate beside a broken relationship"]++
			}
		}
		if len(wrong)-len(broken) > 1 {
			outcomes["two wrong aggregates"]++
		}
		for _, issue := range got.Issues[1:] {
			outcomes["another issue"]++
			reads = append(reads, read{i, m.leaving([]string{issue.Field.Name()}, broken), issue.Message})
		}
		reads = append(reads, read{i, m.leaving(silent, broken), ""})
	}
	var src, root strings.Builder
	src.WriteString("package w0\n" + tagTypes)
	for i, r := range reads {
		src.WriteString(strings.Replace(r.src, "type M ", fmt.Sprintf("type M%d ", i), 1))
		fmt.Fprintf(&root, "\tF%d []M%d `model:\"has_many\"`\n", i, i)
	}
	src.WriteString("type Root struct {\n\tID int64\n" + root.String() + "}\n")
	var panics []string
	generated.Run(t, map[string]string{"main.go": tagMain, "w0/read.go": tagReads, "w0/w0.go": src.String()}, &panics)
	for i, r := range reads {
		panicked := strings.Replace(strings.TrimPrefix(panics[i], "model: "), fmt.Sprintf("M%d", i), "M", 1)
		if panicked != r.words {
			fail(r.at, "the framework panics with %q, but the Reader finds %q, in\n%s\nof\n%s", panicked, r.words, r.src, models[r.at])
		}
		for _, part := range tagOutcomes {
			if strings.Contains(panicked, part) {
				outcomes[part]++
			}
		}
	}
}
