// Package widened reports a condition joined with or that reaches past the
// relationship that a query starts from, such as
// model.Related[Post](&user).WhereGt("votes", 100).OrWhereEq("title", "Hello").
// Related adds the relationship's key as a plain condition (model/relation.go:1094),
// and an Or method joins at the same level (db/query.go:453), so the query matches
// the rows of other parents. Nothing fails. Line numbers are those of go.laravel.com
// v0.5.0.
//
// An Or method with nothing but the key before it can only mean "these or those",
// and one that names a key or the parent may mean to widen. Both are left alone.
package widened

import (
	"go/ast"
	"go/constant"
	"go/types"
	"slices"
	"strings"
	"unicode"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/mpyw/laravel-go-lint/internal/database/call"
)

// ors are the methods of model.Builder that join a condition with or, but for
// OrWhereBelongsTo, which widens on purpose, and OrHaving, which adds no where.
// TestOrsAreTheFrameworks holds them to the framework's source.
var ors = map[string]bool{
	"OrWhere": true, "OrWhereEq": true, "OrWhereNe": true, "OrWhereGt": true, "OrWhereGe": true,
	"OrWhereLt": true, "OrWhereLe": true, "OrWhereGroup": true, "OrWhereRaw": true,
	"OrWhereLike": true, "OrWhereNotLike": true,
	"OrHas": true, "OrDoesntHave": true, "OrHasWhere": true, "OrDoesntHaveWhere": true,
	"OrWhereRelation": true, "OrWhereRelationEq": true,
	"OrWhereDoesntHaveRelation": true, "OrWhereDoesntHaveRelationEq": true,
}

// conditional are the methods that look like a condition and may add none: two
// ask a condition of their own, and the function of a group may add nothing.
var conditional = []string{"WhereEqIf", "WhereContainsIf", "WhereGroup"}

// conditions reports whether name, a method of model.Builder, always adds a condition
// with and.
func conditions(name string) bool {
	return (strings.HasPrefix(name, "Where") || strings.HasPrefix(name, "Has") || strings.HasPrefix(name, "DoesntHave")) &&
		!slices.Contains(conditional, name)
}

const report = "%s can match rows of other parents, since it joins with or beside the key that model.Related adds: put the conditions after model.Related in a WhereGroup"

// Run reports the first such Or method of each chain that starts at model.Related.
func Run(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		c := call.Of(pass.TypesInfo, n.(*ast.CallExpr))
		if c.Owner != call.Builder || !ors[c.Name] {
			return
		}
		links, parent, ok := chain(pass.TypesInfo, c.Receiver)
		if !ok {
			return
		}
		conditioned := false
		for _, link := range links {
			if conditioned && widens(pass.TypesInfo, link, parent) {
				// The chain has its report.
				return
			}
			conditioned = conditioned || conditions(link.Name)
		}
		if conditioned && widens(pass.TypesInfo, c, parent) {
			pass.ReportRangef(c.Selector, report, c.Name)
		}
	})
}

// chain reads e, a query, as the calls of model.Builder's methods on what
// model.Related gives, in their order. It also gives the parent's variable, or nil
// when the parent isn't one, and false for any other query.
func chain(info *types.Info, e ast.Expr) (links []call.Call, parent types.Object, ok bool) {
	for {
		expr, isCall := ast.Unparen(e).(*ast.CallExpr)
		if !isCall {
			return nil, nil, false
		}
		c := call.Of(info, expr)
		switch {
		case c.Owner == call.Builder:
			links = append(links, c)
			e = c.Receiver
		case c.Owner == call.Model && c.Name == "Related":
			slices.Reverse(links)

			return links, root(info, c.Args[0]), true
		default:
			return nil, nil, false
		}
	}
}

// root is the variable that e, such as &user or post.User, starts at.
func root(info *types.Info, e ast.Expr) types.Object {
	switch e := ast.Unparen(e).(type) {
	case *ast.UnaryExpr:
		return root(info, e.X)
	case *ast.StarExpr:
		return root(info, e.X)
	case *ast.SelectorExpr:
		return root(info, e.X)
	case *ast.Ident:
		return info.Uses[e]
	}

	return nil
}

// widens reports whether c is an Or method that isn't known to widen on purpose:
// what it is given first is written out, and nothing of it names a key, or the
// parent.
func widens(info *types.Info, c call.Call, parent types.Object) bool {
	return ors[c.Name] && written(info, c.Args[0]) && !slices.ContainsFunc(c.Args, func(arg ast.Expr) bool {
		return deliberate(info, arg, parent)
	})
}

// written reports whether e is a constant, or a function written there.
func written(info *types.Info, e ast.Expr) bool {
	_, literal := ast.Unparen(e).(*ast.FuncLit)

	return literal || info.Types[e].Value != nil
}

// deliberate reports whether code, an argument of an Or method, may add the
// relationship's key, or one like it: it uses the parent, names a key, or gives the
// query of a function written there to code that isn't read.
func deliberate(info *types.Info, code ast.Expr, parent types.Object) bool {
	found := false
	ast.Inspect(code, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.Ident:
			found = found || parent != nil && info.Uses[n] == parent
		case *ast.CallExpr:
			switch c := call.Of(info, n); {
			case c.Owner == call.Builder:
				found = found || strings.HasSuffix(c.Name, "BelongsTo") || len(c.Args) > 0 && !written(info, c.Args[0])
			case builds(info.TypeOf(n)):
				found = true
			}
		}
		if e, ok := n.(ast.Expr); ok {
			if v := info.Types[e].Value; v != nil && v.Kind() == constant.String {
				found = found || keyed(constant.StringVal(v))
			}
		}

		return !found
	})

	return found
}

// builds reports whether t is a *model.Builder.
func builds(t types.Type) bool {
	pointer, ok := types.Unalias(t).(*types.Pointer)
	if !ok {
		return false
	}
	named, ok := types.Unalias(pointer.Elem()).(*types.Named)

	return ok && named.Obj().Pkg() != nil && named.Obj().Pkg().Path() == call.Model && named.Obj().Name() == "Builder"
}

// keyed reports whether text, such as a column or raw SQL, names a column that may
// be a key: id, or one that ends in _id or _uuid.
func keyed(text string) bool {
	words := strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
		return r != '_' && !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})

	return slices.ContainsFunc(words, func(word string) bool {
		return word == "id" || strings.HasSuffix(word, "_id") || strings.HasSuffix(word, "_uuid")
	})
}
