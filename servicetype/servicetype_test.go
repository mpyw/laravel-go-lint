package servicetype_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/mpyw/laravel-go-lint/servicetype"
)

func TestAnalyzer(t *testing.T) {
	dir, err := filepath.Abs("../testdata")
	if err != nil {
		t.Fatal(err)
	}
	analysistest.Run(t, dir, servicetype.Analyzer, "example.com/app/app/registered", "example.com/app/app/registered/unsure", "example.com/app/app/registered/loose", "example.com/app/app/registered/loose/helper")
}
