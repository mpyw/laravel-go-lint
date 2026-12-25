package searchquery_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/mpyw/laravel-go-lint/searchquery"
)

func TestAnalyzer(t *testing.T) {
	dir, err := filepath.Abs("../testdata")
	if err != nil {
		t.Fatal(err)
	}
	analysistest.Run(t, dir, searchquery.Analyzer, "example.com/app/search/columns", "example.com/app/search/ranked", "example.com/app/search/limited", "example.com/app/search/replaced")
}
