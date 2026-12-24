package queueworkflow_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/mpyw/laravel-go-lint/queueworkflow"
)

func TestAnalyzer(t *testing.T) {
	dir, err := filepath.Abs("../testdata")
	if err != nil {
		t.Fatal(err)
	}
	analysistest.Run(t, dir, queueworkflow.Analyzer, "example.com/app/queue/listed", "example.com/app/queue/started", "example.com/app/queue/uncalled")
}
