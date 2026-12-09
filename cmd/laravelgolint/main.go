// Command laravelgolint reports the names that go.laravel.com/model checks
// only at run time: relationship and column names that calls pass, and the
// model and db struct tags that declare them.
package main

import (
	"golang.org/x/tools/go/analysis/multichecker"

	"github.com/mpyw/laravel-go-lint/modelcolumn"
	"github.com/mpyw/laravel-go-lint/modelrelation"
	"github.com/mpyw/laravel-go-lint/modeltag"
)

func main() {
	// Unreachable: the driver ends the process, so no test runs it. The
	// tests run each analyzer instead.
	multichecker.Main(modelrelation.Analyzer, modelcolumn.Analyzer, modeltag.Analyzer)
}
