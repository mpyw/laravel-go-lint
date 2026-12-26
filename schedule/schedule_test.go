package schedule_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/mpyw/laravel-go-lint/schedule"
)

func TestAnalyzer(t *testing.T) {
	dir, err := filepath.Abs("../testdata")
	if err != nil {
		t.Fatal(err)
	}
	analysistest.Run(t, dir, schedule.Analyzer, "example.com/app/schedule/cron", "example.com/app/schedule/tick", "example.com/app/schedule/task", "example.com/app/schedule/never", "example.com/app/schedule/commandline", "example.com/app/schedule/due")
}
