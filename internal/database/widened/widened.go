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
	f := &flow{info: pass.TypesInfo, from: sources(pass.TypesInfo, in)}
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
			if conditioned && f.widens(link, parent) {
				// The chain has its report.
				return
			}
			conditioned = conditioned || conditions(link.Name)
		}
		if conditioned && f.widens(c, parent) {
			pass.ReportRangef(c.Selector, report, c.Name)
		}
	})
}

// chain reads e, a query, as the calls of model.Builder's methods on what
// model.Related gives, in their order. It also gives the parent's model, and false
// for any other query.
func chain(info *types.Info, e ast.Expr) (links []call.Call, parent types.Type, ok bool) {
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

			return links, pointed(info.TypeOf(c.Args[0])), true
		default:
			return nil, nil, false
		}
	}
}

// pointed is the type that t points to, or t when it is no pointer.
func pointed(t types.Type) types.Type {
	if pointer, ok := types.Unalias(t).(*types.Pointer); ok {
		return pointer.Elem()
	}

	return t
}

// root is the variable that e, such as post.Title, *title, or names[0], is a part of.
func root(info *types.Info, e ast.Expr) types.Object {
	switch e := ast.Unparen(e).(type) {
	case *ast.StarExpr:
		return root(info, e.X)
	case *ast.SelectorExpr:
		return root(info, e.X)
	case *ast.IndexExpr:
		return root(info, e.X)
	case *ast.Ident:
		return info.ObjectOf(e)
	}

	return nil
}

// A flow follows where the values of the package's variables come from.
type flow struct {
	info *types.Info
	// from holds, for each variable, what is assigned or sent to it, or to a part of it.
	from map[types.Object][]ast.Expr
}

// sources reads what the package gives its variables.
func sources(info *types.Info, in *inspector.Inspector) map[types.Object][]ast.Expr {
	from := map[types.Object][]ast.Expr{}
	add := func(to ast.Expr, values ...ast.Expr) {
		if v := root(info, to); v != nil {
			from[v] = append(from[v], values...)
		}
	}
	in.Preorder([]ast.Node{(*ast.AssignStmt)(nil), (*ast.ValueSpec)(nil), (*ast.RangeStmt)(nil), (*ast.SendStmt)(nil)}, func(n ast.Node) {
		switch n := n.(type) {
		case *ast.AssignStmt:
			for i, to := range n.Lhs {
				// One value of several results gives each.
				add(to, n.Rhs[min(i, len(n.Rhs)-1)])
			}
		case *ast.ValueSpec:
			for i, name := range n.Names {
				if len(n.Values) > 0 {
					add(name, n.Values[min(i, len(n.Values)-1)])
				}
			}
		case *ast.RangeStmt:
			for _, to := range []ast.Expr{n.Key, n.Value} {
				if to != nil {
					add(to, n.X)
				}
			}
		case *ast.SendStmt:
			add(n.Chan, n.Value)
		}
	})

	return from
}

// widens reports whether c is an Or method that isn't known to widen on purpose:
// what it is given first is written out, and nothing of it names a key, or comes
// from a model of the parent's type.
func (f *flow) widens(c call.Call, parent types.Type) bool {
	seen := map[types.Object]bool{}

	return ors[c.Name] && written(f.info, c.Args[0]) && !slices.ContainsFunc(c.Args, func(arg ast.Expr) bool {
		return f.deliberate(arg, parent, seen)
	})
}

// written reports whether e is a constant, or a function written there.
func written(info *types.Info, e ast.Expr) bool {
	_, literal := ast.Unparen(e).(*ast.FuncLit)

	return literal || info.Types[e].Value != nil
}

// deliberate reports whether code, an argument of an Or method, may add the
// relationship's key, or one like it: it uses a value of the parent's model, or of
// another of its type, since the parent may have any name, or names a key, or gives
// the query of a function written there to code that isn't read.
func (f *flow) deliberate(code ast.Expr, parent types.Type, seen map[types.Object]bool) bool {
	found := false
	ast.Inspect(code, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.Ident:
			v := f.info.Uses[n]
			if v == nil || seen[v] {
				break
			}
			seen[v] = true
			found = found || slices.ContainsFunc(f.from[v], func(value ast.Expr) bool {
				return f.deliberate(value, parent, seen)
			})
		case *ast.CallExpr:
			switch c := call.Of(f.info, n); {
			case c.Owner == call.Builder:
				found = found || len(c.Args) > 0 && !written(f.info, c.Args[0])
			case builds(f.info.TypeOf(n)):
				found = true
			}
		}
		if e, ok := n.(ast.Expr); ok {
			// A package's name and the like have no type.
			if t := f.info.TypeOf(e); t != nil {
				found = found || types.Identical(pointed(t), parent)
			}
			if v := f.info.Types[e].Value; v != nil && v.Kind() == constant.String {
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
