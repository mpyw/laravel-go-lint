//go:build scheduleoracle

package chain

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/mpyw/laravel-go-lint/internal/framework"
	"github.com/mpyw/laravel-go-lint/internal/leanmodel"
	"github.com/mpyw/laravel-go-lint/internal/schedule/cron"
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
//     with the problem in its words,
//   - other must be its error with the other problem, rendered from the
//     framework's format of the step the model names (runtimeFormats),
//   - panic must be the runtime error of a negative shift,
//   - ok must be no error.
//
// Its words come from the framework's source, not from the analyzer:
// cron.Problem.Message's formats are the framework's by
// TestScheduleMessagesAreTheFrameworks, and the other formats are read
// here.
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
				p := lean.Problem.problem()
				wantErr = "schedule: " + fmt.Sprintf(taskFormat, lean.Name, p.Message())
				branch = "ours " + lean.Problem.Kind
				if p.Kind != cron.Fields && p.Kind != cron.Time {
					branch += " " + strconv.Itoa(p.Field)
				}
			case "other":
				msg, err := otherMessage(formats, lean)
				if err != nil {
					t.Fatalf("%s: %v", at, err)
				}
				wantErr = "schedule: " + fmt.Sprintf(taskFormat, lean.Name, msg)
				branch = "other " + lean.Why
			case "panic":
				wantPanic = "runtime error: negative shift amount"
			}
			if got[i].Err != wantErr || got[i].Panic != wantPanic {
				t.Errorf("%s: the Lean model gives %s, so the error %q and the panic %q, but the framework %q and %q", at, branch, wantErr, wantPanic, got[i].Err, got[i].Panic)
			}
			counts[branch]++
			if branch == "other output" && outputAndQueue(requests[i]) {
				counts["other output before queue"]++
			}
		}
		if t.Failed() {
			t.Logf("seed %d source:\n%s", seed, src)
			return
		}
	}
	t.Logf("outcomes: %v", counts)
	// Each outcome the model gives, each problem in each field it can be
	// in, and each other step must happen, or the comparison covers less
	// than it claims. A function's output must come before its queue many
	// times, since one chain in a run tells check's order apart.
	for _, k := range []string{"ok", "panic", "ours fields", "ours time",
		"ours step 0", "ours step 1", "ours step 2", "ours step 3", "ours step 4",
		"ours value 0", "ours value 1", "ours value 2", "ours value 3", "ours value 4",
		"ours backward 0", "ours backward 1", "ours backward 2", "ours backward 3", "ours backward 4",
		"other overlap", "other line", "other emptyLine", "other needsName", "other output",
		"other queue", "other scheduler", "other noCommand"} {
		if counts[k] == 0 {
			t.Errorf("no generated chain has the outcome %s: %v", k, counts)
		}
	}
	if n := counts["other output before queue"]; n < 10*int(seeds) {
		t.Errorf("only %d generated chains have a function's output before its queue, not %d: %v", n, 10*seeds, counts)
	}
	for _, k := range genFloors() {
		if seen[k] == 0 {
			t.Errorf("no generated chain has the shape %s: %v", k, seen)
		}
	}
}

// otherMessage is the framework's message for the Lean model's other.
func otherMessage(formats map[string]string, lean leanRuntime) (string, error) {
	var arg string
	switch lean.Why {
	case "overlap":
		var d int64
		if err := json.Unmarshal(lean.Arg, &d); err != nil {
			return "", err
		}
		return fmt.Sprintf(formats["overlap"], time.Duration(d)), nil
	case "line", "noCommand":
		if err := json.Unmarshal(lean.Arg, &arg); err != nil {
			return "", err
		}
	}
	switch lean.Why {
	case "line":
		return fmt.Sprintf(formats["line"], arg, formats["unmatched"]), nil
	case "noCommand":
		return fmt.Sprintf(formats["noCommand"], arg), nil
	case "emptyLine", "needsName", "output", "queue", "scheduler":
		return formats[lean.Why], nil
	}

	return "", fmt.Errorf("the Lean model's other is %s, which a chain of constants doesn't give", lean.Why)
}

// runtimeFormats returns the framework's words of each other problem,
// read from its source: the problems Task.check assigns, in order, the
// fails of Schedule.Command and Task.WithoutOverlappingFor, and split's
// error. It checks the expressions each passes, which otherMessage
// supplies the values of.
func runtimeFormats(t *testing.T) map[string]string {
	t.Helper()
	files := framework.Schedule(t).Syntax
	body := func(fn string) *ast.BlockStmt {
		for _, f := range files {
			for _, decl := range f.Decls {
				if fd, ok := decl.(*ast.FuncDecl); ok && funcName(fd) == fn {
					return fd.Body
				}
			}
		}
		t.Fatalf("the framework has no function %s", fn)
		return nil
	}
	lit := func(e ast.Expr) string {
		b, ok := e.(*ast.BasicLit)
		if !ok || b.Kind != token.STRING {
			t.Fatalf("%s isn't a string literal", types.ExprString(e))
		}
		s, _ := strconv.Unquote(b.Value)
		return s
	}
	// calls returns the arguments of each call to fun in fn, in order.
	calls := func(fn, fun string) [][]ast.Expr {
		var out [][]ast.Expr
		ast.Inspect(body(fn), func(n ast.Node) bool {
			if c, ok := n.(*ast.CallExpr); ok && types.ExprString(c.Fun) == fun {
				out = append(out, c.Args)
			}
			return true
		})
		return out
	}
	exprs := func(args []ast.Expr) []string {
		var out []string
		for _, a := range args {
			out = append(out, types.ExprString(a))
		}
		return out
	}
	formats := map[string]string{}
	var problems []ast.Expr
	ast.Inspect(body("Task.check"), func(n ast.Node) bool {
		if a, ok := n.(*ast.AssignStmt); ok && a.Tok == token.ASSIGN && types.ExprString(a.Lhs[0]) == "problem" {
			problems = append(problems, a.Rhs[0])
		}
		return true
	})
	// The last assigns the parse's error, which isn't an other.
	if len(problems) != 6 {
		t.Fatalf("Task.check assigns %d problems, not 6", len(problems))
	}
	for i, why := range []string{"needsName", "output", "queue", "scheduler"} {
		formats[why] = lit(problems[i])
	}
	sprintf, ok := problems[4].(*ast.CallExpr)
	if !ok || types.ExprString(sprintf.Fun) != "fmt.Sprintf" || types.ExprString(sprintf.Args[1]) != "t.command" {
		t.Fatalf("Task.check's fifth problem is %s, not fmt.Sprintf of t.command", types.ExprString(problems[4]))
	}
	formats["noCommand"] = lit(sprintf.Args[0])
	fails := calls("Schedule.Command", "task.fail")
	if len(fails) != 2 || strings.Join(exprs(fails[0][1:]), ",") != "line,err" || len(fails[1]) != 1 {
		t.Fatalf("Schedule.Command fails with %v, not a line and its error, then no argument", fails)
	}
	formats["line"], formats["emptyLine"] = lit(fails[0][0]), lit(fails[1][0])
	overlap := calls("Task.WithoutOverlappingFor", "t.fail")
	if len(overlap) != 1 || strings.Join(exprs(overlap[0][1:]), ",") != "d" {
		t.Fatalf("Task.WithoutOverlappingFor fails with %v, not d", overlap)
	}
	formats["overlap"] = lit(overlap[0][0])
	news := calls("split", "errors.New")
	if len(news) != 1 {
		t.Fatalf("split returns %d errors, not 1", len(news))
	}
	formats["unmatched"] = lit(news[0][0])

	return formats
}

// funcName is fd's name, after its receiver's type for a method.
func funcName(fd *ast.FuncDecl) string {
	if fd.Recv == nil {
		return fd.Name.Name
	}
	recv := fd.Recv.List[0].Type
	if star, ok := recv.(*ast.StarExpr); ok {
		recv = star.X
	}

	return types.ExprString(recv) + "." + fd.Name.Name
}
