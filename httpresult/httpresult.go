// Package httpresult defines an analyzer of what becomes of the response of
// go.laravel.com/httpclient: a write whose response is dropped, so that a server that
// refuses it goes unnoticed.
package httpresult

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/infra/unread"
)

// Analyzer reports the writes over HTTP whose failure nobody notices.
var Analyzer = &analysis.Analyzer{
	Name:     "httpresult",
	Doc:      "report a Post, Put, or Patch of httpclient whose response is dropped, as in _, err := httpclient.JSON(order).Post(ctx, url), whose error is nil for a status such as 500 without EnsureSuccessful",
	URL:      "https://mpyw.github.io/laravel-go-lint/infra/#httpresult",
	Requires: []*analysis.Analyzer{inspect.Analyzer, unread.Customized},
	Run: func(pass *analysis.Pass) (any, error) {
		unread.Run(pass)

		return nil, nil
	},
}
