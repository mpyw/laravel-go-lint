// Package dateformat defines an analyzer that reports a date that is formatted by a
// layout that Go finds no date or time in, such as due.Format("Y-m-d"), the format of
// PHP. date.Date.Format gives the layout to time.Time.Format (date/civil.go:60),
// which writes it as it is. Line numbers are those of go.laravel.com v0.5.0.
//
// It reads a constant layout only. time.Time.Format is the standard library's, and a
// package that imports the framework may format times that have nothing to do with it.
package dateformat

import (
	"go/ast"
	"go/constant"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/datelayout"
)

// Analyzer reports a date.Date that is formatted by a layout without a date or a time.
var Analyzer = &analysis.Analyzer{
	Name:     "dateformat",
	Doc:      "report a date.Date of go.laravel.com/date that is formatted by a layout that Go finds no date or time in, such as \"Y-m-d\" of PHP, which writes the layout itself for every date",
	URL:      "https://mpyw.github.io/laravel-go-lint/infra/#dateformat",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run: func(pass *analysis.Pass) (any, error) {
		in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
		in.Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
			check(pass, n.(*ast.CallExpr))
		})

		return nil, nil
	},
}

// check reports call when it is a Format of a date whose layout writes itself.
func check(pass *analysis.Pass, call *ast.CallExpr) {
	fn := typeutil.StaticCallee(pass.TypesInfo, call)
	if fn == nil || fn.FullName() != "(go.laravel.com/date.Date).Format" {
		return
	}
	// The layout is last, also of a method expression, which takes the date first.
	arg := call.Args[len(call.Args)-1]
	value := pass.TypesInfo.Types[arg].Value
	if value == nil {
		return
	}
	layout := constant.StringVal(value)
	if layout == "" || !datelayout.Plain(layout) {
		return
	}
	pass.ReportRangef(arg, "Format writes the text %#q for every date, since Go finds no date or time in this layout: write it as Go does, with January 2, 2006, such as `2006-01-02`", layout)
}
