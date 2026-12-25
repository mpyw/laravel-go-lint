package searchmodel_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/mpyw/laravel-go-lint/searchmodel"
)

func TestAnalyzer(t *testing.T) {
	dir, err := filepath.Abs("../testdata")
	if err != nil {
		t.Fatal(err)
	}
	analysistest.Run(t, dir, searchmodel.Analyzer, "example.com/app/search/tags", "example.com/app/search/searchable", "example.com/app/search/hooks", "example.com/app/search/reindex", "example.com/app/search/filtered")
}
