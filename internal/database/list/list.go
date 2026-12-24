// Package list reports the values that go.laravel.com/db refuses as a list,
// such as an int64 in WhereIn("id", id), in calls of WhereIn and WhereNotIn
// of db.Query and of model.Builder, of model's FindMany, which calls WhereIn,
// and of db.In. The query keeps the error, or the db.Expr that In returns
// does, and the method that runs the query returns it.
package list

import (
	"fmt"
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/mpyw/laravel-go-lint/internal/database/call"
	"github.com/mpyw/laravel-go-lint/internal/hint"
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
		pass.ReportRangef(value, "%s", hint.Add(fmt.Sprintf(format, name), fix(pass.TypesInfo, c, value)))
	})
}

// fix is the hint for value, which c refuses: what to do with a value that is nearly a
// list or a subquery, or what c has to do with WhereIn, which the words name for each
// method. It is "" when the words say what is wrong.
func fix(info *types.Info, c call.Call, value ast.Expr) string {
	if c.Owner == call.DB {
		return ""
	}
	t := info.TypeOf(value)
	if expr, ok := ast.Unparen(value).(*ast.CallExpr); ok {
		if in := call.Of(info, expr); in.Owner == call.DB && in.Name == "In" {
			t = info.TypeOf(in.Args[0])
			if isQuery(t) {
				return "remove db.In: " + c.Name + " takes the subquery itself"
			}
			if _, wrong := refused(info.Types[in.Args[0]], false); !wrong {
				return "remove db.In: " + c.Name + " takes the list itself"
			}
		}
	}
	switch {
	case isPointerTo(info.TypeOf(value), call.Model, "Builder"):
		return "end it with Select and one column, which makes a subquery"
	case !isOne(t):
		return ""
	case c.Name == "FindMany":
		return "FindMany gives its keys to WhereIn: for one key, use Find"
	case c.Name == "WhereNotIn":
		return "WhereNotIn takes what WhereIn takes: for one value, use WhereNe"
	}

	return ""
}

// isOne reports whether t is certain to be the type of one value of a column: a number, a
// text, or a bool, or a pointer to one. A pointer to a list or a map isn't, nor is SQL.
func isOne(t types.Type) bool {
	if p, ok := t.Underlying().(*types.Pointer); ok {
		t = p.Elem()
	}
	b, ok := t.Underlying().(*types.Basic)

	return ok && b.Info()&types.IsConstType != 0
}

// Holds reports whether t is certain to be a list or a subquery that WhereIn takes. It
// is false for bytes, which WhereIn takes as a list of numbers.
func Holds(t types.Type) bool {
	switch t := t.Underlying().(type) {
	case *types.Slice:
		return !isByte(t.Elem())
	case *types.Array:
		return !isByte(t.Elem())
	}

	return isQuery(t)
}

func isByte(t types.Type) bool {
	b, ok := t.Underlying().(*types.Basic)

	return ok && b.Kind() == types.Uint8
}

// refused mirrors elements (db/expand.go:32), which takes a value whose kind
// is slice or array, and whereIn (db/query.go:668), which takes a *db.Query
// before it. It gives a refused value's type as %T prints it, and false when
// the framework takes the value, or when its type isn't known: it is an
// interface's or a type parameter's, or one that %T prints in a way
// schema.TypeString doesn't follow.
func refused(value types.TypeAndValue, subquery bool) (string, bool) {
	// A type parameter's underlying type is its constraint, an interface.
	switch value.Type.Underlying().(type) {
	case *types.Slice, *types.Array, *types.Interface:
		return "", false
	}
	if subquery && isQuery(value.Type) {
		return "", false
	}

	return schema.TypeString(value.Type), schema.TypeSpellable(value.Type)
}

// isQuery reports whether t is *db.Query itself, and not a type defined as it.
func isQuery(t types.Type) bool { return isPointerTo(t, call.DB, "Query") }

// isPointerTo reports whether t is a pointer to the type of that package and name itself.
func isPointerTo(t types.Type, pkg, name string) bool {
	p, ok := types.Unalias(t).(*types.Pointer)
	if !ok {
		return false
	}
	n, ok := types.Unalias(p.Elem()).(*types.Named)

	return ok && n.Obj().Name() == name && n.Obj().Pkg().Path() == pkg
}
