// Package list reports the values that go.laravel.com/db refuses as a list,
// such as an int64 in WhereIn("id", id), in calls of WhereIn and WhereNotIn
// of db.Query and of model.Builder, of model's FindMany, which calls WhereIn,
// and of db.In. The query keeps the error, or the db.Expr that In returns
// does, and the method that runs the query returns it.
package list

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/mpyw/laravel-go-lint/internal/database/call"
	"github.com/mpyw/laravel-go-lint/internal/model/schema"
	"github.com/mpyw/laravel-go-lint/internal/model/tables"
)

// places holds, for each function and method that hands a value to the
// framework's elements, the place of that value. TestPlacesAreTheFrameworks
// reads them from the framework's source.
var places = map[string]map[string]int{
	call.DB:      {"In": 0},
	call.Query:   {"WhereIn": 1, "WhereNotIn": 1},
	call.Model:   {"FindMany": 1},
	call.Builder: {"WhereIn": 1, "WhereNotIn": 1, "FindMany": 1},
}

// The framework's words (db/query.go:685, db/expand.go:22), with the type
// that its %T prints. TestCheckIsTheFrameworks reads them from its source.
const (
	whereInFormat = "WhereIn needs a slice or a subquery, but it was given %s"
	inFormat      = "In needs a slice, but it was given %s"
)

// Run reports each value whose type the framework refuses as a list.
//
// A method of model.Builder first checks its column, and panics on a wrong
// one, and model.FindMany its model, so a call of one is reported only when
// that check passes.
func Run(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	reader := schema.NewReader(pass.ResultOf[tables.Analyzer].(tables.Tables).Lookup)
	// given holds the values refused so far. Each place refuses what db.In
	// returns, as in WhereIn("id", db.In(id)), and drops the error it keeps. A
	// subquery that WhereIn takes isn't one: its error is WhereIn's too.
	given := map[ast.Expr]bool{}
	// Preorder gives a call before its arguments.
	in.Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		expr := n.(*ast.CallExpr)
		c := call.Of(pass.TypesInfo, expr)
		place, ok := places[c.Owner][c.Name]
		if !ok || place >= len(c.Args) {
			return
		}
		value, format := c.Args[place], inFormat
		if c.Owner != call.DB {
			format = whereInFormat
		}
		name, ok := refused(pass.TypesInfo.Types[value], c.Owner != call.DB)
		if !ok {
			return
		}
		given[ast.Unparen(value)] = true
		if given[expr] || !c.ReachesQuery(pass, reader) {
			return
		}
		pass.ReportRangef(value, format, name)
	})
}

// refused mirrors elements (db/expand.go:32), which takes a value whose kind
// is slice or array, and whereIn (db/query.go:668), which takes a *db.Query
// before it. It gives a refused value's type as %T prints it, and false when
// the framework takes the value, or when its type isn't known: it is an
// interface's or a type parameter's, or one that %T prints in a way
// schema.TypeString doesn't follow.
func refused(value types.TypeAndValue, subquery bool) (string, bool) {
	if value.IsNil() {
		return "<nil>", true
	}
	// A type parameter's underlying type is its constraint, an interface.
	switch value.Type.Underlying().(type) {
	case *types.Slice, *types.Array, *types.Interface:
		return "", false
	}
	if subquery && isQuery(value.Type) {
		return "", false
	}

	return schema.TypeString(value.Type), schema.TypeSpellable(value.Type) && !schema.TypeMentionsLocal(value.Type)
}

// isQuery reports whether t is *db.Query itself, and not a type defined as it.
func isQuery(t types.Type) bool {
	p, ok := types.Unalias(t).(*types.Pointer)
	if !ok {
		return false
	}
	n, ok := types.Unalias(p.Elem()).(*types.Named)

	return ok && n.Obj().Name() == "Query" && n.Obj().Pkg().Path() == call.DB
}
