package jsontype_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/mpyw/laravel-go-lint/jsontype"
)

func TestAnalyzer(t *testing.T) {
	dir, err := filepath.Abs("../testdata")
	if err != nil {
		t.Fatal(err)
	}
	analysistest.Run(t, dir, jsontype.Analyzer, "example.com/app/json/encode", "example.com/app/json/restored", "example.com/app/json/stepped", "example.com/app/json/hidden", "example.com/app/json/fetched", "example.com/app/json/cases", "example.com/app/json/cached", "example.com/app/json/posted", "example.com/app/json/answered", "example.com/app/json/sessioned", "example.com/app/json/jsoncolumn", "example.com/app/json/flagged", "example.com/app/json/broadcasted", "example.com/app/json/acted", "example.com/app/json/carried", "example.com/app/json/mailed")
}
