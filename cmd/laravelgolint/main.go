// Command laravelgolint reports, before a program runs, the mistakes that
// Laravel for Go (go.laravel.com) panics on at run time. Today it checks
// go.laravel.com/model: the relationship and column names that calls pass,
// and the model and db struct tags that declare them.
package main

import (
	"golang.org/x/tools/go/analysis/multichecker"

	"github.com/mpyw/laravel-go-lint/modelcolumn"
	"github.com/mpyw/laravel-go-lint/modelrelation"
	"github.com/mpyw/laravel-go-lint/modeltag"
)

func main() {
	multichecker.Main(modelrelation.Analyzer, modelcolumn.Analyzer, modeltag.Analyzer)
}
