// Package logattr defines an analyzer of the keys and values that log.With and
// tracing.Start of go.laravel.com are given. It reports a key without a value, and a
// value without a key. The framework keeps each under the key "!BADKEY", and gives no
// message.
package logattr

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/app/pair"
)

// Analyzer reports the arguments that get the key "!BADKEY".
var Analyzer = &analysis.Analyzer{
	Name:     "logattr",
	Doc:      "report a key without a value, and a value without a key, that log.With or tracing.Start is given, such as log.With(ctx, \"tenant\"), after which each log line has \"!BADKEY\" in place of the key",
	URL:      "https://mpyw.github.io/laravel-go-lint/latest/logging/#logattr",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		pair.Run(pass)

		return nil, nil
	},
}
