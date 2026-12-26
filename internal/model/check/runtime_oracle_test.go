//go:build factoryoracle

// The oracle holds the Lean model of the factory methods that check.go
// reports on to the framework, so it joins check.go's namespace.
//
//declscope:namespace check

package check

import (
	"cmp"
	"fmt"
	"go/ast"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/mpyw/laravel-go-lint/internal/framework"
	"github.com/mpyw/laravel-go-lint/internal/generated"
	"github.com/mpyw/laravel-go-lint/internal/leanmodel"
	"github.com/mpyw/laravel-go-lint/internal/random"
)

// The runtime oracle runs generated factory calls on the framework and
// holds what it does to the Lean model's port of it, Factory.runtime.
// TestFactoryAgreesWithLean holds the analyzer to Factory.analyze on the
// same generator, so Factory.sound and Factory.complete are tested
// against Go on both sides.
//
// It runs the framework, so it builds with the factoryoracle tag, needs
// go.laravel.com in the module cache, and needs LGL_LEAN_MODEL, as the
// leanmodel tests do. testdata/go.sum pins the version.

// runtimeWorlds is the number of worlds of each batch: enough that the 3
// batches the controls run reach every floor.
const runtimeWorlds = 30

// runtimeMain runs each world's calls, each under recover, on an
// in-memory SQLite database with a table for each of its models, and
// prints what each did. It takes the imports of the worlds, and the worlds.
const runtimeMain = `package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"

%s)

type outcome struct {
	Panic string ` + "`json:\"panic\"`" + `
	Err   string ` + "`json:\"err\"`" + `
}

func run(call func() error) (got outcome) {
	defer func() {
		if r := recover(); r != nil {
			got.Panic = fmt.Sprint(r)
		}
	}()
	if err := call(); err != nil {
		got.Err = err.Error()
	}

	return got
}

type world struct {
	tables map[string]string
	calls  func(context.Context) []func() error
}

func main() {
	conn, err := db.Open(db.Config{URL: "sqlite::memory:"}, sqlite.Driver)
	if err != nil {
		panic(err)
	}
	ctx := conn.Context(context.Background())
	var out [][]outcome
	for _, w := range worlds {
		for name, columns := range w.tables {
			table := db.TableName(name)
			if _, err := db.Exec(ctx, "DROP TABLE IF EXISTS "+table); err != nil {
				panic(err)
			}
			if _, err := db.Exec(ctx, "CREATE TABLE "+table+" ("+columns+")"); err != nil {
				panic(err)
			}
		}
		var got []outcome
		for _, call := range w.calls(ctx) {
			got = append(got, run(call))
		}
		out = append(out, got)
	}
	_ = json.NewEncoder(os.Stdout).Encode(out)
}

var worlds = []world{
%s}
`

// runtimeOutcome is what the generated program saw a call do.
type runtimeOutcome struct {
	Panic string `json:"panic"`
	Err   string `json:"err"`
}

// leanRuntime is the Lean model's answer to a factoryRuntime request.
type leanRuntime struct {
	Outcome string `json:"outcome"`
	Message string `json:"message"`
	Msg     string `json:"msg"`
	Why     string `json:"why"`
	// T is the type an unread other reads.
	T      int  `json:"t"`
	Tailed bool `json:"tailed"`
}

// TestLeanRuntimeAgreesWithTheFramework generates worlds and factory
// calls as TestFactoryAgreesWithLean does, runs each call on the
// framework, and compares what it does with Factory.runtime:
//
//   - a panic of the model must be the framework's, in the same words,
//   - "other", a panic in words the analyzer doesn't give, must be the
//     framework's panic at the step the model names (otherPanic),
//   - "ok" must be no panic.
//
// Where Factory.reachesTail holds, every check the model ports passed,
// and the model leaves what follows to the tail (Factory.reachesTail_ok).
// There the framework must do what tailPanic predicts from the world:
// return, or panic in words the analyzer leaves to the framework. Elsewhere the
// model's answer is the same whatever the tail (Factory.not_reachesTail),
// so the comparison is exact. Calls on the type parameter P are left out:
// the program can't run them.
//
// The worlds are runnable (genWorld): the unread type is a Loop with a tag
// the framework panics on, which TestFactoryAgreesWithLean's worlds have
// too.
func TestLeanRuntimeAgreesWithTheFramework(t *testing.T) {
	seeds := 10
	if n, err := strconv.Atoi(os.Getenv("LGL_ORACLE_SEEDS")); err == nil {
		seeds = n
	}
	formats := runtimeFormats(t)
	model := leanmodel.Start(t)
	counts := map[string]int{}
	random.Batch(t, seeds, runtimeWorlds, runtimeWorldOf, func(worlds []runtimeWorld, fail random.Fail) {
		files := map[string]string{}
		var imports, list strings.Builder
		for i, w := range worlds {
			files[fmt.Sprintf("w%d/w0.go", i)] = w.src + "func Calls(ctx context.Context) []func() error {\n\treturn []func() error{\n" + strings.Join(w.runs, "") + "\t}\n}\n"
			fmt.Fprintf(&imports, "\tw%d \"example.com/app/w%d\"\n", i, i)
			fmt.Fprintf(&list, "\t{w%d.Tables, w%d.Calls},\n", i, i)
		}
		files["main.go"] = fmt.Sprintf(runtimeMain, imports.String(), list.String())
		var got [][]runtimeOutcome
		generated.Run(t, files, &got)
		for i, w := range worlds {
			if len(got) != len(worlds) || len(got[i]) != len(w.runs) {
				t.Fatalf("the program ran other calls than it was given: %v", got)
			}
			for j, request := range w.requests {
				branch, wrong := compareRuntime(t, model, formats, request, got[i][j])
				for _, k := range branch {
					counts[k]++
				}
				if wrong != "" {
					fail(i, "%s: %s, in\n%s", w.codes[j], wrong, w.src)
				}
			}
		}
	})
	t.Logf("outcomes: %v", counts)
	// A generator that drifts so that some outcome never happens, or every
	// call reaches the tail, would pass while comparing too little. Each
	// panic the Lean model words, and each branch of otherPanic and of
	// tailPanic, must happen.
	for _, k := range []string{
		"ok", "problem", "takesModel", "takesModel Create",
		"noRelation", "notParent", "relateParent", "through", "wrongModel", "notJoined",
		"other unread", "other localKey noRelationNone", "other localKey noRelation", "other localKey inverseKind",
		"other localKey inverseType", "other localKey keyField", "other foreign plain", "other foreign morph",
		"wrongParent",
		"tail For problem", "tail For unread", "tail For keyField belongs_to", "tail For keyField morph_to",
		"tail For return", "tail HasWith requireID",
		"tail Attach requireID", "tail Attach problem", "tail Attach unread", "tail Attach return",
	} {
		if counts[k] == 0 {
			t.Errorf("no generated call has the outcome %s: %v", k, counts)
		}
	}
	exact := 0
	for k, n := range counts {
		if k != "tailed" && !strings.HasPrefix(k, "tail ") {
			exact += n
		}
	}
	if exact < counts["tailed"] {
		t.Errorf("more calls reach the tail than are compared with the Lean model: %v", counts)
	}
}

// A runtimeWorld is a world with calls on it.
type runtimeWorld struct {
	src string
	// codes are the calls, and runs the functions that run them.
	codes, runs []string
	requests    []map[string]any
}

func runtimeWorldOf(r random.Rand) runtimeWorld {
	src, models := genWorld(r, true)
	w := runtimeWorld{src: src}
	for range 40 {
		code, request := genCall(r, models)
		if request["m"] == genParam || request["r"] == genParam {
			continue
		}
		request["fn"] = "factoryRuntime"
		run := fmt.Sprintf("\t\tfunc() error { %s; return nil },\n", code)
		switch request["method"] {
		case "AttachTo", "AttachWith":
			// The framework makes their model calls when Create runs.
			code += ".Create(ctx)"
			run = fmt.Sprintf("\t\tfunc() error { _, err := %s; return err },\n", code)
		}
		w.codes, w.runs, w.requests = append(w.codes, code), append(w.runs, run), append(w.requests, request)
	}

	return w
}

// compareRuntime holds what a call did on the framework, g, to the Lean model.
// It gives the branches of the model that the call went through, and how the two
// differ, or "".
func compareRuntime(t *testing.T, model *leanmodel.Model, formats map[string]string, request map[string]any, g runtimeOutcome) (branches []string, wrong string) {
	t.Helper()
	var lean leanRuntime
	model.Ask(t, request, &lean)
	switch {
	case lean.Tailed:
		want, wantErr, kind := tailPanic(formats, request)
		// Past joinOf, Attach writes the join table, which the
		// worlds don't create, so its error is the database's.
		// It must not be requireID's, which the other branch
		// predicts.
		if kind == "Attach return" {
			m := request["models"].([]map[string]any)[request["m"].(int)]
			if notErr := fmt.Sprintf(formats["requireID"], request["method"], m["name"]); g.Err != notErr {
				wantErr = g.Err
			}
		}
		if g.Panic != want || g.Err != wantErr {
			wrong = fmt.Sprintf("the Lean model reaches the tail, where the framework's %s gives the panic %q and the error %q, but the framework %q (error %q)", kind, want, wantErr, g.Panic, g.Err)
		}
		branches = []string{"tailed", "tail " + kind}
	case lean.Outcome == "panic":
		if g.Panic != "model: "+lean.Message {
			wrong = fmt.Sprintf("the Lean model panics with %q, but the framework %q (error %q)", lean.Message, g.Panic, g.Err)
		}
		branches = []string{lean.Msg}
	case lean.Outcome == "other":
		want, branch, err := otherPanic(formats, request, lean.Why, lean.T)
		switch {
		case err != nil:
			wrong = err.Error()
		case g.Panic != want:
			wrong = fmt.Sprintf("the Lean model panics at %s, in the framework's words %q, but the framework %q (error %q)", lean.Why, want, g.Panic, g.Err)
		}
		branches = []string{"other " + branch}
	case lean.Outcome == "ok":
		if g.Panic != "" {
			wrong = fmt.Sprintf("the Lean model returns, but the framework panics with %q", g.Panic)
		}
		branches = []string{"ok"}
	default:
		wrong = fmt.Sprintf("the Lean model's outcome is %q, not ok, panic, or other", lean.Outcome)
	}

	return branches, wrong
}

// runtimeFormats returns the framework's format of each panic that
// otherPanic and tailPanic render, read from its source by
// frameworkPanics. It checks the expressions each passes, in order, which
// the oracle supplies the values of.
func runtimeFormats(t *testing.T) map[string]string {
	t.Helper()
	model := framework.Model(t).Syntax
	formats := map[string]string{}
	for _, f := range []struct {
		name  string
		files []*ast.File
		fn    string
		panic int
		exprs []string
	}{
		{"unread", model, "relationsOf", 1, []string{"t.Name()", "f.Name", "opt", "kind", `strings.Join(tagOptions[r.kind], ", ")`}},
		{"keyField", model, "schema.keyField", 0, []string{"r.name", "s.name", "column", "s.name"}},
		{"noRelationNone", model, "schema.relation", 0, []string{"s.name", "name"}},
		{"noRelation", model, "schema.relation", 1, []string{"s.name", "name", `strings.Join(names, ", ")`}},
		{"inverseKind", model, "relation.checkInverse", 0, []string{"parent.name", "r.name", "related.name", "r.morph", "inverse.kind"}},
		{"inverseType", model, "relation.checkInverse", 1, []string{"parent.name", "r.name", "related.name", "r.morph", "inverse.related", "parent.model"}},
	} {
		panics := frameworkPanics(t, f.files, f.fn)
		if f.panic >= len(panics) {
			t.Fatalf("the framework's %s has %d panics, not %d", f.fn, len(panics), f.panic+1)
		}
		if got := panics[f.panic][1:]; !slices.Equal(got, f.exprs) {
			t.Fatalf("the framework's %s passes %q, not %q", f.fn, got, f.exprs)
		}
		formats[f.name] = panics[f.panic][0]
	}
	errs := frameworkErrors(t, model, "schema.requireID")
	if got := errs[0][1:]; len(errs) != 1 || !slices.Equal(got, []string{"operation", "s.name"}) {
		t.Fatalf("the framework's schema.requireID returns %q, not one error of operation and s.name", errs)
	}
	formats["requireID"] = errs[0][0]

	return formats
}

// findRel returns the last relationship of model called name, as
// schema.relation finds it, or nil.
func findRel(model map[string]any, name string) map[string]any {
	rels := model["rels"].([]map[string]any)
	for _, rel := range slices.Backward(rels) {
		if rel["name"] == name {
			return rel
		}
	}

	return nil
}

func hasColumn(model map[string]any, column string) bool {
	return slices.Contains(model["columns"].([]string), column)
}

// keyField is schema.keyField's panic: model has no field for column,
// which rel reads.
func keyField(formats map[string]string, rel string, model map[string]any, column string) string {
	return fmt.Sprintf(formats["keyField"], rel, model["name"], column, model["name"])
}

// unreadPanic is schemaFor's panic on a type the Lean model reads as
// unread: relationsOf's on the tag of a runnable world's Loop
// (genLoopTag). It is false for any other type.
func unreadPanic(formats map[string]string, t map[string]any) (string, bool) {
	tag, ok := t["tag"].([]string)
	if t["schema"] != "unread" || !ok {
		return "", false
	}

	return fmt.Sprintf(formats["unread"], t["name"], tag[0], tag[1], tag[2], tag[3]), true
}

// otherPanic returns the framework's panic where the Lean model gives
// other on request, the panic of the step why names, and for unread, of
// the type t, with the branch that renders it, for the counts. relater
// (model/write.go:211-222) reads, in order, r.keys, which for morph_one
// and morph_many runs checkInverse, then the local key's keyField, then
// the foreign key's, or a morph's id and type columns'. It returns an
// error for a step no runnable world reaches: no key's Value panics, and
// the tail is the model's .ok.
func otherPanic(formats map[string]string, request map[string]any, why string, t int) (string, string, error) {
	world := request["models"].([]map[string]any)
	if why == "unread" {
		if want, ok := unreadPanic(formats, world[t]); ok {
			return want, "unread", nil
		}

		return "", "", fmt.Errorf("the Lean model's other is unread %s, but it isn't a type with a tag the framework panics on", world[t]["name"])
	}
	m, n := world[request["m"].(int)], request["n"].(string)
	rel := findRel(m, n)
	if rel == nil {
		return "", "", fmt.Errorf("the Lean model's other is %s, but %s has no relationship %q", why, m["name"], n)
	}
	target := world[rel["target"].(int)]
	morph := rel["morph"].(string)
	switch why {
	case "localKey":
		if kind := rel["kind"]; kind == "morph_one" || kind == "morph_many" {
			inverse := findRel(target, morph)
			switch {
			case inverse == nil && len(target["rels"].([]map[string]any)) == 0:
				return fmt.Sprintf(formats["noRelationNone"], target["name"], morph), "localKey noRelationNone", nil
			case inverse == nil:
				var names []string
				for _, r := range target["rels"].([]map[string]any) {
					names = append(names, r["name"].(string))
				}

				return fmt.Sprintf(formats["noRelation"], target["name"], morph, strings.Join(names, ", ")), "localKey noRelation", nil
			case inverse["kind"] != "morph_to":
				return fmt.Sprintf(formats["inverseKind"], m["name"], n, target["name"], morph, inverse["kind"]), "localKey inverseKind", nil
			case !m["owns"].(bool):
				iface := world[inverse["target"].(int)]["type"]

				return fmt.Sprintf(formats["inverseType"], m["name"], n, target["name"], morph, iface, m["type"]), "localKey inverseType", nil
			}
		}
		local := cmp.Or(rel["local"].(string), "id")
		if !hasColumn(m, local) {
			return keyField(formats, n, m, local), "localKey keyField", nil
		}

		return "", "", fmt.Errorf("the Lean model says relater can't read the local key, but %s has its column %s", m["name"], local)
	case "foreign":
		columns, branch := []string{rel["foreign"].(string)}, "foreign plain"
		if morph != "" {
			columns, branch = []string{morph + "_id", morph + "_type"}, "foreign morph"
		}
		for _, c := range columns {
			if !hasColumn(target, c) {
				return keyField(formats, n, target, c), branch, nil
			}
		}

		return "", "", fmt.Errorf("the Lean model says relater can't read the foreign key, but %s has its columns %q", target["name"], columns)
	}

	return "", "", fmt.Errorf("the Lean model's other is %s, which no runnable world reaches", why)
}

// tailPanic returns what the framework does on a call that reaches the
// tail: its panic, "" for a return, the error the call returns, "" for
// none, and the oracle's branch that predicts them, for the counts. The rest are panics
// that the analyzer leaves to the framework, the scoped silence of P20 in
// proof/INVARIANTS.md:
//
//   - For: Associated reads the parent's key (model/associate.go:67-79):
//     a belongs_to relationship's model, which panics with its Problem or
//     on an unread type's tag, then the key's keyField, or a morph_to
//     relationship's type and key columns. Then For returns: its parent is
//     a factory, whose ID it doesn't read.
//   - HasWith: AttachWith on a new(M) returns requireID's error.
//   - Attach and AttachWith, at Create: joinOf runs requireID on the M
//     that Create inserted (model/attach.go:585), then reads the
//     relationship's model (:455), which panics with its Problem or on its
//     tag. What follows returns its errors. Create leaves a zero key out of
//     the insert (model/write.go:262-263), and generates one only for the
//     standard library's uuid.UUID or a string tagged db:",uuid" or
//     db:",ulid" (model/model.go:324-364). The worlds' uuid.UUID is
//     github.com/google/uuid's. So only an int64 or *int64 key, which
//     SQLite fills in as an INTEGER PRIMARY KEY, is set once Create scans
//     the row back. Any other key is the table's default, NULL or the
//     empty string, which scans back as zero, and requireID returns its
//     error before the model is read (genTables).
func tailPanic(formats map[string]string, request map[string]any) (string, string, string) {
	world := request["models"].([]map[string]any)
	m, n := world[request["m"].(int)], request["n"].(string)
	rel := findRel(m, n)
	target := world[rel["target"].(int)]
	// targetPanic is schemaFor's panic on the relationship's model, and
	// whether it is a Problem or an unread type's, or "" for neither.
	targetPanic := func() (string, string) {
		if target["schema"] == "problem" {
			return "model: " + target["problem"].(string), "problem"
		}
		if want, ok := unreadPanic(formats, target); ok {
			return want, "unread"
		}

		return "", ""
	}
	switch request["method"] {
	case "For":
		kind := rel["kind"].(string)
		columns := []string{n + "_type", n + "_id"}
		if kind == "belongs_to" {
			if want, branch := targetPanic(); branch != "" {
				return want, "", "For " + branch
			}
			columns = []string{n + "_id"}
		}
		for _, c := range columns {
			if !hasColumn(m, c) {
				return keyField(formats, n, m, c), "", "For keyField " + kind
			}
		}

		return "", "", "For return"
	case "HasWith":
		return "", "", "HasWith requireID"
	}
	if key := m["key"]; key != "int64" && key != "*int64" {
		return "", fmt.Sprintf(formats["requireID"], request["method"], m["name"]), "Attach requireID"
	}
	if want, branch := targetPanic(); branch != "" {
		return want, "", "Attach " + branch
	}

	return "", "", "Attach return"
}
