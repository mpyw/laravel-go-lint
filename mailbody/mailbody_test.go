package mailbody_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/mpyw/laravel-go-lint/mailbody"
)

func TestAnalyzer(t *testing.T) {
	dir, err := filepath.Abs("../testdata")
	if err != nil {
		t.Fatal(err)
	}
	analysistest.Run(t, dir, mailbody.Analyzer, "example.com/app/event/mailbody", "example.com/app/event/mailbody/aliased", "example.com/app/event/mailbody/decorated", "example.com/app/event/mailbody/opened",
		"example.com/app/event/mailbody/mails", "example.com/app/event/mailbody/outbox", "example.com/app/event/mailbody/plain")
}
