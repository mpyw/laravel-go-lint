//go:build scheduleoracle

// The oracle holds the Lean model of the ticks that tick.go reports on to
// the framework, in tick.go's words, so it joins its namespace.
//
//declscope:namespace tick

package tick

import (
	"os"
	"slices"
	"strconv"
	"testing"

	"github.com/mpyw/laravel-go-lint/internal/generated"
	"github.com/mpyw/laravel-go-lint/internal/leanmodel"
	"github.com/mpyw/laravel-go-lint/internal/random"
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
	seeds := 5
	if n, err := strconv.Atoi(os.Getenv("LGL_ORACLE_SEEDS")); err == nil {
		seeds = n
	}
	model := leanmodel.Start(t)
	var all []*leanError
	lists := func(r random.Rand) genList { return gen{r, true}.list() }
	random.Batch(t, seeds, 300, lists, func(lists []genList, fail random.Fail) {
		var got [][]string
		generated.Run(t, map[string]string{"main.go": runtimeMain, "w0/w0.go": genSource(lists...)}, &got)
		if len(got) != len(lists) {
			t.Fatalf("the program ran %d of %d lists", len(got), len(lists))
		}
		for i, l := range lists {
			var lean []*leanError
			model.Ask(t, map[string]any{"fn": "ticksRuntime", "ticks": l.ticks}, &lean)
			want := []string{}
			for _, e := range lean {
				if e != nil {
					want = append(want, e.message())
				}
			}
			if !slices.Equal(got[i], want) {
				fail(i, "laravel.New rejects the ticks\n%q\nwith\n%q\nbut the Lean model with\n%q", l.lines, got[i], want)
			}
			all = append(all, lean...)
		}
	})
	requireEveryOutcome(t, all)
}
