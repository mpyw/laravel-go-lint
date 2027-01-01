//go:build leanmodel

// The tests hold check.go's fixable and the analyzer's reports to the Lean
// model, and the model's words to the framework's. The package has one
// subject, check.go, so they join its namespace.
//
//declscope:namespace check

package check

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/types"
	"slices"
	"strconv"
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"pgregory.net/rapid"

	"github.com/mpyw/laravel-go-lint/internal/framework"
	"github.com/mpyw/laravel-go-lint/internal/generated"
	"github.com/mpyw/laravel-go-lint/internal/leanmodel"
	"github.com/mpyw/laravel-go-lint/internal/model/schema"
	"github.com/mpyw/laravel-go-lint/internal/model/tables"
	"github.com/mpyw/laravel-go-lint/internal/random"
)

func TestFixableAgreesWithLean(t *testing.T) {
	model := leanmodel.Start(t)
	names := rapid.SampledFrom([]string{"user", "commentable", "posts", "tags"})
	kinds := rapid.SampledFrom([]schema.Kind{schema.HasMany, schema.HasMany, schema.MorphTo})
	relations := rapid.SliceOfN(rapid.Custom(func(t *rapid.T) *schema.Relation {
		return &schema.Relation{Name: names.Draw(t, "name"), Kind: kinds.Draw(t, "kind")}
	}), 0, 5)
	random.Check(t, 3000, func(t *rapid.T) {
		m := &schema.Model{Relations: relations.Draw(t, "relations")}
		last := rapid.Bool().Draw(t, "last")
		encoded := []any{}
		for _, rel := range m.Relations {
			encoded = append(encoded, []any{rel.Name, rel.Kind == schema.MorphTo})
		}
		var want []string
		model.Ask(t, map[string]any{"fn": "fixable", "relations": encoded, "last": last}, &want)
		if got := fixable(m, last); !slices.Equal(got, want) {
			t.Errorf("fixable(%v, last %v) = %q, but the Lean model gives %q", encoded, last, got, want)
		}
	})
}

// pathRelations are the relationships' fields of a generated model, with their
// names in snake case. Two have the same one, and two are one letter apart.
var pathRelations = [][2]string{{"Posts", "posts"}, {"Ports", "ports"}, {"Author", "author"}, {"URLPath", "url_path"}, {"UrlPath", "url_path"}}

// pathModels are the generated models. Keyless has no ID, so the framework
// can't read it.
var pathModels = []string{"Alpha", "Bravo", "Charlie", "Keyless"}

// A pathRelation is a relationship of a generated model, as the Lean model
// reads it.
type pathRelation struct {
	name    string
	morphTo bool
	target  int
}

// A pathCase is the source of the generated models, their relationships, and a
// path from the first one.
type pathCase struct {
	src    string
	models [][]pathRelation
	path   []string
}

func pathCaseOf(r random.Rand) pathCase {
	c := pathCase{models: make([][]pathRelation, len(pathModels))}
	var src strings.Builder
	src.WriteString("package w0\n\nimport \"go.laravel.com/model\"\n\ntype Ownable interface{ owned() }\n\n")
	for i, name := range pathModels {
		fmt.Fprintf(&src, "type %s struct {\n", name)
		if name != "Keyless" {
			src.WriteString("\tID int64\n")
		}
		for _, at := range r.Perm(len(pathRelations))[:r.IntN(len(pathRelations)+1)] {
			rel := pathRelation{pathRelations[at][1], r.OneIn(5), r.IntN(len(pathModels))}
			field := fmt.Sprintf("%s []%s `model:\"has_many\"`", pathRelations[at][0], pathModels[rel.target])
			if rel.morphTo {
				field = pathRelations[at][0] + " Ownable `model:\"morph_to\"`"
			}
			src.WriteString("\t" + field + "\n")
			c.models[i] = append(c.models[i], rel)
		}
		src.WriteString("}\n\n")
	}
	c.src = src.String()
	// Most segments name a relationship of the model that the path is at.
	at := 0
	for range 1 + r.IntN(4) {
		name := random.Pick(r, "posts", "port", "psots", "authr", "urlpath", "zzz", "")
		rels := c.models[at]
		if len(rels) > 0 && !r.OneIn(4) {
			name = rels[r.IntN(len(rels))].name
		}
		c.path = append(c.path, name)
		for _, rel := range rels {
			if rel.name == name {
				at = rel.target
			}
		}
	}

	return c
}

// TestPathsAgreeWithLean holds the walk of a dotted path, and the edit of -fix,
// to the Lean model's Monotone.reason, Fix.walk, and Fix.round.
func TestPathsAgreeWithLean(t *testing.T) {
	model := leanmodel.Start(t)
	imports := generated.Load(t, "go.laravel.com/model")
	cases := rapid.Custom(func(t *rapid.T) pathCase { return pathCaseOf(random.From(t)) })
	var got []analysis.Diagnostic
	paths := &analysis.Analyzer{
		Name: "paths", Doc: "the checks of modelrelation", Requires: factoryDiff.Requires,
		Run: func(pass *analysis.Pass) (any, error) {
			reporting := *pass
			reporting.Report = func(d analysis.Diagnostic) { got = append(got, d) }
			Run(&reporting, Relations)

			return nil, nil
		},
	}
	outcomes := map[string]int{}
	random.Check(t, 4000, func(t *rapid.T) {
		c := cases.Draw(t, "case")
		models := [][]any{}
		for _, rels := range c.models {
			encoded := []any{}
			for _, rel := range rels {
				encoded = append(encoded, []any{rel.name, []any{rel.morphTo, rel.target}})
			}
			models = append(models, encoded)
		}
		var lean *struct {
			Kind, Segment string
			Model, Index  int
			Fixed         []string
		}
		model.Ask(t, map[string]any{"fn": "pathWalk", "models": models, "known": []bool{true, true, true, false}, "path": c.path}, &lean)
		path := strings.Join(c.path, ".")
		src := fmt.Sprintf("%svar _ = model.Query[Alpha]().With(%q)\n", c.src, path)
		got = nil
		generated.Reports(t, paths, imports.Check(t, "example.com/app/w0", src))
		if lean == nil {
			outcomes["silent"]++
			if len(got) > 0 {
				t.Errorf("the analyzer reports %q, but the Lean model nothing, in\n%s", got[0].Message, src)
			}

			return
		}
		name, fixed := pathModels[lean.Model], strings.Join(lean.Fixed, ".")
		want := fmt.Sprintf("%s has no relationship %q: ", name, lean.Segment)
		if lean.Kind == "morphPast" {
			want = fmt.Sprintf("%s's %s is a morph_to relationship, so %q can't load past it: load each model's relationships with WithWhere(%q, ", name, lean.Segment, path, strings.Join(c.path[:lean.Index+1], "."))
		}
		if len(got) != 1 || !strings.HasPrefix(got[0].Message, want) {
			t.Fatalf("the analyzer reports %v, but the Lean model %q, in\n%s", got, want, src)
		}
		outcomes[lean.Kind]++
		if lean.Index > 0 {
			outcomes[lean.Kind+" later"]++
		}
		edited := path
		for _, fix := range got[0].SuggestedFixes {
			edited, _ = strconv.Unquote(string(fix.TextEdits[0].NewText))
		}
		if edited != fixed {
			t.Errorf("-fix makes %q of %q, but the Lean model %q, in\n%s", edited, path, fixed, src)
		}
		if fixed != path {
			outcomes["fixed"]++
		}
	})
	t.Logf("outcomes: %v", outcomes)
	for _, outcome := range []string{"silent", "missing", "missing later", "morphPast", "morphPast later", "fixed"} {
		if outcomes[outcome] < 40 {
			t.Errorf("only %d of the generated paths are %s", outcomes[outcome], outcome)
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

// TestFactoryAgreesWithLean holds the analyzer's reports on generated
// factory calls to the Lean model's, Factory.analyze, in its messages. It
// type-checks the framework, and runs none of it. A hint after a report isn't
// the model's.
func TestFactoryAgreesWithLean(t *testing.T) {
	type call struct {
		src, code string
		request   map[string]any
	}
	model := leanmodel.Start(t)
	imports := generated.Load(t, "context", "database/sql/driver", "github.com/google/uuid", "go.laravel.com/db", "go.laravel.com/factory")
	calls := rapid.Custom(func(t *rapid.T) call {
		r := random.From(t)
		src, models := genWorld(r, false)
		code, request := genCall(r, models)
		return call{src, code, request}
	})
	reported := map[string]int{}
	random.Check(t, 6000, func(t *rapid.T) {
		c := calls.Draw(t, "call")
		var want string
		model.Ask(t, c.request, &want)
		pkg := imports.Check(t, "example.com/app/w0", c.src+"func calls[P any](ps *factory.Factory[P]) {\n//line call:1\n"+c.code+"\n}\n")
		reports := generated.Reports(t, factoryDiff, pkg)
		got := reports[1]
		agrees := len(reports) == 0
		if want != "" {
			agrees = len(reports) == 1 && len(got) == 1 && (got[0] == want || strings.HasPrefix(got[0], want+" ("))
		}
		if !agrees {
			t.Errorf("the analyzer reports %v on %s, but the Lean model %q, in\n%s", reports, c.code, want, c.src)
		}
		reported[c.request["method"].(string)+map[bool]string{true: " silent", false: " reported"}[want == ""]]++
	})
	t.Logf("reports: %v", reported)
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

// frameworkKinds returns the values of the model package's relationKind
// constants. relationKind is a string with no String method, so a panic
// prints a kind as its value.
func frameworkKinds(t *testing.T, pkg *types.Package) []string {
	t.Helper()
	var kinds []string
	for _, name := range pkg.Scope().Names() {
		c, ok := pkg.Scope().Lookup(name).(*types.Const)
		if !ok {
			continue
		}
		if named, ok := c.Type().(*types.Named); ok && named.Obj().Name() == "relationKind" {
			kinds = append(kinds, constant.StringVal(c.Val()))
		}
	}
	if len(kinds) == 0 {
		t.Fatal("the model package has no relationKind constants")
	}
	if types.NewMethodSet(pkg.Scope().Lookup("relationKind").Type()).Lookup(pkg, "String") != nil {
		t.Fatal("relationKind has a String method, so a panic doesn't print a kind as its value")
	}

	return kinds
}

// TestFactoryMessagesAreTheFrameworks holds the Lean model's words for
// each panic, factoryMessage in proof/Main.lean, to the framework's
// format strings, so that a change of the framework's words fails it. It
// parses and type-checks the framework's source, and runs none of it.
//
// Each argument expression of a format is given the value the framework
// computes for it, read from the world and the message that the Lean
// model reads, so the test supplies no value of its own. What it supplies
// by hand is which part of them each expression is, read from the
// framework's code: in each function, s is M's schema, so s.name is M's
// name, and reflect.TypeFor[T]() M's type; name, relation, and r.name are
// the relationship's name; names are M's relationships' names; target is
// the relationship's model, intermediate a through relationship's first
// relationship's model, and R the children's model; in
// hooks.FactoryRelation, r.related is the relationship's model, related
// For's parent's, and call the operation; and operation is the operation
// the message names, which frameworkPasses checks the callers pass. A kind is printed as the framework's relationKind constant of the
// message's kind, which frameworkKinds reads, and each of the Lean
// model's kinds must be one.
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
	pkg := framework.Model(t)
	kinds := frameworkKinds(t, pkg.Types)
	// value is the value of the argument expression e of a format, for msg.
	value := func(msg map[string]any, e string) (string, bool) {
		at := func(k string) map[string]any { return world[msg[k].(int)] }
		switch e {
		case "s.name":
			return at("m")["name"].(string), true
		case "reflect.TypeFor[T]()":
			return at("m")["type"].(string), true
		case "name", "relation", "r.name":
			return msg["n"].(string), true
		case `strings.Join(names, ", ")`:
			var names []string
			for _, r := range at("m")["rels"].([]map[string]any) {
				names = append(names, r["name"].(string))
			}
			return strings.Join(names, ", "), true
		case "operation", "call":
			// The Lean model's wrongParent is For's lookup's, and its
			// through Relate's.
			switch {
			case msg["op"] != nil:
				return msg["op"].(string), true
			case msg["via"] != nil:
				return msg["via"].(string), true
			case msg["msg"] == "wrongParent":
				return "factory.For", true
			case msg["msg"] == "through":
				return "Relate", true
			}
		case "r.kind":
			k := msg["kind"].(string)
			return k, slices.Contains(kinds, k)
		case "target.model", "r.related":
			return at("want")["type"].(string), true
		case "related":
			return at("got")["type"].(string), true
		case "reflect.TypeFor[R]()":
			return at("got")["type"].(string), true
		case "intermediate.name":
			return at("intermediate")["name"].(string), true
		case "r.through[1]":
			return msg["hop"].(string), true
		}

		return "", false
	}
	type testCase struct {
		// fn is the framework's function, and panic the index of its
		// panic.
		fn    string
		panic int
		msg   map[string]any
	}
	cases := []testCase{
		{"writeSchema", 0, map[string]any{"msg": "takesModel", "op": "Relate", "m": 2}},
		{"writeSchema", 0, map[string]any{"msg": "takesModel", "op": "Create", "m": 2}},
		{"schema.relation", 0, map[string]any{"msg": "noRelation", "m": 1, "n": "x"}},
		{"schema.relation", 1, map[string]any{"msg": "noRelation", "m": 0, "n": "x"}},
		{"Relate", 0, map[string]any{"msg": "relateParent", "m": 0, "n": "user"}},
		{"Relate", 1, map[string]any{"msg": "wrongModel", "m": 0, "n": "comments", "want": 1, "got": 3}},
		{"relation.readOnly", 0, map[string]any{"msg": "through", "m": 0, "n": "comments", "intermediate": 1, "hop": "y"}},
		// hooks.FactoryRelation is set in the model package's one init.
		{"init", 0, map[string]any{"msg": "wrongParent", "m": 0, "n": "user", "want": 3, "got": 1}},
	}
	// Every kind the Lean model names, in each message that names one.
	for _, k := range genKinds {
		cases = append(cases,
			testCase{"relation.checkParent", 0, map[string]any{"msg": "notParent", "via": "Associated", "m": 0, "n": "comments", "kind": k}},
			testCase{"relation.checkParent", 0, map[string]any{"msg": "notParent", "via": "factory.For", "m": 0, "n": "comments", "kind": k}},
			testCase{"joinOf", 0, map[string]any{"msg": "notJoined", "via": "AttachTo", "m": 0, "n": "comments", "kind": k}},
			testCase{"joinOf", 0, map[string]any{"msg": "notJoined", "via": "AttachWith", "m": 0, "n": "comments", "kind": k}})
	}
	if !slices.Equal(slices.Sorted(slices.Values(genKinds)), slices.Sorted(slices.Values(kinds))) {
		t.Errorf("the Lean model's kinds are %q, but the framework's %q", genKinds, kinds)
	}
	// The operations the formats name are those the factory's model
	// functions pass. AttachTo passes its own on to joinOf through attach.
	// hooks.FactoryRelation builds factory.For from the method it is
	// given, which no literal names, so the value is the test's.
	files := pkg.Syntax
	for _, p := range [][3]string{
		{"Associated", "checkParent", "Associated"},
		{"Associated", "writeSchema", "Associated"},
		{"Relate", "writeSchema", "Relate"},
		{"Relate", "readOnly", "Relate"},
		{"Create", "writeSchema", "Create"},
		{"AttachTo", "attach", "AttachTo"},
		{"AttachWith", "joinOf", "AttachWith"},
	} {
		if !frameworkPasses(files, p[0], p[1], p[2]) {
			t.Errorf("the framework's %s doesn't pass %q to %s", p[0], p[2], p[1])
		}
	}
	lean := leanmodel.Start(t)
	for _, c := range cases {
		panics := frameworkPanics(t, files, c.fn)
		if c.panic >= len(panics) {
			t.Errorf("the framework's %s has %d panics, not %d", c.fn, len(panics), c.panic+1)
			continue
		}
		format, exprs := panics[c.panic][0], panics[c.panic][1:]
		var args []any
		for _, e := range exprs {
			v, ok := value(c.msg, e)
			if !ok {
				t.Errorf("the framework's %s passes %s, whose value for %v the test doesn't know", c.fn, e, c.msg)
			}
			args = append(args, v)
		}
		var got string
		lean.Ask(t, map[string]any{"fn": "factoryMessage", "models": world, "message": c.msg}, &got)
		if want := fmt.Sprintf(format, args...); "model: "+got != want {
			t.Errorf("for %v, the Lean model says %q, but the framework %q", c.msg, got, want)
		}
	}
}
