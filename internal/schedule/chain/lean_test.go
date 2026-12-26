//go:build leanmodel

// The test holds chain.go's reports to the Lean model, so it joins its
// namespace.
//
//declscope:namespace chain

package chain

import (
	"fmt"
	"go/ast"
	"go/types"
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"pgregory.net/rapid"

	"github.com/mpyw/laravel-go-lint/internal/generated"
	"github.com/mpyw/laravel-go-lint/internal/leanmodel"
	"github.com/mpyw/laravel-go-lint/internal/random"
	"github.com/mpyw/laravel-go-lint/internal/schedule/boot"
)

var diffAnalyzer = &analysis.Analyzer{
	Name:     "schedulediff",
	Doc:      "the schedule analyzer's reports of tasks that Check rejects",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		boot.Calls(pass, scheduleParam, func(s *types.Var, call *ast.CallExpr) {
			if calls, st, ok := taskOf(pass, s, call); ok {
				refused(pass, calls, st)
			}
		})
		return nil, nil
	},
}

// TestScheduleAgreesWithLean holds the analyzer's reports of rejected tasks on generated
// chains to the Lean model's, Analyze.analyze: the same calls report,
// at the same call, with the same task name and problem. It type-checks
// the framework, and runs none of it.
func TestScheduleAgreesWithLean(t *testing.T) {
	model := leanmodel.Start(t)
	imports := generated.Load(t, "context", "time", "go.laravel.com/schedule")
	seen, counts := map[string]int{}, map[string]int{}
	chains := rapid.Custom(func(t *rapid.T) genChain { return gen{random.From(t), false, seen}.chain() })
	random.Check(t, 3000, func(t *rapid.T) {
		c := chains.Draw(t, "chain")
		var report *struct {
			Call    int         `json:"call"`
			Name    string      `json:"name"`
			Problem leanProblem `json:"problem"`
		}
		model.Ask(t, map[string]any{"fn": "scheduleAnalyze", "ctor": c.ctor, "methods": c.methods}, &report)
		reports := generated.Reports(t, diffAnalyzer, imports.Check(t, "example.com/app/w0", genSource(c)))
		if report == nil {
			counts["silent"]++
			if len(reports) > 0 {
				t.Errorf("the analyzer reports %v, but the Lean model nothing", reports)
			}

			return
		}
		want := fmt.Sprintf(taskFormat, report.Name, report.Problem.problem().message())
		got := reports[report.Call+1]
		// The model has no hints, which follow the framework's words.
		if len(reports) != 1 || len(got) != 1 || got[0] != want && !strings.HasPrefix(got[0], want+" (") {
			t.Errorf("the analyzer reports %v, but the Lean model %q on line %d", reports, want, report.Call+1)
		}
		kind := report.Problem.Kind
		if report.Problem.inField() {
			kind = fmt.Sprintf("%s %d", kind, report.Problem.Field)
		}
		counts[kind]++
		if report.Call > 1 {
			counts["later call"]++
		}
	})
	t.Logf("reports: %v", counts)
	// A generator that drifts so that a problem is never reported would
	// pass while comparing too little: each kind in each field it can be
	// in, and each of the task's own, must be reported, and more silences
	// than none.
	for _, k := range []string{"silent", "fields", "time", "later call",
		"overlap", "line", "emptyLine", "needsName", "output", "queue", "scheduler",
		"step 0", "step 1", "step 2", "step 3", "step 4",
		"value 0", "value 1", "value 2", "value 3", "value 4",
		"backward 0", "backward 1", "backward 2", "backward 3", "backward 4"} {
		if counts[k] == 0 {
			t.Errorf("no generated chain has the report %s: %v", k, counts)
		}
	}
	// So too each rare shape of the generator's.
	for _, k := range genFloors() {
		if seen[k] == 0 {
			t.Errorf("no generated chain has the shape %s: %v", k, seen)
		}
	}
}
