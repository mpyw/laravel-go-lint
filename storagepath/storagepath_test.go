package storagepath_test

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/mpyw/laravel-go-lint/storagepath"
)

func TestAnalyzer(t *testing.T) {
	dir, err := filepath.Abs("../testdata")
	if err != nil {
		t.Fatal(err)
	}
	analysistest.Run(t, dir, storagepath.Analyzer, "example.com/app/infra/disk", "example.com/app/infra/uploadname", "example.com/app/infra/uploadform", "example.com/app/infra/profileform", "example.com/app/infra/photoform", "example.com/app/infra/pointedform")
}
