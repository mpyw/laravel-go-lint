//go:build leanmodel

// The test holds tick.go's reports to the Lean model, so it joins its
// namespace.
//
//declscope:namespace tick

package tick

import (
	"math/rand/v2"
	"regexp"
	"strconv"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"
	"golang.org/x/tools/go/analysis/passes/inspect"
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
	g := gen{r: rand.New(rand.NewPCG(31, 32))}
	lists, requests := g.lists(3000, "ticksAnalyze")
	want := askLean(t, requests)
	requireEveryOutcome(t, want)
	dir := t.TempDir()
	writeModule(t, dir, "w0", lists, func(i, j int) string {
		if want[i][j] == nil {
			return ""
		}

		return " // want " + strconv.Quote("^"+regexp.QuoteMeta(want[i][j].message())+"$")
	})
	for _, result := range analysistest.Run(t, dir, diffAnalyzer, "example.com/app/w0") {
		for _, err := range result.Pass.TypeErrors {
			t.Errorf("%s: %v", result.Pass.Pkg.Path(), err)
		}
	}
}
