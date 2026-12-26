// Package aischema defines an analyzer of the types that go.laravel.com/ai makes a JSON
// Schema of: the output of an agent or a prompt, and the input of a tool. It reports an
// enum that no value of its field passes, one whose values keep spaces, and a type
// that is read from text, which the schema asks the model for in another form.
package aischema

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/ai/enum"
)

// Analyzer reports the enums of ai tags and the types that fail every answer.
var Analyzer = &analysis.Analyzer{
	Name:     "aischema",
	Doc:      "report an ai:\"enum=...\" tag, in the output type of an agent or the input of a tool, on a field that isn't a string, so that every answer that sets it is refused, or whose values have spaces around them, and a required field of a type that is read from text, such as numeric.Decimal, which the schema asks for as an object",
	URL:      "https://mpyw.github.io/laravel-go-lint/latest/ai/#aischema",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		enum.Run(pass)

		return nil, nil
	},
}
