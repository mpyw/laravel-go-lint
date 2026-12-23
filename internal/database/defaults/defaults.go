// Package defaults reports the values that go.laravel.com/db refuses as a
// column's default, such as a time.Duration or a db.Raw with arguments, in
// calls of db.Column's Default. The blueprint keeps the error, and the Create
// or Alter that made it returns it before any SQL runs.
package defaults

import (
	"go/ast"
	"go/constant"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/mpyw/laravel-go-lint/internal/database/call"
	"github.com/mpyw/laravel-go-lint/internal/model/schema"
)

// The framework's words (db/schema_blueprint.go:785, :781), with the column's
// name and the type that its %T prints. TestCheckIsTheFrameworks reads them
// from its source.
const (
	typeFormat = "the default of `%s` is a %s: use a string, a number, a bool, or db.Raw"
	argsFormat = "the default of `%s` can't have ? placeholders: write its values into the SQL"
)

// dialectal are the methods of db.Blueprint that refuse their column on some
// databases. The blueprint keeps its first error, so there the framework
// never says a word about the default. TestColumnsAreTheFrameworks reads them
// from the framework's source.
var dialectal = map[string]bool{"Set": true, "Vector": true}

// Run reports each default that the framework refuses whatever the database
// is.
func Run(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		c := call.Of(pass.TypesInfo, n.(*ast.CallExpr))
		if c.Name != "Default" {
			return
		}
		// A function named Default has no receiver, and the receiver of any other
		// method so named adds no column.
		name, ok := column(pass.TypesInfo, c.Receiver)
		if !ok {
			return
		}
		value := c.Args[0]
		t := pass.TypesInfo.TypeOf(value)
		switch {
		case isExpr(t):
			if bound(pass.TypesInfo, value) {
				pass.ReportRangef(value, argsFormat, name)
			}
		case !types.IsInterface(t) && !literal(t) && schema.TypeSpellable(t):
			pass.ReportRangef(value, typeFormat, name, schema.TypeString(t))
		}
	})
}

// column gives the name of the column that e adds to its blueprint, which the
// words hold. It gives false when the call that adds it isn't in e, when the
// name isn't a constant, and for a dialectal column.
func column(info *types.Info, e ast.Expr) (string, bool) {
	expr, ok := ast.Unparen(e).(*ast.CallExpr)
	if !ok {
		return "", false
	}
	c := call.Of(info, expr)
	switch {
	case c.Owner == call.Column:
		// Each method that returns a column returns its own.
		return column(info, c.Receiver)
	case c.Owner != call.Blueprint || dialectal[c.Name] || len(c.Args) == 0:
		// ID takes no name.
		return "", false
	}
	name := info.Types[c.Args[0]].Value
	if name == nil {
		return "", false
	}

	return constant.StringVal(name), true
}

// kinds are the types that Default writes as a literal, with nil.
var kinds = []types.BasicKind{
	types.UntypedNil, types.String, types.Bool,
	types.Int, types.Int8, types.Int16, types.Int32, types.Int64,
	types.Uint, types.Uint8, types.Uint16, types.Uint32, types.Uint64,
	types.Float32, types.Float64,
}

// literal mirrors the type switch of Default (db/schema_blueprint.go:778),
// which takes each type itself, and not one defined as it.
func literal(t types.Type) bool {
	b, ok := types.Unalias(t).(*types.Basic)

	return ok && slices.Contains(kinds, b.Kind())
}

// isExpr reports whether t is db.Expr itself, and not a type defined as it.
func isExpr(t types.Type) bool {
	n, ok := types.Unalias(t).(*types.Named)

	return ok && n.Obj().Name() == "Expr" && n.Obj().Pkg().Path() == call.DB
}

// bound reports whether value is a call of db.Raw whose result is known to
// hold arguments. Raw keeps them as they are unless one is a db.Expr. It
// writes that one into the SQL, and drops them all when that one has an
// error, which Default doesn't read.
func bound(info *types.Info, value ast.Expr) bool {
	expr, ok := ast.Unparen(value).(*ast.CallExpr)
	if !ok {
		return false
	}
	c := call.Of(info, expr)
	if c.Owner != call.DB || c.Name != "Raw" || c.Spread() || len(c.Args) < 2 {
		return false
	}

	return !slices.ContainsFunc(c.Args[1:], func(arg ast.Expr) bool {
		t := info.TypeOf(arg)

		return types.IsInterface(t) || isExpr(t)
	})
}
