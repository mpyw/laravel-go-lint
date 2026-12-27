package middlewarestack_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/mpyw/laravel-go-lint/middlewarestack"
)

func TestAnalyzer(t *testing.T) {
	dir, err := filepath.Abs("../testdata")
	if err != nil {
		t.Fatal(err)
	}
	analysistest.Run(t, dir, middlewarestack.Analyzer, "example.com/app/app/loosened/...", "example.com/app/app/untrusted/...", "example.com/app/app/untrustedapp", "example.com/app/app/untrustedcommand", "example.com/app/app/untrustedworker", "example.com/app/app/untrustedstart")
}
