// Package rows reports the calls of go.laravel.com/db's Rows that it refuses for
// their types and names, such as db.Rows(users, "emial") for structs without a
// field for that column. The db.Expr that Rows returns holds the error, and the
// method that runs the query returns it, before any SQL runs.
package rows

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/mpyw/laravel-go-lint/internal/database/call"
	"github.com/mpyw/laravel-go-lint/internal/model/schema"
	"github.com/mpyw/laravel-go-lint/internal/suggest"
)

// The framework's words (db/expand.go:81, :84, :137, :146), with the types that
// its verbs print. TestWordsAreTheFrameworks reads them from its source.
const (
	sliceFormat  = "Rows needs a slice, but it was given %s"
	emptyWords   = "Rows needs at least one row and one column"
	columnFormat = "Rows was given %s, which has no field for the column %s"
	rowFormat    = "Rows needs rows that are structs or db.Values, but it was given %s"
)

// Run reports the first mistake in each call of db.Rows. One about a row is what
// the framework says once there is a row: a slice without any, and a nil row,
// fail in other words.
func Run(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		c := call.Of(pass.TypesInfo, n.(*ast.CallExpr))
		if c.Owner != call.DB || c.Name != "Rows" {
			return
		}
		if at, message := problem(pass.TypesInfo, c); message != "" {
			pass.ReportRangef(at, "%s", message)
		}
	})
}

// problem returns the first thing that Rows refuses in c, and its words, which
// are "" when there is none, or when it isn't known.
func problem(info *types.Info, c call.Call) (at ast.Expr, message string) {
	rows, columns := c.Args[0], c.Args[1:]
	t := info.TypeOf(rows)
	var row types.Type
	switch list := t.Underlying().(type) {
	case *types.Slice:
		row = list.Elem()
	case *types.Array, *types.Interface:
		// An array may have no items.
		return nil, ""
	default:
		return rows, schema.TypeWords(sliceFormat, t)
	}
	if len(columns) == 0 {
		return rows, emptyWords
	}
	if p, ok := row.Underlying().(*types.Pointer); ok {
		row = p.Elem()
	}
	switch row.Underlying().(type) {
	case *types.Struct:
		return missing(info, row, columns)
	case *types.Map, *types.Interface, *types.Pointer:
	default:
		return rows, schema.TypeWords(rowFormat, row)
	}

	return nil, ""
}

// missing returns the first of columns that row, a struct, has no field for. A
// name that isn't a constant may be the first one, so none after it counts.
func missing(info *types.Info, row types.Type, columns []ast.Expr) (at ast.Expr, message string) {
	fields, ok := schema.ColumnFields(row)
	if !ok {
		return nil, ""
	}
	names := map[string]bool{}
	var known []string
	for _, f := range fields {
		names[f.Column] = true
		known = append(known, f.Column)
	}
	for _, column := range columns {
		name, ok := call.Text(info, column)
		if !ok {
			return nil, ""
		}
		if names[name] {
			continue
		}
		message := schema.TypeWords(columnFormat, row, name)
		if near := suggest.Nearest(name, known); near != "" && message != "" {
			message += suggest.Hint(near)
		}

		return column, message
	}

	return nil, ""
}
