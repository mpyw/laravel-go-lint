package webresponse_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/mpyw/laravel-go-lint/webresponse"
)

func TestAnalyzer(t *testing.T) {
	dir, err := filepath.Abs("../testdata")
	if err != nil {
		t.Fatal(err)
	}
	analysistest.Run(t, dir, webresponse.Analyzer, "example.com/app/web/failnil", "example.com/app/web/status", "example.com/app/web/status/client", "example.com/app/web/committed", "example.com/app/web/committed/aliasedresponse", "example.com/app/web/unshown")
}
