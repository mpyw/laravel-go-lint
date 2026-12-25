//go:build leanmodel

// The test holds tick.go's reports to the Lean model, so it joins its
// namespace.
//
//declscope:namespace tick

package tick

import (
	"slices"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"pgregory.net/rapid"

	"github.com/mpyw/laravel-go-lint/internal/generated"
	"github.com/mpyw/laravel-go-lint/internal/leanmodel"
	"github.com/mpyw/laravel-go-lint/internal/random"
)

var diffAnalyzer = &analysis.Analyzer{
	Name:     "tickdiff",
	Doc:      "the schedule analyzer's check of ticks",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		Run(pass)
		return nil, nil
	},
}

// TestTicksAgreeWithLean holds the analyzer's reports on generated lists
// of ticks to the Lean model's, Tick.analyze: the same ticks, with the
// same name and problem. It type-checks the framework, and runs none of
// it.
func TestTicksAgreeWithLean(t *testing.T) {
	model := leanmodel.Start(t)
	imports := generated.Load(t, "context", "time", "go.laravel.com")
	lists := rapid.Custom(func(t *rapid.T) genList { return gen{Rand: random.From(t)}.list() })
	var all []*leanError
	random.Check(t, 3000, func(t *rapid.T) {
		l := lists.Draw(t, "list")
		var lean []*leanError
		model.Ask(t, map[string]any{"fn": "ticksAnalyze", "ticks": l.ticks}, &lean)
		reports := generated.Reports(t, diffAnalyzer, imports.Check(t, "example.com/app/w0", genSource(l)))
		if len(lean) != len(l.lines) {
			t.Fatalf("the Lean model answers for %d of %d ticks", len(lean), len(l.lines))
		}
		wrong := 0
		for j, e := range lean {
			var want []string
			if e != nil {
				wrong++
				want = []string{e.message()}
			}
			if !slices.Equal(reports[j+1], want) {
				t.Errorf("the analyzer reports %q on the tick %s, but the Lean model %q", reports[j+1], l.lines[j], want)
			}
		}
		if len(reports) != wrong {
			t.Errorf("the analyzer reports %v, on more lines than the %d of ticks that the Lean model refuses", reports, wrong)
		}
		all = append(all, lean...)
	})
	requireEveryOutcome(t, all)
}
