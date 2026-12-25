package redisclient_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/mpyw/laravel-go-lint/redisclient"
)

func TestAnalyzer(t *testing.T) {
	dir, err := filepath.Abs("../testdata")
	if err != nil {
		t.Fatal(err)
	}
	analysistest.Run(t, dir, redisclient.Analyzer, "example.com/app/infra/closed", "example.com/app/infra/closed/daemon",
		"example.com/app/infra/replaced", "example.com/app/infra/removed",
		"example.com/app/infra/swapped", "example.com/app/infra/swapped/nightly", "example.com/app/infra/swapped/freed")
}
