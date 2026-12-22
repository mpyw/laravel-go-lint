//go:build scheduleoracle

// The oracle holds the Lean model of the ticks that tick.go reports on to
// the framework, in tick.go's words, so it joins its namespace.
//
//declscope:namespace tick

package tick

import (
	"encoding/json"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"testing"
)

const runtimeMain = `package main

import (
	"encoding/json"
	"log/slog"
	"os"
	"strings"

	"go.laravel.com"
	"go.laravel.com/config"

	"example.com/app/w0"
)

func main() {
	out := [][]string{}
	for _, options := range w0.Cases {
		o := options()
		o.Config, o.Logger = config.Default(), slog.New(slog.DiscardHandler)
		app, err := laravel.New(o)
		errs := []string{}
		if err == nil {
			_ = app.Close()
		} else {
			for line := range strings.SplitSeq(err.Error(), "\n") {
				if tick, ok := strings.CutPrefix(line, "laravel: the tick "); ok {
					errs = append(errs, "the tick "+tick)
				}
			}
		}
		out = append(out, errs)
	}
	_ = json.NewEncoder(os.Stdout).Encode(out)
}
`

// TestLeanTicksAgreeWithTheFramework builds an application of each
// generated list, whose values are all known, and holds the errors that
// laravel.New gives its ticks to the Lean model's port of checkTicks,
// Tick.runtime, message for message and in order. TestTicksAgreeWithLean
// holds the analyzer to Tick.analyze on the same generator, so Tick.sound
// and Tick.complete are tested against Go on both sides.
//
// It runs the framework, so it builds with the scheduleoracle tag, needs
// go.laravel.com in the module cache, and needs LGL_LEAN_MODEL, as the
// leanmodel tests do.
func TestLeanTicksAgreeWithTheFramework(t *testing.T) {
	seeds := uint64(5)
	if n, err := strconv.ParseUint(os.Getenv("LGL_ORACLE_SEEDS"), 10, 64); err == nil {
		seeds = n
	}
	var all [][]*leanError
	for seed := range seeds {
		lists, requests := gen{r: rand.New(rand.NewPCG(seed, 33)), known: true}.lists(300, "ticksRuntime")
		dir := t.TempDir()
		writeModule(t, dir, "w0", lists, func(int, int) string { return "" })
		if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte(runtimeMain), 0o600); err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command("go", "run", ".")
		cmd.Dir, cmd.Env = dir, append(os.Environ(), "GOFLAGS=-mod=mod", "GOPROXY=off")
		cmd.Stderr = os.Stderr
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("seed %d: the generated program failed: %v", seed, err)
		}
		var got [][]string
		if err := json.Unmarshal(out, &got); err != nil {
			t.Fatal(err)
		}
		if len(got) != len(lists) {
			t.Fatalf("seed %d: the program ran %d of %d lists", seed, len(got), len(lists))
		}
		answers := askLean(t, requests)
		for i, errs := range answers {
			want := []string{}
			for _, e := range errs {
				if e != nil {
					want = append(want, e.message())
				}
			}
			if !slices.Equal(got[i], want) {
				t.Errorf("seed %d: laravel.New rejects the ticks\n%q\nwith\n%q\nbut the Lean model with\n%q", seed, lists[i], got[i], want)
			}
		}
		all = append(all, answers...)
	}
	requireEveryOutcome(t, all)
}
