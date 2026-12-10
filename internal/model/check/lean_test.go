//go:build leanmodel

package check

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/constant"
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
		src, models := genWorld(r, pkg, false)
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
// relationship's model, and R the children's model; and operation is the
// operation the message names, which frameworkPasses checks the callers
// pass. A kind is printed as the framework's relationKind constant of the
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
		case "operation":
			// The Lean model's notParent is Associated's, and its through
			// Relate's.
			switch {
			case msg["op"] != nil:
				return msg["op"].(string), true
			case msg["via"] != nil:
				return msg["via"].(string), true
			case msg["msg"] == "notParent":
				return "Associated", true
			case msg["msg"] == "through":
				return "Relate", true
			}
		case "r.kind":
			k := msg["kind"].(string)
			return k, slices.Contains(kinds, k)
		case "target.model":
			return at("want")["type"].(string), true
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
	}
	// Every kind the Lean model names, in each message that names one.
	for _, k := range genKinds {
		cases = append(cases,
			testCase{"parentOf", 0, map[string]any{"msg": "notParent", "m": 0, "n": "comments", "kind": k}},
			testCase{"joinOf", 0, map[string]any{"msg": "notJoined", "via": "Attach", "m": 0, "n": "comments", "kind": k}},
			testCase{"joinOf", 0, map[string]any{"msg": "notJoined", "via": "AttachWith", "m": 0, "n": "comments", "kind": k}})
	}
	if !slices.Equal(slices.Sorted(slices.Values(genKinds)), slices.Sorted(slices.Values(kinds))) {
		t.Errorf("the Lean model's kinds are %q, but the framework's %q", genKinds, kinds)
	}
	// The operations the formats name are those the factory's model
	// functions pass. parentOf passes Associated's on to writeSchema.
	files := pkg.Syntax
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
			v, ok := value(c.msg, e)
			if !ok {
				t.Errorf("the framework's %s passes %s, whose value for %v the test doesn't know", c.fn, e, c.msg)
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
