package aischema_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/mpyw/laravel-go-lint/aischema"
)

func TestAnalyzer(t *testing.T) {
	dir, err := filepath.Abs("../testdata")
	if err != nil {
		t.Fatal(err)
	}
	analysistest.Run(t, dir, aischema.Analyzer, "example.com/app/ai/typed", "example.com/app/ai/leaving", "example.com/app/ai/leaving/loosen", "example.com/app/ai/leaving/replacing")
}
