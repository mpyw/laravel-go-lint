package dbquery_test

import (
	"fmt"
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/mpyw/laravel-go-lint/dbquery"
	"github.com/mpyw/laravel-go-lint/modelcolumn"
	"github.com/mpyw/laravel-go-lint/modelrelation"
)

const (
	operators    = "example.com/app/database/operator"
	lists        = "example.com/app/database/list"
	embeddings   = "example.com/app/database/embedding"
	destinations = "example.com/app/database/destination"
	writes       = "example.com/app/database/write"
	rowsets      = "example.com/app/database/rows"
	bounds       = "example.com/app/database/bound"
	cursors      = "example.com/app/database/cursor"
	iterations   = "example.com/app/database/iterated"
	pagings      = "example.com/app/database/paged"
	upserts      = "example.com/app/database/upserted"
	locks        = "example.com/app/database/aliasedlock"
)

func TestAnalyzer(t *testing.T) {
	analysistest.Run(t, testdata(t), dbquery.Analyzer, operators, lists, embeddings, destinations, writes, rowsets, bounds, cursors, iterations, pagings, upserts, locks)
}

// unheld takes the mismatches of another analyzer's reports with the want
// comments, which are dbquery's.
type unheld struct{}

func (unheld) Errorf(string, ...any) {}

// TestNoCallGetsTwoReports holds that dbquery is silent on each call of
// model.Builder that modelcolumn or modelrelation reports, since the
// framework panics there before it reaches the operator, the list, or the embedding.
// Each call of the fixtures is on lines of its own.
func TestNoCallGetsTwoReports(t *testing.T) {
	dir := testdata(t)
	reports := func(a *analysis.Analyzer) map[string]string {
		out := map[string]string{}
		for _, r := range analysistest.Run(unheld{}, dir, a, operators, lists, embeddings, writes, "example.com/app/model/column", "example.com/app/model/relation") {
			for _, d := range r.Action.Diagnostics {
				pos := r.Action.Package.Fset.Position(d.Pos)
				out[fmt.Sprintf("%s:%d", pos.Filename, pos.Line)] = d.Message
			}
		}
		if len(out) == 0 {
			t.Errorf("%s reports nothing in the fixtures", a.Name)
		}

		return out
	}
	mine := reports(dbquery.Analyzer)
	for _, a := range []*analysis.Analyzer{modelcolumn.Analyzer, modelrelation.Analyzer} {
		for at, message := range reports(a) {
			if refused, ok := mine[at]; ok {
				t.Errorf("%s: dbquery reports %q, and %s %q", at, refused, a.Name, message)
			}
		}
	}
}

func testdata(t *testing.T) string {
	t.Helper()
	dir, err := filepath.Abs("../testdata")
	if err != nil {
		t.Fatal(err)
	}

	return dir
}
