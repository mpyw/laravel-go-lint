//go:build leanmodel

package check

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"math/rand/v2"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/framework"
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
// with its join row, Nokey with no ID, the interface Ownable that the
// morph_to relationships hold, Loop that embeds a pointer to itself,
// which the framework can't read in words the reader gives, and a type
// parameter P.
type genType struct {
	name   string
	fields []string
	cols   map[string]bool
	// colTypes are the Go types of the columns that a local_key names.
	colTypes map[string]string
	// owns reports that *T implements Ownable.
	owns bool
	rels []map[string]any
	// methods are declarations after the type's.
	methods []string
}

const (
	genModels  = 3
	genLink    = 3
	genNokey   = 4
	genIface   = 5
	genLoop    = 6
	genParam   = 7
	genTypeNum = 8
)

var (
	genNames     = []string{"Alpha", "Bravo", "Charlie", "AlphaLink", "Nokey", "Ownable", "Loop", "P"}
	genFactories = []string{"alphas", "bravos", "charlies", "alphaLinks", "nokeys", "ownables", "loops", "ps"}
	genRelations = []string{"alphas", "bravos", "charlies", "owner", "items", "links"}
	genKinds     = []string{
		"belongs_to", "has_one", "has_many", "belongs_to_many", "morph_to", "morph_one", "morph_many",
		"morph_to_many", "morphed_by_many", "has_one_through", "has_many_through",
	}
	// genMorphs are the names that morph relationships give their
	// inverse, whose columns some models have.
	genMorphs  = []string{"owner", "links"}
	genMethods = []string{"For", "Has", "HasOne", "HasWith", "Attach", "AttachWith"}
)

// genTarget returns a random target of a relationship of kind: the
// interface for morph_to, and for the others a model, Nokey, or Loop, or
// for a join table AlphaLink too. A join row is a target only of a kind
// with a join table: the reader gives the others an Issue.
func genTarget(r *rand.Rand, kind string) int {
	switch kind {
	case "morph_to":
		return genIface
	case "belongs_to_many", "morph_to_many", "morphed_by_many":
		return []int{0, 1, 2, 0, 1, 2, genNokey, genLink, genLoop}[r.IntN(9)]
	}

	// Mostly a model, whose keys relates reads.
	return []int{0, 1, 2, 0, 1, 2, genNokey, genLoop}[r.IntN(8)]
}

// genKeys returns what relater reads on a new m for rel, as the Lean
// model's Keys: the local key, the null in it, and the keys on the
// target, which relates must agree with.
func genKeys(types []*genType, m *genType, kind, local, foreign, morph string, target int) map[string]any {
	keys := map[string]any{"local": true, "null": "no", "foreign": true}
	if target >= genModels {
		// The analyzer doesn't read the keys of a target that isn't a
		// model.
		return keys
	}
	t := types[target]
	ok := true
	switch kind {
	case "has_one", "has_many":
		keys["foreign"] = t.cols[foreign]
	case "morph_one", "morph_many":
		var inverse map[string]any
		for _, rel := range t.rels {
			if rel["name"] == morph {
				inverse = rel
			}
		}
		ok = inverse != nil && inverse["kind"] == "morph_to" && m.owns
		keys["foreign"] = t.cols[morph+"_id"] && t.cols[morph+"_type"]
	default:
		return keys
	}
	if local != "" {
		ok = ok && m.cols[local]
		switch m.colTypes[local] {
		case "*string":
			keys["null"] = "yes"
		case "Ref":
			// Ref's Value returns nil for its zero value.
			keys["null"], keys["value"] = "valuer", "null"
		}
	}
	keys["local"] = ok

	return keys
}

// genWorld generates the source of package pkg and the Lean model's world
// of it. It generates the keys of each has_one, has_many, morph_one, or
// morph_many relationship with the world's keys for it, which relates
// must agree with.
func genWorld(r *rand.Rand, pkg string) (string, []map[string]any) {
	types := make([]*genType, genTypeNum)
	for i := range genModels {
		t := &genType{
			name: genNames[i], cols: map[string]bool{"id": true}, colTypes: map[string]string{},
			fields: []string{"ID int64"}, owns: r.IntN(2) == 0,
		}
		if r.IntN(2) == 0 {
			// The local key's zero value is null, not null, or what a
			// driver.Valuer's Value says.
			typ := []string{"string", "*string", "Ref"}[r.IntN(3)]
			t.fields = append(t.fields, "Code "+typ)
			t.cols["code"], t.colTypes["code"] = true, typ
		}
		if r.IntN(3) == 0 {
			t.fields = append(t.fields, "OwnerRef int64")
			t.cols["owner_ref"] = true
		}
		// The foreign keys of the others' has_one and has_many
		// relationships, and the columns of a morph relationship's
		// inverse.
		for j := range genModels {
			if r.IntN(2) == 0 {
				t.fields = append(t.fields, genNames[j]+"ID int64")
				t.cols[strings.ToLower(genNames[j])+"_id"] = true
			}
		}
		for _, morph := range genMorphs {
			if r.IntN(2) == 0 {
				field := strings.ToUpper(morph[:1]) + morph[1:]
				t.fields = append(t.fields, field+"ID int64", field+"Type string")
				t.cols[morph+"_id"], t.cols[morph+"_type"] = true, true
			}
		}
		if t.owns {
			t.methods = append(t.methods, fmt.Sprintf("func (*%s) isOwnable() {}", t.name))
		}
		types[i] = t
	}
	type genRel struct {
		name, kind, field, local, foreign, morph string
		target                                   int
		hops                                     []string
	}
	rels := make([][]genRel, genModels)
	for i := range genModels {
		m := types[i]
		names := slices.Clone(genRelations)
		r.Shuffle(len(names), func(a, b int) { names[a], names[b] = names[b], names[a] })
		names = names[:1+r.IntN(5)]
		fields := map[string]bool{}
		// Mostly a morph_to relationship first, which a morph
		// relationship of another model may name as its inverse.
		inverse := r.IntN(3) != 0
		if inverse {
			names = append([]string{genMorphs[r.IntN(len(genMorphs))]}, names...)
		}
		// Now and then a second relationship of a name, which shadows the
		// first: its field's name is in capitals, as in OWNER, whose snake
		// case is owner too.
		if r.IntN(3) == 0 {
			names = append(names, names[r.IntN(len(names))])
		}
		for k, name := range names {
			field := strings.ToUpper(name[:1]) + name[1:]
			if fields[field] {
				field = strings.ToUpper(name)
			}
			if fields[field] {
				continue
			}
			fields[field] = true
			kind := genKinds[r.IntN(len(genKinds))]
			if inverse && k == 0 {
				kind = "morph_to"
			}
			rel := genRel{name: name, kind: kind, field: field, target: genTarget(r, kind), hops: []string{}}
			var opts []string
			switch kind {
			case "has_one", "has_many", "morph_one", "morph_many":
				if r.IntN(3) == 0 {
					opts = append(opts, "local_key=code")
					rel.local = "code"
				}
			}
			switch kind {
			case "has_one", "has_many":
				rel.foreign = strings.ToLower(m.name) + "_id"
				if r.IntN(3) == 0 {
					opts = append(opts, "foreign_key=owner_ref")
					rel.foreign = "owner_ref"
				}
			case "morph_one", "morph_many", "morph_to_many", "morphed_by_many":
				rel.morph = genMorphs[r.IntN(len(genMorphs))]
				opts = append(opts, "name="+rel.morph)
			case "has_one_through", "has_many_through":
				rel.hops = []string{genRelations[r.IntN(len(genRelations))], genRelations[r.IntN(len(genRelations))]}
				opts = append(opts, "through="+rel.hops[0]+"."+rel.hops[1])
			}
			typ := "[]" + genNames[rel.target]
			switch kind {
			case "morph_to":
				typ = "Ownable"
			case "has_one", "belongs_to", "morph_one", "has_one_through":
				typ = "*" + genNames[rel.target]
			}
			tag := strings.Join(append([]string{kind}, opts...), ",")
			m.fields = append(m.fields, fmt.Sprintf("%s %s `model:%q`", field, typ, tag))
			m.rels = append(m.rels, map[string]any{"name": name, "kind": kind, "target": rel.target, "hops": rel.hops})
			rels[i] = append(rels[i], rel)
		}
	}
	// The keys, once every model's relationships are there: a morph
	// relationship's inverse is the target's.
	for i := range genModels {
		for j, rel := range rels[i] {
			types[i].rels[j]["keys"] = genKeys(types, types[i], rel.kind, rel.local, rel.foreign, rel.morph, rel.target)
		}
	}
	types[genLink] = &genType{name: "AlphaLink", fields: []string{"Alpha", "Join Pivot `model:\"join\"`"}, rels: types[0].rels}
	types[genNokey] = &genType{name: "Nokey", fields: []string{"Name string"}}
	types[genIface] = &genType{name: "Ownable"}
	types[genLoop] = &genType{name: "Loop", fields: []string{"ID int64", "*Loop"}}
	types[genParam] = &genType{name: "P"}

	var src strings.Builder
	fmt.Fprintf(&src, "package %s\n\nimport (\n\t\"database/sql/driver\"\n\n\t\"go.laravel.com/db\"\n\t\"go.laravel.com/factory\"\n)\n\n", pkg)
	src.WriteString("type Pivot struct {\n\tLevel string\n}\n\n")
	src.WriteString("type Ref struct {\n\tS string\n}\n\n")
	src.WriteString("func (r Ref) Value() (driver.Value, error) {\n\tif r.S == \"\" {\n\t\treturn nil, nil\n\t}\n\n\treturn r.S, nil\n}\n\n")
	src.WriteString("type Ownable interface {\n\tisOwnable()\n}\n\n")
	for i, t := range types[:genParam] {
		if i == genIface {
			continue
		}
		fmt.Fprintf(&src, "type %s struct {\n\t%s\n}\n\n", t.name, strings.Join(t.fields, "\n\t"))
		for _, method := range t.methods {
			src.WriteString(method + "\n\n")
		}
	}
	src.WriteString("var (\n\tlinks map[int]db.Values\n")
	for i, t := range types[:genParam] {
		zero := t.name + "{}"
		if i == genIface {
			zero = "nil"
		}
		fmt.Fprintf(&src, "\t%s = factory.New(func(*factory.Faker) %s { return %s })\n", genFactories[i], t.name, zero)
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
		case genIface:
			w["schema"], w["problem"] = "problem", fmt.Sprintf("a model is a struct with an ID field, but %s.Ownable is a interface", pkg)
		case genLoop:
			w["schema"] = "unread"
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
	// Half the calls are on a model, whose checks go on past M's.
	if r.IntN(2) == 0 {
		m = r.IntN(genModels)
	}
	names := append(slices.Clone(genRelations), "zzz")
	name := names[r.IntN(len(names))]
	// Mostly a name the model has, whose checks go on past the lookup.
	if rels := world[m]["rels"].([]map[string]any); len(rels) > 0 && r.IntN(4) != 0 {
		// For Relate, mostly a relationship whose keys relater reads.
		keyed := slices.DeleteFunc(slices.Clone(rels), func(rel map[string]any) bool {
			return !slices.Contains([]string{"has_one", "has_many", "morph_one", "morph_many"}, rel["kind"].(string))
		})
		if method != "For" && method != "Attach" && method != "AttachWith" && len(keyed) > 0 && r.IntN(3) != 0 {
			rels = keyed
		}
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

// genCalls is the number of calls on each world.
const genCalls = 40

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
		for range genCalls {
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
			if err := json.Unmarshal(answers[i*genCalls+j], &want); err != nil {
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

// frameworkPanics returns the format and the argument expressions of each
// panic(fmt.Sprintf(...)) in the model package's function fn, in order. A
// method is named by its receiver's type, as in schema.relation.
func frameworkPanics(t *testing.T, files []*ast.File, fn string) [][]string {
	t.Helper()
	var out [][]string
	for _, f := range files {
		for _, decl := range f.Decls {
			fd, ok := decl.(*ast.FuncDecl)
			if !ok || declName(fd) != fn {
				continue
			}
			ast.Inspect(fd.Body, func(n ast.Node) bool {
				outer, ok := n.(*ast.CallExpr)
				if !ok || types.ExprString(outer.Fun) != "panic" || len(outer.Args) != 1 {
					return true
				}
				inner, ok := outer.Args[0].(*ast.CallExpr)
				if !ok || types.ExprString(inner.Fun) != "fmt.Sprintf" {
					return true
				}
				lit, ok := inner.Args[0].(*ast.BasicLit)
				if !ok || lit.Kind != token.STRING {
					t.Fatalf("%s panics with a format that isn't a literal", fn)
				}
				format, _ := strconv.Unquote(lit.Value)
				call := []string{format}
				for _, arg := range inner.Args[1:] {
					call = append(call, types.ExprString(arg))
				}
				out = append(out, call)

				return true
			})
		}
	}
	if len(out) == 0 {
		t.Fatalf("the model package has no function %s that panics", fn)
	}

	return out
}

// declName is fd's name, after its receiver's type for a method.
func declName(fd *ast.FuncDecl) string {
	if fd.Recv == nil {
		return fd.Name.Name
	}
	recv := fd.Recv.List[0].Type
	if star, ok := recv.(*ast.StarExpr); ok {
		recv = star.X
	}

	return types.ExprString(recv) + "." + fd.Name.Name
}

// frameworkPasses reports whether the model package's function fn calls
// callee with lit as an argument, as Relate passes "Relate" to
// writeSchema.
func frameworkPasses(files []*ast.File, fn, callee, lit string) bool {
	found := false
	for _, f := range files {
		for _, decl := range f.Decls {
			fd, ok := decl.(*ast.FuncDecl)
			if !ok || declName(fd) != fn {
				continue
			}
			ast.Inspect(fd.Body, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				name := types.ExprString(call.Fun)
				if i := strings.IndexByte(name, '['); i >= 0 {
					name = name[:i]
				}
				if name != callee && !strings.HasSuffix(name, "."+callee) {
					return true
				}
				for _, arg := range call.Args {
					if types.ExprString(arg) == strconv.Quote(lit) {
						found = true
					}
				}

				return true
			})
		}
	}

	return found
}

// TestFactoryMessagesAreTheFrameworks holds the Lean model's words for
// each panic, factoryMessage in proof/Main.lean, to the framework's
// format strings, so that a change of the framework's words fails it. It
// parses the framework's source, and runs none of it: each argument
// expression of a format is given the value the framework computes for
// it in the test's world, by reading.
func TestFactoryMessagesAreTheFrameworks(t *testing.T) {
	keys := map[string]any{"local": true, "null": "no", "foreign": true}
	rel := func(name, kind string, target int) map[string]any {
		return map[string]any{"name": name, "kind": kind, "target": target, "hops": []string{}, "keys": keys}
	}
	model := func(name, typ, schema string, rels ...map[string]any) map[string]any {
		if rels == nil {
			rels = []map[string]any{}
		}
		return map[string]any{"name": name, "type": typ, "schema": schema, "seen": true, "rels": rels}
	}
	link := model("Role", "models.UserRole", "joinRow")
	link["embedded"] = 3
	// Post at 0, Comment at 1, UserRole at 2, and Role at 3.
	world := []map[string]any{
		model("Post", "models.Post", "model", rel("comments", "has_many", 1), rel("user", "belongs_to", 3)),
		model("Comment", "models.Comment", "model"),
		link,
		model("Role", "models.Role", "model"),
	}
	cases := []struct {
		// fn is the framework's function, and panic the index of its
		// panic.
		fn    string
		panic int
		msg   map[string]any
		// args are the values of the format's argument expressions.
		args map[string]string
	}{
		{"writeSchema", 0, map[string]any{"msg": "takesModel", "op": "Relate", "m": 2},
			map[string]string{"operation": "Relate", "reflect.TypeFor[T]()": "models.UserRole", "s.name": "Role"}},
		{"writeSchema", 0, map[string]any{"msg": "takesModel", "op": "Create", "m": 2},
			map[string]string{"operation": "Create", "reflect.TypeFor[T]()": "models.UserRole", "s.name": "Role"}},
		{"schema.relation", 0, map[string]any{"msg": "noRelation", "m": 1, "n": "x"},
			map[string]string{"s.name": "Comment", "name": "x"}},
		{"schema.relation", 1, map[string]any{"msg": "noRelation", "m": 0, "n": "x"},
			map[string]string{"s.name": "Post", "name": "x", `strings.Join(names, ", ")`: "comments, user"}},
		{"parentOf", 0, map[string]any{"msg": "notParent", "m": 0, "n": "comments", "kind": "has_many"},
			map[string]string{"operation": "Associated", "s.name": "Post", "name": "comments", "r.kind": "has_many"}},
		{"Relate", 0, map[string]any{"msg": "relateParent", "m": 0, "n": "user"},
			map[string]string{"s.name": "Post", "relation": "user"}},
		{"Relate", 1, map[string]any{"msg": "wrongModel", "m": 0, "n": "comments", "want": 1, "got": 3},
			map[string]string{"s.name": "Post", "relation": "comments", "target.model": "models.Comment", "reflect.TypeFor[R]()": "models.Role"}},
		{"relation.readOnly", 0, map[string]any{"msg": "through", "m": 0, "n": "comments", "intermediate": 1, "hop": "y"},
			map[string]string{"operation": "Relate", "s.name": "Post", "r.name": "comments", "intermediate.name": "Comment", "r.through[1]": "y"}},
		{"joinOf", 0, map[string]any{"msg": "notJoined", "via": "Attach", "m": 0, "n": "comments", "kind": "has_many"},
			map[string]string{"operation": "Attach", "s.name": "Post", "relation": "comments", "r.kind": "has_many"}},
		{"joinOf", 0, map[string]any{"msg": "notJoined", "via": "AttachWith", "m": 0, "n": "comments", "kind": "has_many"},
			map[string]string{"operation": "AttachWith", "s.name": "Post", "relation": "comments", "r.kind": "has_many"}},
	}
	// The operations the formats name are those the factory's model
	// functions pass. parentOf passes Associated's on to writeSchema.
	files := framework.Model(t).Syntax
	for _, p := range [][3]string{
		{"Associated", "parentOf", "Associated"},
		{"Relate", "writeSchema", "Relate"},
		{"Relate", "readOnly", "Relate"},
		{"Create", "writeSchema", "Create"},
		{"Attach", "joinOf", "Attach"},
		{"AttachWith", "joinOf", "AttachWith"},
	} {
		if !frameworkPasses(files, p[0], p[1], p[2]) {
			t.Errorf("the framework's %s doesn't pass %q to %s", p[0], p[2], p[1])
		}
	}
	var requests []map[string]any
	for _, c := range cases {
		requests = append(requests, map[string]any{"fn": "factoryMessage", "models": world, "message": c.msg})
	}
	answers := leanmodel.Ask(t, requests)
	for i, c := range cases {
		panics := frameworkPanics(t, files, c.fn)
		if c.panic >= len(panics) {
			t.Errorf("the framework's %s has %d panics, not %d", c.fn, len(panics), c.panic+1)
			continue
		}
		format, exprs := panics[c.panic][0], panics[c.panic][1:]
		var args []any
		for _, e := range exprs {
			v, ok := c.args[e]
			if !ok {
				t.Errorf("the framework's %s passes %s, whose value the test doesn't give", c.fn, e)
			}
			args = append(args, v)
		}
		var lean string
		if err := json.Unmarshal(answers[i], &lean); err != nil {
			t.Fatal(err)
		}
		if want := fmt.Sprintf(format, args...); "model: "+lean != want {
			t.Errorf("for %v, the Lean model says %q, but the framework %q", c.msg, lean, want)
		}
	}
}
