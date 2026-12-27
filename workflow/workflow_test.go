package workflow_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/mpyw/laravel-go-lint/workflow"
)

func TestAnalyzer(t *testing.T) {
	dir, err := filepath.Abs("../testdata")
	if err != nil {
		t.Fatal(err)
	}
	analysistest.Run(t, dir, workflow.Analyzer, "example.com/app/queue/listed", "example.com/app/queue/repeated", "example.com/app/queue/started", "example.com/app/queue/uncalled",
		"example.com/app/queue/concurrent/...", "example.com/app/queue/flowsignature", "example.com/app/queue/instep", "example.com/app/queue/wholemodel",
		"example.com/app/queue/unstarted/...", "example.com/app/queue/onlypointerflow/...", "example.com/app/queue/abandoned", "example.com/app/queue/replayed", "example.com/app/queue/expired")
}
