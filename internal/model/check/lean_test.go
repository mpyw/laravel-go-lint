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
