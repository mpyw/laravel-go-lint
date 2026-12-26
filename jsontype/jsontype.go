// Package jsontype defines an analyzer that reports the values that Laravel stores
// as JSON and that encoding/json/v2 can't encode, can't decode again, or decodes
// without a part of them: today the jobs and the callbacks of go.laravel.com/queue, such
// as a job with a time.Duration field, and what go.laravel.com/workflow stores of a run.
// A model that is stored so loses the columns that its json tags hide, such as a password,
// and the job that saves it empties them in the row. So is a model that the cache holds.
package jsontype

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/json/acted"
	"github.com/mpyw/laravel-go-lint/internal/json/answered"
	"github.com/mpyw/laravel-go-lint/internal/json/broadcasted"
	"github.com/mpyw/laravel-go-lint/internal/json/cached"
	"github.com/mpyw/laravel-go-lint/internal/json/carried"
	"github.com/mpyw/laravel-go-lint/internal/json/column"
	"github.com/mpyw/laravel-go-lint/internal/json/flagged"
	"github.com/mpyw/laravel-go-lint/internal/json/hidden"
	"github.com/mpyw/laravel-go-lint/internal/json/job"
	"github.com/mpyw/laravel-go-lint/internal/json/kept"
	"github.com/mpyw/laravel-go-lint/internal/json/mailed"
	"github.com/mpyw/laravel-go-lint/internal/json/posted"
	"github.com/mpyw/laravel-go-lint/internal/json/run"
	"github.com/mpyw/laravel-go-lint/internal/model/tables"
)

// Analyzer reports the values that Laravel can't store, or can't read back.
var Analyzer = &analysis.Analyzer{
	Name:     "jsontype",
	Doc:      "report values that Laravel stores as JSON, and that encoding/json/v2 can't encode, such as a job, a workflow, or a step's result with a time.Duration, or can't decode again, such as a job with a value in an interface with methods, or decodes without an unexported field that was set, and what a job or a workflow does with a column of a stored model that JSON leaves out, such as a password that model.Save then empties, and with a column of a model that comes from the cache",
	URL:      "https://mpyw.github.io/laravel-go-lint/latest/json/#jsontype",
	Requires: []*analysis.Analyzer{inspect.Analyzer, mailed.Analyzer, tables.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		job.Run(pass)
		run.Run(pass)
		acted.Run(pass)
		answered.Run(pass)
		broadcasted.Run(pass)
		cached.Run(pass)
		carried.Run(pass)
		column.Run(pass)
		flagged.Run(pass)
		kept.Run(pass)
		mailed.Run(pass)
		posted.Run(pass)
		hidden.Run(pass)
		hidden.Cached(pass)

		return nil, nil
	},
}
