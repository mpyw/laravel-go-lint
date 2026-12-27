package authconfig_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/mpyw/laravel-go-lint/authconfig"
)

func TestAnalyzer(t *testing.T) {
	dir, err := filepath.Abs("../testdata")
	if err != nil {
		t.Fatal(err)
	}
	analysistest.Run(t, dir, authconfig.Analyzer, "example.com/app/auth/guards/...", "example.com/app/auth/session/shared/...", "example.com/app/auth/social/...", "example.com/app/auth/enrolling/...", "example.com/app/auth/lacking/...")
}
