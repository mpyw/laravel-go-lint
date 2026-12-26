//go:build scheduleoracle

// The oracle holds the Lean model of the scheduler that chain.go reports
// on to the framework, in chain.go's words, so it joins its namespace.
//
//declscope:namespace chain

package chain

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/mpyw/laravel-go-lint/internal/generated"
	"github.com/mpyw/laravel-go-lint/internal/leanmodel"
	"github.com/mpyw/laravel-go-lint/internal/random"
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

// runtimeChains is the number of chains of a batch: enough that the 3
// batches the controls run reach every floor.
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
	seeds := 10
	if n, err := strconv.Atoi(os.Getenv("LGL_ORACLE_SEEDS")); err == nil {
		seeds = n
	}
	formats := runtimeFormats(t)
	counts := map[string]int{}
	seen := map[string]int{}
	model := leanmodel.Start(t)
	chains := func(r random.Rand) genChain { return gen{r, true, seen}.chain() }
	before := 0
	random.Batch(t, seeds, runtimeChains, chains, func(chains []genChain, fail random.Fail) {
		var got []struct {
			Err   string `json:"err"`
			Panic string `json:"panic"`
		}
		generated.Run(t, map[string]string{
			"main.go":  runtimeMain + fmt.Sprintf("\nvar commands = %#v\n", genCommands),
			"w0/w0.go": genSource(chains...),
		}, &got)
		if len(got) != len(chains) {
			t.Fatalf("the program ran %d of %d chains", len(got), len(chains))
		}
		for i, c := range chains {
			var lean leanRuntime
			model.Ask(t, map[string]any{"fn": "scheduleRuntime", "commands": genCommands, "ctor": c.ctor, "methods": c.methods}, &lean)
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
					t.Fatalf("%#v: the Lean model's other is %s %s, not noCommand and a command: %v", c, lean.Why, lean.Arg, err)
				}
				wantErr = "schedule: " + fmt.Sprintf(taskFormat, lean.Name, fmt.Sprintf(formats["noCommand"], command))
				branch = "other noCommand"
			case "panic":
				wantPanic = "runtime error: negative shift amount"
			}
			if got[i].Err != wantErr || got[i].Panic != wantPanic {
				fail(i, "%#v: the Lean model gives %s, so the error %q and the panic %q, but the framework %q and %q", c, branch, wantErr, wantPanic, got[i].Err, got[i].Panic)
			}
			counts[branch]++
			if branch == "ours output" && c.outputAndQueue() {
				before++
			}
		}
	})
	// A function's output must come before its queue many times, since one
	// chain in a run tells check's order apart.
	if before < 10*seeds {
		t.Errorf("only %d generated chains have a function's output before its queue, not %d", before, 10*seeds)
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
