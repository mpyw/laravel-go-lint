package authlookup_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/mpyw/laravel-go-lint/authlookup"
)

func TestAnalyzer(t *testing.T) {
	dir, err := filepath.Abs("../testdata")
	if err != nil {
		t.Fatal(err)
	}
	analysistest.Run(t, dir, authlookup.Analyzer, "example.com/app/auth/lookup", "example.com/app/auth/lookup/wrapper",
		"example.com/app/auth/lookup/accounts", "example.com/app/auth/lookup/enrolled", "example.com/app/auth/lookup/adapted")
}
