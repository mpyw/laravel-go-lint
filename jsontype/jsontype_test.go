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
	analysistest.Run(t, dir, jsontype.Analyzer, "example.com/app/json/encode", "example.com/app/json/restored", "example.com/app/json/stepped", "example.com/app/json/hidden", "example.com/app/json/fetched")
}
