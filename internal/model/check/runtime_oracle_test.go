//go:build factoryoracle

package check

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/mpyw/laravel-go-lint/internal/leanmodel"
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

// runtimeWorlds is the number of worlds of each seed.
const runtimeWorlds = 10

// runtimeMain runs each world's calls, each under recover, on an
// in-memory SQLite database with a table for each of its models, and
// prints what each did.
const runtimeMain = `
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
	Tailed  bool   `json:"tailed"`
}

// TestLeanRuntimeAgreesWithTheFramework generates worlds and factory
// calls as TestFactoryAgreesWithLean does, runs each call on the
// framework, and compares what it does with Factory.runtime:
//
//   - a panic of the model must be the framework's, in the same words,
//   - "other", a panic in words the analyzer doesn't give, must be a
//     panic,
//   - "ok" must be no panic.
//
// Where Factory.reachesTail holds, every check the model ports passed,
// and the model leaves what follows to the tail (Factory.reachesTail_ok),
// so those calls are only counted. Elsewhere the model's answer is the
// same whatever the tail (Factory.not_reachesTail), so the comparison is
// exact. Calls on the type parameter P are left out: the program can't
// run them.
func TestLeanRuntimeAgreesWithTheFramework(t *testing.T) {
	root, err := filepath.Abs("../../..")
	if err != nil {
		t.Fatal(err)
	}
	seeds := uint64(10)
	if n, err := strconv.ParseUint(os.Getenv("LGL_ORACLE_SEEDS"), 10, 64); err == nil {
		seeds = n
	}
	counts := map[string]int{}
	for seed := range seeds {
		r := rand.New(rand.NewPCG(seed, 15))
		dir := t.TempDir()
		for _, f := range []string{"go.mod", "go.sum"} {
			b, err := os.ReadFile(filepath.Join(root, "testdata", f))
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, f), b, 0o600); err != nil {
				t.Fatal(err)
			}
		}
		var codes []string
		var requests []map[string]any
		var sources strings.Builder
		var main strings.Builder
		main.WriteString("package main\n\nimport (\n\t\"context\"\n\t\"encoding/json\"\n\t\"fmt\"\n\t\"os\"\n\n\t\"go.laravel.com/db\"\n\t\"go.laravel.com/db/sqlite\"\n\n")
		var list strings.Builder
		for i := range runtimeWorlds {
			pkg := fmt.Sprintf("w%d", i)
			src, models := genWorld(r, pkg, true)
			var body strings.Builder
			body.WriteString(src)
			body.WriteString("func Calls(ctx context.Context) []func() error {\n\treturn []func() error{\n")
			for n := 0; n < genCalls; {
				code, request := genCall(r, models)
				if request["m"] == genParam || request["r"] == genParam {
					continue
				}
				n++
				request["fn"] = "factoryRuntime"
				switch request["method"] {
				case "Attach", "AttachWith":
					// The framework makes them when Create runs.
					code += ".Create(ctx)"
					fmt.Fprintf(&body, "\t\tfunc() error { _, err := %s; return err },\n", code)
				default:
					fmt.Fprintf(&body, "\t\tfunc() error { %s; return nil },\n", code)
				}
				codes = append(codes, pkg+": "+code)
				requests = append(requests, request)
			}
			body.WriteString("\t}\n}\n")
			if err := os.MkdirAll(filepath.Join(dir, pkg), 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, pkg, pkg+".go"), []byte(body.String()), 0o600); err != nil {
				t.Fatal(err)
			}
			sources.WriteString(body.String())
			fmt.Fprintf(&main, "\t\"example.com/app/%s\"\n", pkg)
			fmt.Fprintf(&list, "\t{%s.Tables, %s.Calls},\n", pkg, pkg)
		}
		main.WriteString(")\n")
		main.WriteString(runtimeMain)
		main.WriteString("\nvar worlds = []world{\n" + list.String() + "}\n")
		if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte(main.String()), 0o600); err != nil {
			t.Fatal(err)
		}

		cmd := exec.Command("go", "run", ".")
		cmd.Dir, cmd.Env = dir, append(os.Environ(), "GOFLAGS=-mod=mod", "GOPROXY=off")
		cmd.Stderr = os.Stderr
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("seed %d: the generated program failed: %v\n%s", seed, err, sources.String())
		}
		var worlds [][]runtimeOutcome
		if err := json.Unmarshal(out, &worlds); err != nil {
			t.Fatal(err)
		}
		var got []runtimeOutcome
		for _, w := range worlds {
			got = append(got, w...)
		}
		if len(got) != len(requests) {
			t.Fatalf("seed %d: the program ran %d of %d calls", seed, len(got), len(requests))
		}

		for i, answer := range leanmodel.Ask(t, requests) {
			var lean leanRuntime
			if err := json.Unmarshal(answer, &lean); err != nil {
				t.Fatal(err)
			}
			g := got[i]
			at := fmt.Sprintf("seed %d %s", seed, codes[i])
			switch {
			case lean.Tailed:
				counts["tailed"]++
				continue
			case lean.Outcome == "panic":
				if g.Panic != "model: "+lean.Message {
					t.Errorf("%s: the Lean model panics with %q, but the framework %q (error %q)", at, lean.Message, g.Panic, g.Err)
				}
				counts[lean.Msg]++
			case lean.Outcome == "other":
				if g.Panic == "" {
					t.Errorf("%s: the Lean model panics in words the analyzer doesn't give, but the framework doesn't panic (error %q)", at, g.Err)
				}
				counts["other"]++
			default:
				if g.Panic != "" {
					t.Errorf("%s: the Lean model returns, but the framework panics with %q", at, g.Panic)
				}
				counts["ok"]++
			}
		}
		if t.Failed() {
			t.Logf("seed %d source:\n%s", seed, sources.String())
			return
		}
	}
	t.Logf("outcomes: %v", counts)
	// A generator that drifts so that some outcome never happens, or every
	// call reaches the tail, would pass while comparing too little.
	for _, k := range []string{
		"ok", "other", "problem", "takesModel", "takesModel Create", "noRelation", "notParent",
		"relateParent", "through", "wrongModel", "notJoined",
	} {
		if counts[k] == 0 {
			t.Errorf("no generated call has the outcome %s: %v", k, counts)
		}
	}
	exact := 0
	for k, n := range counts {
		if k != "tailed" {
			exact += n
		}
	}
	if exact < counts["tailed"] {
		t.Errorf("more calls reach the tail than are compared exactly: %v", counts)
	}
}
