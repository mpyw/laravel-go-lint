//go:build leanmodel

package check

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/leanmodel"
	"github.com/mpyw/laravel-go-lint/internal/model/schema"
	"github.com/mpyw/laravel-go-lint/internal/model/tables"
)

func TestFixableAgreesWithLean(t *testing.T) {
	r := rand.New(rand.NewPCG(11, 12))
	names := []string{"user", "commentable", "posts", "tags"}
	var requests []map[string]any
	var models []*schema.Model
	for range 3000 {
		m := &schema.Model{}
		encoded := []any{}
		for range r.IntN(6) {
			rel := &schema.Relation{Name: names[r.IntN(len(names))], Kind: schema.HasMany}
			if r.IntN(3) == 0 {
				rel.Kind = schema.MorphTo
			}
			m.Relations = append(m.Relations, rel)
			encoded = append(encoded, []any{rel.Name, rel.Kind == schema.MorphTo})
		}
		last := r.IntN(2) == 0
		models = append(models, m)
		requests = append(requests, map[string]any{"fn": "fixable", "relations": encoded, "last": last})
	}
	for i, answer := range leanmodel.Ask(t, requests) {
		var want []string
		if err := json.Unmarshal(answer, &want); err != nil {
			t.Fatal(err)
		}
		if got := fixable(models[i], requests[i]["last"].(bool)); !slices.Equal(got, want) {
			t.Errorf("fixable(%v, last %v) = %q, but the Lean model gives %q", requests[i]["relations"], requests[i]["last"], got, want)
		}
	}
}

// factoryDiff runs both categories, as modelrelation and modelcolumn do
// between them.
var factoryDiff = &analysis.Analyzer{
	Name:     "factorydiff",
	Doc:      "the checks of modelrelation and modelcolumn",
	Requires: []*analysis.Analyzer{inspect.Analyzer, tables.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		Run(pass, Relations|Columns)
		return nil, nil
	},
}

// A genType is a type of a generated world. The world's types are, in
// order, the models Alpha, Bravo, and Charlie, AlphaLink holding Alpha
// with its join row, Nokey with no ID, and a type parameter P.
type genType struct {
	name   string
	fields []string
	cols   map[string]bool
	rels   []map[string]any
}

const (
	genModels  = 3
	genLink    = 3
	genNokey   = 4
	genParam   = 5
	genTypeNum = 6
)

var (
	genNames     = []string{"Alpha", "Bravo", "Charlie", "AlphaLink", "Nokey", "P"}
	genFactories = []string{"alphas", "bravos", "charlies", "alphaLinks", "nokeys", "ps"}
	genRelations = []string{"alphas", "bravos", "charlies", "owner", "items", "links"}
	genKinds     = []string{"belongs_to", "has_one", "has_many", "belongs_to_many", "has_many_through"}
	genMethods   = []string{"For", "Has", "HasOne", "HasWith", "Attach", "AttachWith"}
)

// genWorld generates the source of package pkg and the Lean model's world
// of it. It generates the keys of each has_one or has_many relationship
// with the world's keys flag for it, which relates must agree with.
func genWorld(r *rand.Rand, pkg string) (string, []map[string]any) {
	types := make([]*genType, genTypeNum)
	for i := range genModels {
		t := &genType{name: genNames[i], cols: map[string]bool{"id": true}, fields: []string{"ID int64"}}
		if r.IntN(2) == 0 {
			t.fields = append(t.fields, "Code string")
			t.cols["code"] = true
		}
		if r.IntN(3) == 0 {
			t.fields = append(t.fields, "OwnerRef int64")
			t.cols["owner_ref"] = true
		}
		// The foreign keys of the others' has_one and has_many
		// relationships.
		for j := range genModels {
			if r.IntN(2) == 0 {
				t.fields = append(t.fields, genNames[j]+"ID int64")
				t.cols[strings.ToLower(genNames[j])+"_id"] = true
			}
		}
		types[i] = t
	}
	for i := range genModels {
		m := types[i]
		names := slices.Clone(genRelations)
		r.Shuffle(len(names), func(a, b int) { names[a], names[b] = names[b], names[a] })
		for _, name := range names[:1+r.IntN(5)] {
			kind := genKinds[r.IntN(len(genKinds))]
			target := []int{0, 1, 2, genNokey}[r.IntN(4)]
			var opts []string
			hops := []string{}
			keys := true
			switch kind {
			case "has_one", "has_many":
				fk := strings.ToLower(m.name) + "_id"
				if r.IntN(3) == 0 {
					opts = append(opts, "local_key=code")
					keys = m.cols["code"]
				}
				if r.IntN(3) == 0 {
					opts = append(opts, "foreign_key=owner_ref")
					fk = "owner_ref"
				}
				keys = keys && target != genNokey && types[target].cols[fk]
			case "has_many_through":
				hops = []string{genRelations[r.IntN(len(genRelations))], genRelations[r.IntN(len(genRelations))]}
				opts = append(opts, "through="+hops[0]+"."+hops[1])
			}
			typ := "[]" + genNames[target]
			if kind == "has_one" || kind == "belongs_to" {
				typ = "*" + genNames[target]
			}
			tag := strings.Join(append([]string{kind}, opts...), ",")
			field := strings.ToUpper(name[:1]) + name[1:]
			m.fields = append(m.fields, fmt.Sprintf("%s %s `model:%q`", field, typ, tag))
			m.rels = append(m.rels, map[string]any{"name": name, "kind": kind, "target": target, "hops": hops, "keys": keys})
		}
	}
	types[genLink] = &genType{name: "AlphaLink", fields: []string{"Alpha", "Join Pivot `model:\"join\"`"}, rels: types[0].rels}
	types[genNokey] = &genType{name: "Nokey", fields: []string{"Name string"}}
	types[genParam] = &genType{name: "P"}

	var src strings.Builder
	fmt.Fprintf(&src, "package %s\n\nimport (\n\t\"go.laravel.com/db\"\n\t\"go.laravel.com/factory\"\n)\n\n", pkg)
	src.WriteString("type Pivot struct {\n\tLevel string\n}\n\n")
	for _, t := range types[:genParam] {
		fmt.Fprintf(&src, "type %s struct {\n\t%s\n}\n\n", t.name, strings.Join(t.fields, "\n\t"))
	}
	src.WriteString("var (\n\tlinks map[int]db.Values\n")
	for i, t := range types[:genParam] {
		fmt.Fprintf(&src, "\t%s = factory.New(func(*factory.Faker) %s { return %[2]s{} })\n", genFactories[i], t.name)
	}
	src.WriteString(")\n\n")

	world := make([]map[string]any, genTypeNum)
	for i, t := range types {
		rels := t.rels
		if rels == nil {
			rels = []map[string]any{}
		}
		w := map[string]any{"name": t.name, "type": pkg + "." + t.name, "schema": "model", "seen": i != genParam, "rels": rels}
		switch i {
		case genLink:
			w["name"], w["schema"], w["embedded"] = "Alpha", "joinRow", 0
		case genNokey:
			w["schema"], w["problem"] = "problem", fmt.Sprintf("a model's key is its ID field, but %s.Nokey has no ID column", pkg)
		case genParam:
			w["type"] = "P"
		}
		world[i] = w
	}

	return src.String(), world
}

// genCall generates a factory call on the world and its request to the
// Lean model.
func genCall(r *rand.Rand, world []map[string]any) (string, map[string]any) {
	method := genMethods[r.IntN(len(genMethods))]
	m, rel := r.IntN(genTypeNum), r.IntN(genTypeNum)
	names := append(slices.Clone(genRelations), "zzz")
	name := names[r.IntN(len(names))]
	// Mostly a name the model has, whose checks go on past the lookup.
	if rels := world[m]["rels"].([]map[string]any); len(rels) > 0 && r.IntN(4) != 0 {
		found := rels[r.IntN(len(rels))]
		name = found["name"].(string)
		// Mostly the relationship's model, whose checks go on past
		// Relate's.
		if r.IntN(3) != 0 {
			rel = found["target"].(int)
		}
	}
	var code string
	switch method {
	case "For":
		code = fmt.Sprintf("%s.For(%q, nil)", genFactories[m], name)
	case "Has":
		code = fmt.Sprintf("%s.Has(%q, 1, %s)", genFactories[m], name, genFactories[rel])
	case "HasOne":
		code = fmt.Sprintf("%s.HasOne(%q, %s)", genFactories[m], name, genFactories[rel])
	case "HasWith":
		code = fmt.Sprintf("%s.HasWith(%q, 1, %s, nil)", genFactories[m], name, genFactories[rel])
	case "Attach":
		code = fmt.Sprintf("%s.Attach(%q, 1)", genFactories[m], name)
	case "AttachWith":
		code = fmt.Sprintf("%s.AttachWith(%q, links)", genFactories[m], name)
	}
	request := map[string]any{"fn": "factory", "models": world, "method": method, "m": m, "n": name, "r": rel, "rKnown": rel != genParam}

	return code, request
}

// genModule writes worlds of models and factory calls on them to a module
// in dir, each call with a want of the Lean model's report on it, and
// returns the worlds' package paths. The "did you mean" hint isn't the
// model's.
func genModule(t *testing.T, dir string, ask func([]map[string]any) []json.RawMessage) []string {
	t.Helper()
	r := rand.New(rand.NewPCG(13, 14))
	for _, f := range []string{"go.mod", "go.sum"} {
		b, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", f))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, f), b, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	type world struct {
		pkg, src string
		calls    []string
	}
	var worlds []world
	var requests []map[string]any
	for i := range 150 {
		pkg := fmt.Sprintf("w%d", i)
		src, models := genWorld(r, pkg)
		w := world{pkg: pkg, src: src}
		for range 20 {
			code, request := genCall(r, models)
			w.calls = append(w.calls, code)
			requests = append(requests, request)
		}
		worlds = append(worlds, w)
	}
	answers := ask(requests)
	var patterns []string
	for i, w := range worlds {
		var src strings.Builder
		src.WriteString(w.src)
		src.WriteString("func calls[P any](ps *factory.Factory[P]) {\n")
		for j, code := range w.calls {
			var want string
			if err := json.Unmarshal(answers[i*20+j], &want); err != nil {
				t.Fatal(err)
			}
			src.WriteString("\t" + code)
			if want != "" {
				fmt.Fprintf(&src, " // want `^%s( \\(did you mean \"[^\"]*\"\\?\\))?$`", regexp.QuoteMeta(want))
			}
			src.WriteString("\n")
		}
		src.WriteString("}\n")
		if err := os.MkdirAll(filepath.Join(dir, w.pkg), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, w.pkg, w.pkg+".go"), []byte(src.String()), 0o600); err != nil {
			t.Fatal(err)
		}
		patterns = append(patterns, "example.com/app/"+w.pkg)
	}

	return patterns
}

// TestFactoryAgreesWithLean holds the analyzer's reports on generated
// factory calls to the Lean model's, Factory.analyze, in its messages. It
// type-checks the framework, and runs none of it.
func TestFactoryAgreesWithLean(t *testing.T) {
	dir := t.TempDir()
	patterns := genModule(t, dir, func(requests []map[string]any) []json.RawMessage { return leanmodel.Ask(t, requests) })
	for _, result := range analysistest.Run(t, dir, factoryDiff, patterns...) {
		for _, err := range result.Pass.TypeErrors {
			t.Errorf("%s: %v", result.Pass.Pkg.Path(), err)
		}
	}
}
