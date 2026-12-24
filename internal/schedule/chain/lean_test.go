//go:build leanmodel

// The test holds chain.go's reports to the Lean model, so it joins its
// namespace.
//
//declscope:namespace chain

package chain

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/leanmodel"
)

var diffAnalyzer = &analysis.Analyzer{
	Name:     "schedulediff",
	Doc:      "the schedule analyzer's checks",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		Run(pass)
		return nil, nil
	},
}

// TestScheduleAgreesWithLean holds the analyzer's reports on generated
// chains to the Lean model's, Analyze.analyze: the same calls report,
// at the same call, with the same task name and problem. It type-checks
// the framework, and runs none of it.
func TestScheduleAgreesWithLean(t *testing.T) {
	const packages, chains = 60, 50
	r := rand.New(rand.NewPCG(21, 22))
	dir := t.TempDir()
	for _, f := range []string{"go.mod", "go.sum"} {
		b, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", f))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, f), b, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	var sources [][][]string
	var requests []map[string]any
	seen := map[string]int{}
	for i := range packages {
		g := gen{r: r, jobPkg: fmt.Sprintf("w%d", i), seen: seen}
		var pkg [][]string
		for range chains {
			lines, request := g.chain()
			request["fn"] = "scheduleAnalyze"
			pkg = append(pkg, lines)
			requests = append(requests, request)
		}
		sources = append(sources, pkg)
	}
	answers := leanmodel.Ask(t, requests)
	counts := map[string]int{}
	var patterns []string
	for i, pkg := range sources {
		name := fmt.Sprintf("w%d", i)
		src := genSource(name, pkg, func(c, call int) string {
			var report *struct {
				Call    int         `json:"call"`
				Name    string      `json:"name"`
				Problem leanProblem `json:"problem"`
			}
			if err := json.Unmarshal(answers[i*chains+c], &report); err != nil {
				t.Fatal(err)
			}
			if call == 0 {
				switch {
				case report == nil:
					counts["silent"]++
				case !report.Problem.inField():
					counts[report.Problem.Kind]++
				default:
					counts[fmt.Sprintf("%s %d", report.Problem.Kind, report.Problem.Field)]++
				}
				if report != nil && report.Call > 1 {
					counts["later call"]++
				}
			}
			if report == nil || report.Call != call {
				return ""
			}
			msg := fmt.Sprintf(taskFormat, report.Name, report.Problem.problem().message())

			// The model has no hints, which follow the framework's words.
			return " // want " + strconv.Quote("^"+regexp.QuoteMeta(msg)+`( \(.+\))?$`)
		})
		if err := os.MkdirAll(filepath.Join(dir, name), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name, name+".go"), []byte(src), 0o600); err != nil {
			t.Fatal(err)
		}
		patterns = append(patterns, "example.com/app/"+name)
	}
	for _, result := range analysistest.Run(t, dir, diffAnalyzer, patterns...) {
		for _, err := range result.Pass.TypeErrors {
			t.Errorf("%s: %v", result.Pass.Pkg.Path(), err)
		}
	}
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
