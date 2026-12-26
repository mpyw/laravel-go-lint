package modelwrite_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/mpyw/laravel-go-lint/modelwrite"
)

func TestAnalyzer(t *testing.T) {
	dir, err := filepath.Abs("../testdata")
	if err != nil {
		t.Fatal(err)
	}
	analysistest.Run(t, dir, modelwrite.Analyzer, "example.com/app/model/held", "example.com/app/model/requested", "example.com/app/model/trashed/...", "example.com/app/model/absent", "example.com/app/model/unwritten", "example.com/app/model/overwritten/...")
}
