//go:build scheduleoracle

// The oracle holds the Lean model of the scheduler that chain.go reports
// on to the framework, in chain.go's words, so it joins its namespace.
//
//declscope:namespace chain

package chain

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
	"time"

	"github.com/mpyw/laravel-go-lint/internal/leanmodel"
)

// The runtime oracle runs generated chains on the framework and holds
// what Schedule.Check says of each to the Lean model's port of it,
// Schedule.runtime. TestScheduleAgreesWithLean holds the analyzer to
// Analyze.analyze on the same generator, so Analyze.sound and
// Analyze.complete are tested against Go on both sides.
//
// It runs the framework, so it builds with the scheduleoracle tag, needs
// go.laravel.com in the module cache, and needs LGL_LEAN_MODEL, as the
// leanmodel tests do.

// runtimeChains is the number of chains of each seed: enough that the 3
// seeds controls.sh runs reach every floor.
const runtimeChains = 500

const runtimeMain = `package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"go.laravel.com/schedule"

	"example.com/app/w0"
)

type outcome struct {
	Err   string ` + "`json:\"err\"`" + `
	Panic string ` + "`json:\"panic\"`" + `
}

func run(chain func(context.Context, *schedule.Schedule)) (got outcome) {
	defer func() {
		if r := recover(); r != nil {
			got.Panic = fmt.Sprint(r)
		}
	}()
	s := schedule.New(schedule.Config{Commands: commands})
	chain(context.Background(), s)
	if err := s.Check(); err != nil {
		got.Err = err.Error()
	}

	return got
}

func main() {
	var out []outcome
	for _, chain := range w0.Chains() {
		out = append(out, run(chain))
	}
	_ = json.NewEncoder(os.Stdout).Encode(out)
}
`

// leanRuntime is the Lean model's answer to a scheduleRuntime request.
type leanRuntime struct {
	Outcome string          `json:"outcome"`
	Name    string          `json:"name"`
	Problem leanProblem     `json:"problem"`
	Why     string          `json:"why"`
	Arg     json.RawMessage `json:"arg"`
}

// TestLeanRuntimeAgreesWithTheFramework generates chains whose arguments
// are all constants, runs each on a new schedule that registers
// genCommands, and compares what Schedule.Check says with
// Schedule.runtime, message for message:
//
//   - ours must be the framework's error, "schedule: the task %s: %s"
//     with the problem in its words: a cron field's or a time's, or one
//     of the task's own, rendered from the framework's format of the
//     check the model names (runtimeFormats),
//   - other must be its error with the registry's problem,
//   - panic must be the runtime error of a negative shift,
//   - ok must be no error.
//
// Its words come from the framework's source, not from the analyzer:
// cron.Problem.Message's formats are the framework's by
// TestScheduleMessagesAreTheFrameworks, and the task's own formats are
// read here.
func TestLeanRuntimeAgreesWithTheFramework(t *testing.T) {
	root, err := filepath.Abs("../../..")
	if err != nil {
		t.Fatal(err)
	}
	seeds := uint64(10)
	if n, err := strconv.ParseUint(os.Getenv("LGL_ORACLE_SEEDS"), 10, 64); err == nil {
		seeds = n
	}
	formats := runtimeFormats(t)
	counts := map[string]int{}
	seen := map[string]int{}
	for seed := range seeds {
		r := rand.New(rand.NewPCG(seed, 23))
		g := gen{r: r, known: true, jobPkg: "w0", seen: seen}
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
		var chains [][]string
		var requests []map[string]any
		before := 0
		for range runtimeChains {
			lines, request := g.chain()
			request["fn"] = "scheduleRuntime"
			request["commands"] = genCommands
			chains = append(chains, lines)
			requests = append(requests, request)
		}
		src := genSource("w0", chains, func(int, int) string { return "" })
		if err := os.MkdirAll(filepath.Join(dir, "w0"), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "w0", "w0.go"), []byte(src), 0o600); err != nil {
			t.Fatal(err)
		}
		main := runtimeMain + fmt.Sprintf("\nvar commands = %#v\n", genCommands)
		if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte(main), 0o600); err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command("go", "run", ".")
		cmd.Dir, cmd.Env = dir, append(os.Environ(), "GOFLAGS=-mod=mod", "GOPROXY=off")
		cmd.Stderr = os.Stderr
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("seed %d: the generated program failed: %v\n%s", seed, err, src)
		}
		var got []struct {
			Err   string `json:"err"`
			Panic string `json:"panic"`
		}
		if err := json.Unmarshal(out, &got); err != nil {
			t.Fatal(err)
		}
		if len(got) != len(requests) {
			t.Fatalf("seed %d: the program ran %d of %d chains", seed, len(got), len(requests))
		}
		for i, answer := range leanmodel.Ask(t, requests) {
			var lean leanRuntime
			if err := json.Unmarshal(answer, &lean); err != nil {
				t.Fatal(err)
			}
			at := fmt.Sprintf("seed %d chain %s", seed, strings.Join(chains[i], "."))
			wantErr, wantPanic, branch := "", "", lean.Outcome
			switch lean.Outcome {
			case "ours":
				wantErr = "schedule: " + fmt.Sprintf(taskFormat, lean.Name, oursMessage(formats, lean.Problem))
				branch = "ours " + lean.Problem.Kind
				if lean.Problem.inField() {
					branch += " " + strconv.Itoa(lean.Problem.Field)
				}
			case "other":
				var command string
				if err := json.Unmarshal(lean.Arg, &command); err != nil || lean.Why != "noCommand" {
					t.Fatalf("%s: the Lean model's other is %s %s, not noCommand and a command: %v", at, lean.Why, lean.Arg, err)
				}
				wantErr = "schedule: " + fmt.Sprintf(taskFormat, lean.Name, fmt.Sprintf(formats["noCommand"], command))
				branch = "other noCommand"
			case "panic":
				wantPanic = "runtime error: negative shift amount"
			}
			if got[i].Err != wantErr || got[i].Panic != wantPanic {
				t.Errorf("%s: the Lean model gives %s, so the error %q and the panic %q, but the framework %q and %q", at, branch, wantErr, wantPanic, got[i].Err, got[i].Panic)
			}
			counts[branch]++
			if branch == "ours output" && outputAndQueue(requests[i]) {
				before++
			}
		}
		// A function's output must come before its queue many times in
		// each seed, since one chain in a run tells check's order apart.
		if before < 10 {
			t.Errorf("seed %d: only %d generated chains have a function's output before its queue, not 10", seed, before)
		}
		if t.Failed() {
			t.Logf("seed %d source:\n%s", seed, src)
			return
		}
	}
	t.Logf("outcomes: %v", counts)
	// Each outcome the model gives, each problem in each field it can be
	// in, each of the task's own problems, and the registry's must happen,
	// or the comparison covers less than it claims.
	for _, k := range []string{"ok", "panic", "ours fields", "ours time",
		"ours step 0", "ours step 1", "ours step 2", "ours step 3", "ours step 4",
		"ours value 0", "ours value 1", "ours value 2", "ours value 3", "ours value 4",
		"ours backward 0", "ours backward 1", "ours backward 2", "ours backward 3", "ours backward 4",
		"ours overlap", "ours line", "ours emptyLine", "ours needsName", "ours output",
		"ours queue", "ours scheduler", "other noCommand"} {
		if counts[k] == 0 {
			t.Errorf("no generated chain has the outcome %s: %v", k, counts)
		}
	}
	for _, k := range genFloors() {
		if seen[k] == 0 {
			t.Errorf("no generated chain has the shape %s: %v", k, seen)
		}
	}
}

// oursMessage is the framework's words for the Lean model's problem: a
// cron field's or a time's from cron.Problem.Message, and the task's own
// from the framework's formats.
func oursMessage(formats map[string]string, p leanProblem) string {
	switch p.Kind {
	case "overlap":
		return fmt.Sprintf(formats["overlap"], time.Duration(p.D))
	case "line":
		return fmt.Sprintf(formats["line"], p.Text, formats["unmatched"])
	case "emptyLine", "needsName", "output", "queue", "scheduler":
		return formats[p.Kind]
	}

	return p.cronProblem().Message()
}
