// Package jsontype defines an analyzer that reports the values that Laravel stores
// as JSON and that encoding/json/v2 can't encode, can't decode again, or decodes
// without a part of them: today the jobs and the callbacks of go.laravel.com/queue, such
// as a job with a time.Duration field, and what go.laravel.com/workflow stores of a run.
package jsontype

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/json/job"
	"github.com/mpyw/laravel-go-lint/internal/json/run"
)

// Analyzer reports the values that Laravel can't store, or can't read back.
var Analyzer = &analysis.Analyzer{
	Name:     "jsontype",
	Doc:      "report values that Laravel stores as JSON, and that encoding/json/v2 can't encode, such as a job, a workflow, or a step's result with a time.Duration, or can't decode again, such as a job with a value in an interface with methods, or decodes without an unexported field that was set",
	URL:      "https://mpyw.github.io/laravel-go-lint/json/#jsontype",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		job.Run(pass)
		run.Run(pass)

		return nil, nil
	},
}
