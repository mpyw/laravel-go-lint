package validationrule_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/mpyw/laravel-go-lint/validationrule"
)

func TestAnalyzer(t *testing.T) {
	dir, err := filepath.Abs("../testdata")
	if err != nil {
		t.Fatal(err)
	}
	analysistest.Run(t, dir, validationrule.Analyzer, "example.com/app/validation/bounds", "example.com/app/validation/custom", "example.com/app/validation/selfsame", "example.com/app/validation/untext", "example.com/app/validation/database", "example.com/app/validation/dated", "example.com/app/validation/delimiter", "example.com/app/validation/distinct", "example.com/app/validation/each", "example.com/app/validation/layout", "example.com/app/validation/moment", "example.com/app/validation/pointer", "example.com/app/validation/regex", "example.com/app/validation/size", "example.com/app/validation/upload")
}
