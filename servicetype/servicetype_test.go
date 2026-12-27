package servicetype_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/mpyw/laravel-go-lint/servicetype"
)

func TestAnalyzer(t *testing.T) {
	dir, err := filepath.Abs("../testdata")
	if err != nil {
		t.Fatal(err)
	}
	analysistest.Run(t, dir, servicetype.Analyzer,
		"example.com/app/app/registered", "example.com/app/app/registered/unsure",
		"example.com/app/app/registered/loose/helper",
		"example.com/app/app/registered/loose/caller",
		"example.com/app/app/registered/loose/literal",
		"example.com/app/app/registered/loose/assigned",
		"example.com/app/app/registered/loose/generic",
		"example.com/app/app/registered/loose/collected",
		"example.com/app/app/registered/loose/method",
		"example.com/app/app/registered/loose/abstract",
		"example.com/app/app/registered/loose/boxed",
		"example.com/app/app/registered/loose/local",
		"example.com/app/app/registered/loose/called",
		"example.com/app/app/registered/loose/typed",
		"example.com/app/app/registered/loose/empty",
		"example.com/app/app/registered/loose/failing",
		"example.com/app/app/plainly/...",
	)
}
