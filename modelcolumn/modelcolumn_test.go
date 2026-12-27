package modelcolumn_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/mpyw/laravel-go-lint/modelcolumn"
)

func TestAnalyzer(t *testing.T) {
	dir, err := filepath.Abs("../testdata")
	if err != nil {
		t.Fatal(err)
	}
	analysistest.Run(t, dir, modelcolumn.Analyzer, "example.com/app/model/column", "example.com/app/model/column/aliasedquery", "example.com/app/factory/column", "example.com/app/auth/column", "example.com/app/model/encrypted", "example.com/app/model/qualified", "example.com/app/auth/session/...")
}

// TestSuggestedFixes applies the fixes to fix/column and compares the
// result with fix.go.golden.
func TestSuggestedFixes(t *testing.T) {
	dir, err := filepath.Abs("../testdata")
	if err != nil {
		t.Fatal(err)
	}
	analysistest.RunWithSuggestedFixes(t, dir, modelcolumn.Analyzer, "example.com/app/model/fix/column")
}
