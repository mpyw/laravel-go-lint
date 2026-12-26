package webform_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/mpyw/laravel-go-lint/webform"
)

func TestAnalyzer(t *testing.T) {
	dir, err := filepath.Abs("../testdata")
	if err != nil {
		t.Fatal(err)
	}
	analysistest.Run(t, dir, webform.Analyzer, "example.com/app/web/authorize", "example.com/app/web/binding", "example.com/app/web/shared", "example.com/app/web/target", "example.com/app/web/unasked", "example.com/app/web/unasked/aliased", "example.com/app/web/unasked/through/...", "example.com/app/web/unrun/...", "example.com/app/web/untagged/...")
}
