package dbmigrate_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/mpyw/laravel-go-lint/dbmigrate"
)

func TestAnalyzer(t *testing.T) {
	dir, err := filepath.Abs("../testdata")
	if err != nil {
		t.Fatal(err)
	}
	analysistest.Run(t, dir, dbmigrate.Analyzer, "example.com/app/database/blueprint", "example.com/app/database/defaults", "example.com/app/database/migration/...", "example.com/app/database/online/...", "example.com/app/database/placed", "example.com/app/database/seeded")
}
