// Package notfound reports a comparison of the error of a query with
// sql.ErrNoRows by == or !=. A query that finds no row returns a
// *db.NotFoundError (db/scan.go:682, db/read.go:697, model/query.go:674),
// whose Is method matches sql.ErrNoRows for errors.Is alone (db/db.go:977). So
// == is false for a missing row, and != is true. Line numbers are those of
// go.laravel.com v0.5.0.
//
// An error is that of a query only when the code shows that each value it can
// have is one: a call of one of the functions of queries, or nil.
package notfound

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/buildssa"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/ssa"
)

// queries are the functions that return a *db.NotFoundError for a missing row,
// and run no code of the application that could return sql.ErrNoRows itself.
// model.Update and model.Delete run hooks, so they aren't here.
var queries = map[string]bool{
	"go.laravel.com/db.SelectOne":                    true,
	"go.laravel.com/db.SelectOneInto":                true,
	"(*go.laravel.com/db.DB).SelectOne":              true,
	"(*go.laravel.com/db.DB).SelectOneInto":          true,
	"(*go.laravel.com/db.Query).First":               true,
	"(*go.laravel.com/db.Query).FirstInto":           true,
	"(*go.laravel.com/db.Query).Find":                true,
	"(*go.laravel.com/db.Query).FindInto":            true,
	"(*go.laravel.com/db.Query).Sole":                true,
	"(*go.laravel.com/db.Query).SoleInto":            true,
	"(*go.laravel.com/db.Query).Value":               true,
	"go.laravel.com/model.Find":                      true,
	"go.laravel.com/model.FindMorph":                 true,
	"go.laravel.com/model.Fresh":                     true,
	"go.laravel.com/model.Refresh":                   true,
	"go.laravel.com/model.FromRoute":                 true,
	"go.laravel.com/model.FromRouteBy":               true,
	"(*go.laravel.com/model.Builder[T]).Find":        true,
	"(*go.laravel.com/model.Builder[T]).First":       true,
	"(*go.laravel.com/model.Builder[T]).Sole":        true,
	"(*go.laravel.com/model.Builder[T]).Value":       true,
	"(*go.laravel.com/model.Builder[T]).FromRoute":   true,
	"(*go.laravel.com/model.Builder[T]).FromRouteBy": true,
}

// Run reports each such comparison.
func Run(pass *analysis.Pass) {
	// written has the operand that isn't sql.ErrNoRows of each comparison that
	// the code writes as one, by the place of its operator.
	written := map[token.Pos]string{}
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.BinaryExpr)(nil)}, func(n ast.Node) {
		compare := n.(*ast.BinaryExpr)
		other := compare.X
		if isErrNoRows(pass.TypesInfo, compare.X) {
			other = compare.Y
		}
		written[compare.OpPos] = types.ExprString(other)
	})
	for _, fn := range pass.ResultOf[buildssa.Analyzer].(*buildssa.SSA).SrcFuncs {
		for _, block := range fn.Blocks {
			for _, instr := range block.Instrs {
				if compare, ok := instr.(*ssa.BinOp); ok {
					check(pass, written, compare)
				}
			}
		}
	}
}

func isErrNoRows(info *types.Info, e ast.Expr) bool {
	sel, ok := ast.Unparen(e).(*ast.SelectorExpr)

	return ok && isSentinel(info.Uses[sel.Sel])
}

func isSentinel(o types.Object) bool {
	return o != nil && o.Pkg() != nil && o.Pkg().Path() == "database/sql" && o.Name() == "ErrNoRows"
}

// check reports compare when it is such a comparison.
func check(pass *analysis.Pass, written map[token.Pos]string, compare *ssa.BinOp) {
	if compare.Op != token.EQL && compare.Op != token.NEQ {
		return
	}
	other := compare.X
	if loadsSentinel(other) {
		other = compare.Y
	} else if !loadsSentinel(compare.Y) {
		return
	}
	// A test may show that the two differ.
	if strings.HasSuffix(pass.Fset.Position(compare.Pos()).Filename, "_test.go") {
		return
	}
	query, ok := source(other, map[ssa.Value]bool{})
	if !ok || query == "" {
		return
	}
	cause := "since " + query + " returns a *db.NotFoundError, not sql.ErrNoRows itself"
	name, binary := written[compare.Pos()]
	switch {
	case !binary:
		pass.Reportf(compare.Pos(), "this case never matches a missing row, %s: use case errors.Is(err, sql.ErrNoRows) in a switch without a value", cause)
	case compare.Op == token.EQL:
		pass.Reportf(compare.Pos(), "this never matches a missing row, %s: use errors.Is(%s, sql.ErrNoRows)", cause, name)
	default:
		pass.Reportf(compare.Pos(), "this is true for a missing row too, %s: use !errors.Is(%s, sql.ErrNoRows)", cause, name)
	}
}

func loadsSentinel(v ssa.Value) bool {
	load, ok := v.(*ssa.UnOp)
	if !ok || load.Op != token.MUL {
		return false
	}
	global, ok := load.X.(*ssa.Global)

	return ok && isSentinel(global.Object())
}

// source reports whether every value that v can have is nil or the error of one
// of queries, and names one of those. A phi that leads back to itself adds
// nothing.
func source(v ssa.Value, seen map[ssa.Value]bool) (query string, ok bool) {
	switch v := v.(type) {
	case *ssa.Const:
		return "", v.IsNil()
	case *ssa.Extract:
		call, ok := v.Tuple.(*ssa.Call)
		if !ok {
			return "", false
		}

		return queried(call)
	case *ssa.Call:
		return queried(v)
	case *ssa.Phi:
		if seen[v] {
			return "", true
		}
		seen[v] = true
		for _, edge := range v.Edges {
			from, ok := source(edge, seen)
			if !ok {
				return "", false
			}
			if query == "" {
				query = from
			}
		}

		return query, true
	}

	return "", false
}

// queried names the function of queries that call calls.
func queried(call *ssa.Call) (string, bool) {
	callee := call.Common().StaticCallee()
	if callee == nil {
		return "", false
	}
	if origin := callee.Origin(); origin != nil {
		callee = origin
	}
	fn, ok := callee.Object().(*types.Func)
	if !ok || !queries[fn.Origin().FullName()] {
		return "", false
	}
	if fn.Signature().Recv() != nil {
		return fn.Name(), true
	}

	return fn.Pkg().Name() + "." + fn.Name(), true
}
