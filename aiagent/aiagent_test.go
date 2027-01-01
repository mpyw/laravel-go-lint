package aiagent_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/mpyw/laravel-go-lint/aiagent"
)

func TestAnalyzer(t *testing.T) {
	dir, err := filepath.Abs("../testdata")
	if err != nil {
		t.Fatal(err)
	}
	// Each on its own, since go/types of Go 1.27 has a data race when it checks two packages
	// at once that call ai.Prompt, as loadHintPackages of package analyzers says.
	for _, path := range []string{"example.com/app/ai/settings", "example.com/app/ai/limits", "example.com/app/ai/threaded", "example.com/app/ai/lacking", "example.com/app/ai/delegated"} {
		analysistest.Run(t, dir, aiagent.Analyzer, path)
	}
}
