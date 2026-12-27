package slackaction_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/mpyw/laravel-go-lint/slackaction"
)

func TestAnalyzer(t *testing.T) {
	dir, err := filepath.Abs("../testdata")
	if err != nil {
		t.Fatal(err)
	}
	analysistest.Run(t, dir, slackaction.Analyzer, "example.com/app/event/clicked", "example.com/app/event/clicked/routed", "example.com/app/event/clicked/empty", "example.com/app/event/clicked/above", "example.com/app/event/clicked/notifications", "example.com/app/event/clicked/unread/command", "example.com/app/event/clicked/unread/changed", "example.com/app/event/clicked/unread/mixed", "example.com/app/event/clicked/unread/computed", "example.com/app/event/clicked/unread/called", "example.com/app/event/clicked/unread/assigned", "example.com/app/event/hashed", "example.com/app/event/configured", "example.com/app/event/configured/actions")
}
