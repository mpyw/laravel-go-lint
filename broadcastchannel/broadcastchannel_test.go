package broadcastchannel_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/mpyw/laravel-go-lint/broadcastchannel"
)

func TestAnalyzer(t *testing.T) {
	dir, err := filepath.Abs("../testdata")
	if err != nil {
		t.Fatal(err)
	}
	analysistest.Run(t, dir, broadcastchannel.Analyzer, "example.com/app/event/pattern", "example.com/app/event/subscribed", "example.com/app/event/authorized", "example.com/app/event/rerouted", "example.com/app/event/tenanted", "example.com/app/event/billing", "example.com/app/event/shadowed", "example.com/app/event/shadowed/aliasedchannels")
}
