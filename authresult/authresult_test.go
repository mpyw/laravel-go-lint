package authresult_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/mpyw/laravel-go-lint/authresult"
)

func TestAnalyzer(t *testing.T) {
	dir, err := filepath.Abs("../testdata")
	if err != nil {
		t.Fatal(err)
	}
	analysistest.Run(t, dir, authresult.Analyzer, "example.com/app/auth/unenforced", "example.com/app/auth/scopeless", "example.com/app/auth/revoked")
}
