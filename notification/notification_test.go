package notification_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/mpyw/laravel-go-lint/notification"
)

func TestAnalyzer(t *testing.T) {
	dir, err := filepath.Abs("../testdata")
	if err != nil {
		t.Fatal(err)
	}
	analysistest.Run(t, dir, notification.Analyzer, "example.com/app/event/channel", "example.com/app/event/ondemand", "example.com/app/event/ownchannel", "example.com/app/event/locale/sending", "example.com/app/event/locale/notifying", "example.com/app/event/locale/told", "example.com/app/event/locale/told/loosely")
}
