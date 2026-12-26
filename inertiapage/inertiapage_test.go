package inertiapage_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/mpyw/laravel-go-lint/inertiapage"
)

func TestAnalyzer(t *testing.T) {
	dir, err := filepath.Abs("../testdata")
	if err != nil {
		t.Fatal(err)
	}
	analysistest.Run(t, dir, inertiapage.Analyzer, "example.com/app/web/headprop", "example.com/app/web/propfunc", "example.com/app/web/title", "example.com/app/web/shape", "example.com/app/web/unfilled")
}
