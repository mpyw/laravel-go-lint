package authsetup_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/mpyw/laravel-go-lint/authsetup"
)

func TestAnalyzer(t *testing.T) {
	dir, err := filepath.Abs("../testdata")
	if err != nil {
		t.Fatal(err)
	}
	analysistest.Run(t, dir, authsetup.Analyzer, "example.com/app/auth/guards/...", "example.com/app/auth/session/shared/...", "example.com/app/auth/social/...")
}
