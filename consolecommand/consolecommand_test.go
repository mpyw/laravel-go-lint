package consolecommand_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/mpyw/laravel-go-lint/consolecommand"
)

func TestAnalyzer(t *testing.T) {
	dir, err := filepath.Abs("../testdata")
	if err != nil {
		t.Fatal(err)
	}
	analysistest.Run(t, dir, consolecommand.Analyzer, "example.com/app/app/ignored", "example.com/app/app/misdeclared", "example.com/app/app/copied", "example.com/app/app/arguments")
}
