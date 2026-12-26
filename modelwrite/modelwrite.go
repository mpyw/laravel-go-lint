// Package modelwrite defines an analyzer of the writes of go.laravel.com/model that go
// wrong without a word: a model.Update of a value that the model already holds, which
// writes nothing, a model that a request was read into, whose ID the request then chooses,
// a model.Delete of a model with a deleted_at column, which removes the row, a field that an
// Updating hook sets, which no write takes, an update of the Value of a
// validation.Sometimes, which writes a zero value for a request that omits the field, and a
// model.Create that writes a zero value over the default of a new table's column.
package modelwrite

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/model/absent"
	"github.com/mpyw/laravel-go-lint/internal/model/bound"
	"github.com/mpyw/laravel-go-lint/internal/model/held"
	"github.com/mpyw/laravel-go-lint/internal/model/overwritten"
	"github.com/mpyw/laravel-go-lint/internal/model/trash"
	"github.com/mpyw/laravel-go-lint/internal/model/unwritten"
)

// Analyzer reports the writes of models that lose data, or do nothing.
var Analyzer = &analysis.Analyzer{
	Name:     "modelwrite",
	Doc:      "report a model.Update that writes nothing, such as model.Update(r, &post, db.Values{\"title\": post.Title}) after post.Title = t, a model.Create whose ID the request chooses, an Updating hook that sets a field that is never written, a model.Delete that removes the row of a model with a DeletedAt, an update that writes the Value of a validation.Sometimes that the request omitted, and a model.Create of a literal that leaves out a field whose column has a default, such as Default(true)",
	URL:      "https://mpyw.github.io/laravel-go-lint/models/#modelwrite",
	Requires: []*analysis.Analyzer{inspect.Analyzer, bound.Analyzer, trash.Analyzer, absent.Analyzer, overwritten.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		held.Run(pass)
		bound.Run(pass)
		trash.Run(pass)
		absent.Run(pass)
		unwritten.Run(pass)
		overwritten.Run(pass)

		return nil, nil
	},
}
