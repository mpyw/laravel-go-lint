package faker_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/mpyw/laravel-go-lint/faker"
)

func TestAnalyzer(t *testing.T) {
	analysistest.Run(t, "../testdata", faker.Analyzer, "example.com/app/factory/faker")
}
