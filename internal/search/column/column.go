// Package column reports the columns that a search of go.laravel.com/search filters
// or sorts by, and that the search tags of its model don't allow.
package column

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/database/call"
	"github.com/mpyw/laravel-go-lint/internal/hint"
	"github.com/mpyw/laravel-go-lint/internal/model/schema"
	"github.com/mpyw/laravel-go-lint/internal/model/tables"
	"github.com/mpyw/laravel-go-lint/internal/search/declared"
)

// A method is what a method of search.Builder does with the column that is its first
// argument, and the column that it takes without one.
type method struct {
	use      declared.Use
	fallback string
}

const builder = "(*go.laravel.com/search.Builder[T])"

// methods are the methods of search.Builder that take a column, but for WhereEqIf,
// which adds its filter only on a condition. TestMethodsAreTheFrameworks reads the
// framework's source for them.
var methods = map[string]method{
	"WhereEq":     {declared.Filter, ""},
	"WhereNe":     {declared.Filter, ""},
	"WhereLt":     {declared.Filter, ""},
	"WhereLe":     {declared.Filter, ""},
	"WhereGt":     {declared.Filter, ""},
	"WhereGe":     {declared.Filter, ""},
	"WhereIn":     {declared.Filter, ""},
	"WhereNotIn":  {declared.Filter, ""},
	"OrderBy":     {declared.Sort, ""},
	"OrderByDesc": {declared.Sort, ""},
	"Latest":      {declared.Sort, "created_at"},
	"Oldest":      {declared.Sort, "created_at"},
}

// Run reports each column that every search with it fails on. It doesn't ask whether
// the program lists the model, since the package with the list imports this one, not
// the other way round. A search of a model that isn't listed fails too, and fails on
// the column once the model is listed. The orders at the places of removed have a report
// that asks to remove them, so they have none here, which would ask for another column.
func Run(pass *analysis.Pass, removed map[token.Pos]bool) {
	reader := schema.NewReader(pass.ResultOf[tables.Analyzer].(tables.Tables).Lookup)
	var models typeutil.Map
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	for cur := range in.Root().Preorder((*ast.CallExpr)(nil)) {
		c := call.Of(pass.TypesInfo, cur.Node().(*ast.CallExpr))
		method, ok := methods[c.Name]
		if !ok || c.Owner != builder || removed[c.Selector.Pos()] {
			continue
		}
		column, at := columnOf(pass.TypesInfo, c, method)
		if at == nil {
			continue
		}
		t := c.Model()
		model, read := models.At(t).(*declared.Model)
		if !read {
			model = declared.Read(reader, t)
			models.Set(t, model)
		}
		if model == nil {
			continue
		}
		unnamed := ""
		if len(c.Args) == 0 {
			unnamed = c.Name
		}
		refused := model.Refused(column, method.use, unnamed)
		if words := hint.Add(refused.Words, refused.Hint); words != "" {
			pass.ReportRangef(at, "%s", words)
		}
	}
}

// columnOf returns the column that c names, and its place, which is nil when the
// column isn't known. Latest and Oldest take at most one, and panic on more.
func columnOf(info *types.Info, c call.Call, m method) (string, analysis.Range) {
	switch {
	case m.fallback != "" && len(c.Args) > 1:
		return "", nil
	case len(c.Args) == 0:
		return m.fallback, c.Selector
	}
	column, ok := call.Text(info, c.Args[0])
	if !ok {
		return "", nil
	}

	return column, c.Args[0]
}
