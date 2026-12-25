// Package widened reports a condition joined with or that reaches past the
// relationship that a query starts from, such as
// model.Related[Post](&user).WhereGt("votes", 100).OrWhereEq("title", "Hello").
// Related adds the relationship's key as a plain condition (model/relation.go:1094),
// and an Or method joins at the same level (db/query.go:453), so the query matches
// the rows of other parents. Nothing fails. Line numbers are those of go.laravel.com
// v0.5.0.
//
// An Or method with nothing but the key before it can only mean "these or those",
// and one that names a key or the parent may mean to widen. A condition after it may
// add the key again, which is right: "key and a or b and key". All are left alone.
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

// filters reports whether name, a method of model.Builder, may add a condition, as
// Where, OrHas, Having, and Scope do.
func filters(name string) bool {
	name = strings.TrimPrefix(name, "Or")

	return name == "Scope" || name == "When" || slices.ContainsFunc([]string{"Where", "Has", "DoesntHave", "Having"}, func(prefix string) bool {
		return strings.HasPrefix(name, prefix)
	})
}

const report = "%s can match rows of other parents, since it joins with or beside the key that model.Related adds: " +
	"put only the alternatives, with every Or method, in a WhereGroup, and leave the conditions that every row must meet outside it"

// Run reports the first such Or method of each chain that starts at model.Related.
func Run(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	f := &flow{info: pass.TypesInfo, from: sources(pass.TypesInfo, in)}
	in.Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		last := n.(*ast.CallExpr)
		links, parent, ok := chain(pass.TypesInfo, last)
		// The rest of the chain, or other code, may add a condition to a query.
		if !ok || queries(pass.TypesInfo.TypeOf(last)) {
			return
		}
		if or := f.widening(links, parent); or != nil {
			pass.ReportRangef(or.Selector, report, or.Name)
		}
	})
}

// widening returns the first Or method of links, a whole chain, that stands beside the
// key of parent and another condition. It returns nil when that Or, or a condition of
// the chain after it, may be about the key.
func (f *flow) widening(links []call.Call, parent types.Type) *call.Call {
	var or *call.Call
	conditioned := false
	seen := map[types.Object]bool{}
	for i, link := range links {
		if or == nil && conditioned && ors[link.Name] {
			or = &links[i]
		}
		conditioned = conditioned || conditions(link.Name)
		// A join or a having is about every row, wherever it stands.
		switch every := strings.Contains(link.Name, "Having"); {
		case strings.HasSuffix(link.Name, "JoinOn"):
			return nil
		case (or != nil || every) && filters(link.Name) && f.keys(link, parent, seen):
			return nil
		}
	}

	return or
}

// chain reads e, a query, as the calls of model.Builder's methods on what
// model.Related gives, in their order. It also gives the parent's model, and
// false for any other query.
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

// keys reports whether c, which adds a condition, may be about the relationship's key:
// what it is given first isn't written out, or something of it names a key, or comes
// from a model of the parent's type.
func (f *flow) keys(c call.Call, parent types.Type, seen map[types.Object]bool) bool {
	return !written(f.info, c.Args[0]) || slices.ContainsFunc(c.Args, func(arg ast.Expr) bool {
		return f.deliberate(arg, parent, seen)
	})
}

// written reports whether e is a constant, or a function written there.
func written(info *types.Info, e ast.Expr) bool {
	_, literal := ast.Unparen(e).(*ast.FuncLit)

	return literal || info.Types[e].Value != nil
}

// deliberate reports whether code, an argument of a condition, may add the
// relationship's key, or one like it: it uses a value of the parent's model, or of
// another of its type, since the parent may have any name, or names a key, or gives
// the query of a function written there to code that isn't read.
func (f *flow) deliberate(code ast.Expr, parent types.Type, seen map[types.Object]bool) bool {
	found := false
	ast.Inspect(code, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.Ident:
			// A value called userID, or given by auth.ID.
			found = found || identifies(n.Name)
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
			case queries(f.info.TypeOf(n)):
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

// queries reports whether t is a *model.Builder or a *db.Query.
func queries(t types.Type) bool {
	pointer, ok := types.Unalias(t).(*types.Pointer)
	if !ok {
		return false
	}
	named, ok := types.Unalias(pointer.Elem()).(*types.Named)
	if !ok || named.Obj().Pkg() == nil {
		return false
	}
	name := named.Obj().Pkg().Path() + "." + named.Obj().Name()

	return name == call.Model+".Builder" || name == call.DB+".Query"
}

// holders are columns that hold a user or a group of users without saying so by an _id.
var holders = []string{
	"account", "assignee", "author", "company", "creator", "editor", "member", "organization",
	"owner", "reviewer", "team", "tenant", "user", "workspace",
}

// keyed reports whether text, such as a column or raw SQL, names a column that may
// be a key or hold a user, such as user_id, assigned_to, created_by, and owner.
func keyed(text string) bool {
	words := strings.FieldsFunc(text, func(r rune) bool {
		return r != '_' && !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})

	return slices.ContainsFunc(words, func(word string) bool {
		lower := strings.ToLower(word)

		return identifies(word) || slices.Contains(holders, lower) || slices.ContainsFunc([]string{"_id", "_uuid", "_by", "_to"}, func(suffix string) bool {
			return strings.HasSuffix(lower, suffix)
		})
	})
}

// identifies reports whether name, of a column, a variable, a field, or a function,
// says that it is an ID or a list of them, as id, userID, and teamIDs do.
func identifies(name string) bool {
	name = strings.TrimSuffix(name, "s")

	return strings.EqualFold(name, "id") || strings.HasSuffix(name, "ID") || strings.HasSuffix(name, "Id")
}
