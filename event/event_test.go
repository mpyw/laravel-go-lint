package event_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/mpyw/laravel-go-lint/event"
)

func TestAnalyzer(t *testing.T) {
	dir, err := filepath.Abs("../testdata")
	if err != nil {
		t.Fatal(err)
	}
	analysistest.Run(t, dir, event.Analyzer, "example.com/app/event/method", "example.com/app/event/disallowed", "example.com/app/event/listener", "example.com/app/event/signedin", "example.com/app/event/token/issue")
}
