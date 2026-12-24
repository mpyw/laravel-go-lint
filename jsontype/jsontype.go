// Package jsontype defines an analyzer that reports the values that Laravel stores
// as JSON and whose type encoding/json/v2 can't encode, whatever is in them: today the
// jobs and the callbacks of go.laravel.com/queue, such as a job with a time.Duration
// field.
package jsontype

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/json/job"
)

// Analyzer reports the values that fail each time that Laravel stores them.
var Analyzer = &analysis.Analyzer{
	Name:     "jsontype",
	Doc:      "report values that Laravel stores as JSON, and that encoding/json/v2 can't encode, such as a job with a time.Duration or a func field, or with only unexported fields, of which every dispatch fails",
	URL:      "https://mpyw.github.io/laravel-go-lint/json/#jsontype",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		job.Run(pass)

		return nil, nil
	},
}
