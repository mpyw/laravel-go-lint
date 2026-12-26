package backgroundctx_test

import (
	"path/filepath"
	"slices"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/mpyw/laravel-go-lint/backgroundctx"
	"github.com/mpyw/laravel-go-lint/dbtransaction"
)

// TestOneMistakeHasOneReport runs dbtransaction too. backgroundctx leaves some uses
// of a context to it, so an upgrade of txbypass that drops one of those reports, or
// adds one beside a report of backgroundctx, fails here. The package outlived has the
// reports of backgroundctx only.
func TestOneMistakeHasOneReport(t *testing.T) {
	both := &analysis.Analyzer{
		Name:      "both",
		Doc:       "run backgroundctx and dbtransaction",
		Requires:  slices.Concat(backgroundctx.Analyzer.Requires, dbtransaction.Analyzer.Requires),
		FactTypes: dbtransaction.Analyzer.FactTypes,
		Run: func(pass *analysis.Pass) (any, error) {
			if _, err := backgroundctx.Analyzer.Run(pass); err != nil {
				return nil, err
			}

			return dbtransaction.Analyzer.Run(pass)
		},
	}
	analysistest.Run(t, testdata(t), both, "example.com/app/app/background", "example.com/app/app/outlived", "example.com/app/app/outlived/aliasedwork", "example.com/app/app/streamed")
}

func testdata(t *testing.T) string {
	t.Helper()
	dir, err := filepath.Abs("../testdata")
	if err != nil {
		t.Fatal(err)
	}

	return dir
}
