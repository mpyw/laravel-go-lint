// Package operator reports the constant operators that go.laravel.com/db's
// query builder refuses, such as "in" and "==", in calls of the methods of
// db.Query and of model.Builder, which passes its operators to a db.Query.
// The builder keeps the first error of its chain, and the method that runs
// the query returns it.
package operator

import (
	"go/ast"
	"go/constant"
	"go/types"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/model/calls"
	"github.com/mpyw/laravel-go-lint/internal/model/check"
	"github.com/mpyw/laravel-go-lint/internal/model/schema"
	"github.com/mpyw/laravel-go-lint/internal/model/tables"
)

// The receivers whose methods take an operator, as types.Func.FullName
// writes them.
const (
	query   = "(*go.laravel.com/db.Query)"
	builder = "(*go.laravel.com/model.Builder[T])"
)

// places holds, for each method that hands an argument to the framework's
// checkOperator, the place of that argument. TestPlacesAreTheFrameworks
// reads them from the framework's source.
var places = map[string]map[string]int{
	query: {
		"Where": 1, "OrWhere": 1, "WhereColumn": 1, "WhereSub": 1,
		"WhereDate": 1, "WhereTime": 1, "WhereYear": 1, "WhereMonth": 1, "WhereDay": 1,
		"WhereJSONLength": 1, "Having": 1, "OrHaving": 1,
		"Join": 2, "LeftJoin": 2, "RightJoin": 2, "JoinSub": 3, "LeftJoinSub": 3,
	},
	builder: {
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
	return !slices.Contains(operators, strings.ToLower(strings.TrimSpace(operator)))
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
		call := n.(*ast.CallExpr)
		fn := typeutil.StaticCallee(pass.TypesInfo, call)
		if fn == nil {
			return
		}
		receiver := strings.TrimSuffix(fn.Origin().FullName(), "."+fn.Name())
		place, ok := places[receiver][fn.Name()]
		if !ok {
			return
		}
		args := call.Args
		if takesReceiver(pass.TypesInfo, call) {
			args = args[1:]
		}
		// The arguments may be one call of several results, as in
		// Where(condition()).
		if place >= len(args) {
			return
		}
		value := pass.TypesInfo.Types[args[place]].Value
		if value == nil || !refused(constant.StringVal(value)) {
			return
		}
		if receiver == builder && !namesPass(pass, reader, call, fn) {
			return
		}
		pass.ReportRangef(args[place], refusedFormat, constant.StringVal(value), strings.Join(operators, ", "))
	})
}

// takesReceiver reports whether call calls a method expression, such as
// (*db.Query).Where, whose first argument is the receiver.
func takesReceiver(info *types.Info, call *ast.CallExpr) bool {
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok {
		return false
	}
	s, ok := info.Selections[sel]

	return ok && s.Kind() == types.MethodExpr
}

// namesPass reports whether the framework is known to reach the operator of
// call, a call of the Builder method fn, past the names that call gives.
func namesPass(pass *analysis.Pass, reader *schema.Reader, call *ast.CallExpr, fn *types.Func) bool {
	c := calls.Of(pass.TypesInfo, call)[0]
	if c.Spec == nil {
		// Having, OrHaving, and WhereSub check no name.
		return true
	}
	// The method's own receiver gives the model, also when the Builder is
	// embedded in the type that the call selects the method from.
	c.Model = fn.Signature().Recv().Type().(*types.Pointer).Elem().(*types.Named).TypeArgs().At(0)

	return check.Passes(pass, reader, c)
}
