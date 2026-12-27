package queuejob_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/mpyw/laravel-go-lint/queuejob"
)

func TestAnalyzer(t *testing.T) {
	dir, err := filepath.Abs("../testdata")
	if err != nil {
		t.Fatal(err)
	}
	analysistest.Run(t, dir, queuejob.Analyzer, "example.com/app/queue/boot", "example.com/app/queue/handle", "example.com/app/queue/optional",
		"example.com/app/queue/released", "example.com/app/queue/jobsignature", "example.com/app/queue/callback", "example.com/app/queue/uncaught", "example.com/app/queue/pointed", "example.com/app/queue/unknown/...", "example.com/app/queue/onlypointer/...", "example.com/app/queue/unread", "example.com/app/queue/enclosed", "example.com/app/queue/debounced", "example.com/app/queue/userless")
}
