package validation_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/mpyw/laravel-go-lint/validation"
)

func TestAnalyzer(t *testing.T) {
	dir, err := filepath.Abs("../testdata")
	if err != nil {
		t.Fatal(err)
	}
	analysistest.Run(t, dir, validation.Analyzer, "example.com/app/validation/command", "example.com/app/validation/each", "example.com/app/validation/pointer", "example.com/app/validation/regex", "example.com/app/validation/shared", "example.com/app/validation/sometimes")
}
