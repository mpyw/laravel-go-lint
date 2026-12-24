// Package operator reports the constant operators that go.laravel.com/db's
// query builder refuses, such as "in" and "==", in calls of the methods of
// db.Query and of model.Builder, which passes its operators to a db.Query.
// The builder keeps the first error of its chain, and the method that runs
// the query returns it.
package operator

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/types"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/mpyw/laravel-go-lint/internal/database/call"
	"github.com/mpyw/laravel-go-lint/internal/database/list"
	"github.com/mpyw/laravel-go-lint/internal/hint"
	"github.com/mpyw/laravel-go-lint/internal/model/schema"
	"github.com/mpyw/laravel-go-lint/internal/model/tables"
)

// places holds, for each method that hands an argument to the framework's
// checkOperator, the place of that argument. TestPlacesAreTheFrameworks
// reads them from the framework's source.
var places = map[string]map[string]int{
	call.Query: {
		"Where": 1, "OrWhere": 1, "WhereColumn": 1, "WhereSub": 1,
		"WhereDate": 1, "WhereTime": 1, "WhereYear": 1, "WhereMonth": 1, "WhereDay": 1,
		"WhereJSONLength": 1, "Having": 1, "OrHaving": 1,
		"Join": 2, "LeftJoin": 2, "RightJoin": 2, "JoinSub": 3, "LeftJoinSub": 3,
	},
	call.Builder: {
		"Where": 1, "OrWhere": 1, "WhereColumn": 1, "WhereSub": 1,
		"WhereDate": 1, "WhereTime": 1, "WhereYear": 1, "WhereMonth": 1, "WhereDay": 1,
		"WhereJSONLength": 1, "Having": 1, "OrHaving": 1,
		"Join": 2, "LeftJoin": 2, "RightJoin": 2,
		"WhereRelation": 2, "OrWhereRelation": 2, "WhereDoesntHaveRelation": 2, "OrWhereDoesntHaveRelation": 2,
	},
}

// The framework's operators and words (db/query.go:425, :433), which
// TestCheckIsTheFrameworks reads from its source.
var operators = []string{"=", "<>", "!=", "<", "<=", ">", ">=", "like", "not like"}

const refusedFormat = "%q isn't an operator: use one of %s"

// refused mirrors checkOperator (db/query.go:427), which ignores case and
// the spaces around an operator.
func refused(operator string) bool {
	return !slices.Contains(operators, normal(operator))
}

func normal(operator string) string { return strings.ToLower(strings.TrimSpace(operator)) }

// methods are those that do what a refused operator means, by the method that is given
// it. No method ORs a list.
var methods = map[string]map[string]string{
	"Where":   {"in": "WhereIn", "not in": "WhereNotIn", "ilike": "WhereLike", "not ilike": "WhereNotLike"},
	"OrWhere": {"ilike": "OrWhereLike", "not ilike": "OrWhereNotLike"},
}

// instead is the hint that names the method to call with value, or "" when that method
// doesn't take it: WhereIn takes a list, and WhereLike a string.
func instead(method, operator string, value types.Type) string {
	operator = normal(operator)
	to, ok := methods[method][operator]
	switch {
	case !ok:
		return ""
	case !strings.HasSuffix(operator, "like"):
		if list.Holds(value) {
			return "use " + to + ", which takes no operator"
		}
	case types.Identical(value, types.Typ[types.String]):
		return "use " + to + ", with false to ignore case"
	}

	return ""
}

// Run reports each call that gives a constant operator the builder refuses.
//
// A method of db.Query checks its operator before anything else. A method
// of model.Builder first checks the names it is given, and panics on a
// wrong one, so a call of it is reported only when those checks pass.
func Run(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	reader := schema.NewReader(pass.ResultOf[tables.Analyzer].(tables.Tables).Lookup)
	in.Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		c := call.Of(pass.TypesInfo, n.(*ast.CallExpr))
		place, ok := places[c.Owner][c.Name]
		// The arguments may be one call of several results, as in
		// Where(condition()).
		if !ok || place >= len(c.Args) {
			return
		}
		value := pass.TypesInfo.Types[c.Args[place]].Value
		if value == nil || !refused(constant.StringVal(value)) || !c.ReachesQuery(pass, reader) {
			return
		}
		operator := constant.StringVal(value)
		words := fmt.Sprintf(refusedFormat, operator, strings.Join(operators, ", "))
		pass.ReportRangef(c.Args[place], "%s", hint.Add(words, instead(c.Name, operator, pass.TypesInfo.TypeOf(c.Args[len(c.Args)-1]))))
	})
}
