package aiagent_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/mpyw/laravel-go-lint/aiagent"
)

func TestAnalyzer(t *testing.T) {
	dir, err := filepath.Abs("../testdata")
	if err != nil {
		t.Fatal(err)
	}
	analysistest.Run(t, dir, aiagent.Analyzer, "example.com/app/ai/settings", "example.com/app/ai/subagent", "example.com/app/ai/limits")
}
