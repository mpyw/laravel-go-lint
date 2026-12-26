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
// add the key again, which is right: "key and a or b and key". All are left alone. So is
// each value that isn't a constant: the parent's own may get to a variable in more ways
// than can be followed, and "or the posts called as the user is" is right.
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
	in.Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		last := n.(*ast.CallExpr)
		links, ok := chain(pass.TypesInfo, last)
		// The rest of the chain, or other code, may add a condition to a query.
		if !ok || queries(pass.TypesInfo.TypeOf(last)) {
			return
		}
		if or := widening(pass.TypesInfo, links); or != nil {
			pass.ReportRangef(or.Selector, report, or.Name)
		}
	})
}

// widening returns the first Or method of links, a whole chain, that stands beside the
// relationship's key and another condition. It returns nil when that Or, or a condition of
// the chain after it, may be about the key or the parent.
func widening(info *types.Info, links []call.Call) *call.Call {
	var or *call.Call
	conditioned := false
	for i, link := range links {
		if or == nil && conditioned && ors[link.Name] {
			or = &links[i]
		}
		conditioned = conditioned || conditions(link.Name)
		// A join or a having is about every row, wherever it stands.
		switch every := strings.Contains(link.Name, "Having"); {
		case strings.HasSuffix(link.Name, "JoinOn"):
			return nil
		case (or != nil || every) && filters(link.Name) && !allPlain(info, link):
			return nil
		}
	}

	return or
}

// chain reads e, a query, as the calls of model.Builder's methods on what
// model.Related gives, in their order, and gives false for any other query.
func chain(info *types.Info, e ast.Expr) (links []call.Call, ok bool) {
	for {
		expr, isCall := ast.Unparen(e).(*ast.CallExpr)
		if !isCall {
			return nil, false
		}
		c := call.Of(info, expr)
		switch {
		case c.Owner == call.Builder:
			links = append(links, c)
			e = c.Receiver
		case c.Owner == call.Model && c.Name == "Related":
			slices.Reverse(links)

			return links, true
		default:
			return nil, false
		}
	}
}

// plain reports whether e, which a condition is given, is certain to have nothing of the
// parent and to name no key: a constant, or a function written there that adds only such
// conditions. A variable is never certain, not even a parameter, since a caller may give
// it the parent's value.
func plain(info *types.Info, e ast.Expr) bool {
	if literal, ok := ast.Unparen(e).(*ast.FuncLit); ok {
		return groups(info, literal)
	}
	value := info.Types[e].Value
	if value == nil || value.Kind() == constant.String && keyed(constant.StringVal(value)) {
		return false
	}

	// A constant called ownerID.
	return !slices.ContainsFunc(slices.Collect(ast.Preorder(e)), func(n ast.Node) bool {
		id, ok := n.(*ast.Ident)

		return ok && identifies(id.Name)
	})
}

// groups reports whether literal, the function of a group or a relationship, only returns
// its query with plain conditions, and with one at least.
func groups(info *types.Info, literal *ast.FuncLit) bool {
	if len(literal.Body.List) != 1 {
		return false
	}
	result, ok := literal.Body.List[0].(*ast.ReturnStmt)
	if !ok || len(result.Results) != 1 {
		return false
	}
	e, conditioned := result.Results[0], false
	for {
		expr, ok := ast.Unparen(e).(*ast.CallExpr)
		if !ok {
			break
		}
		c := call.Of(info, expr)
		if c.Owner != call.Builder || !allPlain(info, c) {
			return false
		}
		conditioned = conditioned || conditions(c.Name)
		e = c.Receiver
	}
	query, ok := ast.Unparen(e).(*ast.Ident)

	return ok && conditioned && info.Uses[query].Pos() >= literal.Pos() && info.Uses[query].Pos() < literal.Body.Pos()
}

func allPlain(info *types.Info, c call.Call) bool {
	return !slices.ContainsFunc(c.Args, func(arg ast.Expr) bool { return !plain(info, arg) })
}

// queries reports whether t is a *model.Builder or a *db.Query.
func queries(t types.Type) bool {
	name, _, _ := strings.Cut(types.TypeString(t, nil), "[")

	return name == "*"+call.Model+".Builder" || name == "*"+call.DB+".Query"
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
