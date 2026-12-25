package translation_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/mpyw/laravel-go-lint/translation"
)

func TestAnalyzer(t *testing.T) {
	dir, err := filepath.Abs("../testdata")
	if err != nil {
		t.Fatal(err)
	}
	analysistest.Run(t, dir, translation.Analyzer, "example.com/app/localization/shop/pages", "example.com/app/localization/broken/pages", "example.com/app/localization/garbled/pages", "example.com/app/localization/bare")
}
