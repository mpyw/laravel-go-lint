package routetable_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/mpyw/laravel-go-lint/routetable"
)

func TestAnalyzer(t *testing.T) {
	dir, err := filepath.Abs("../testdata")
	if err != nil {
		t.Fatal(err)
	}
	analysistest.Run(t, dir, routetable.Analyzer, "example.com/app/route/path", "example.com/app/route/table", "example.com/app/route/table/aliasedroutes", "example.com/app/route/conflict", "example.com/app/route/inplace", "example.com/app/route/constraint", "example.com/app/route/unanswered", "example.com/app/route/handled/...", "example.com/app/route/outside", "example.com/app/route/outsideinplace", "example.com/app/auth/linked/...")
}
