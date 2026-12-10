package modelrelation_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/mpyw/laravel-go-lint/modelrelation"
)

func TestAnalyzer(t *testing.T) {
	dir, err := filepath.Abs("../testdata")
	if err != nil {
		t.Fatal(err)
	}
	analysistest.Run(t, dir, modelrelation.Analyzer, "example.com/app/model/relation", "example.com/app/factory/relation")
}

// TestSuggestedFixes applies the fixes to fix/relation and compares the
// result with fix.go.golden.
func TestSuggestedFixes(t *testing.T) {
	dir, err := filepath.Abs("../testdata")
	if err != nil {
		t.Fatal(err)
	}
	analysistest.RunWithSuggestedFixes(t, dir, modelrelation.Analyzer, "example.com/app/model/fix/relation")
}
