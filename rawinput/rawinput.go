// Package rawinput defines an analyzer of the text of a request that becomes a part of raw
// SQL, a shell line, HTML, Slack markup, or the path of a file, so that a visitor can write
// a query, a command, a script, or a mention of their own.
package rawinput

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/auth/credential"
	"github.com/mpyw/laravel-go-lint/internal/web/raw"
)

// Analyzer reports the text of a request that a function of the framework takes as it is.
var Analyzer = &analysis.Analyzer{
	Name:     "rawinput",
	Doc:      "report the text of a request that is a part of raw SQL, a shell line, HTML, Slack markup, or the path of a file, as in WhereRaw(\"name = '\" + r.FormValue(\"name\") + \"'\"), so that a visitor can write a query or a script of their own",
	URL:      "https://mpyw.github.io/laravel-go-lint/latest/web/#rawinput",
	Requires: []*analysis.Analyzer{inspect.Analyzer, credential.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		raw.Run(pass, pass.ResultOf[credential.Analyzer].(*credential.Facts))

		return nil, nil
	},
}
