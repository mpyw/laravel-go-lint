// Package write reports the updates and deletes that go.laravel.com/db
// refuses for what their query holds, such as
// db.Table("jobs").OrderBy("id").Limit(10).Delete(ctx): a query with joins,
// groups, an order, or a limit, and one that reads a subquery. It replays the
// query's calls from db.Table, db.TableSub, or model.Query, with a table of what
// each method adds and clears, and is silent when it can't follow one of them. The
// method that writes returns the error, and runs no statement.
package write

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/mpyw/laravel-go-lint/internal/database/call"
	"github.com/mpyw/laravel-go-lint/internal/hint"
	"github.com/mpyw/laravel-go-lint/internal/model/schema"
	"github.com/mpyw/laravel-go-lint/internal/model/tables"
)

// A clause is a set of the parts of a query that an update or delete can't
// have (db/write.go:638).
type clause uint8

const (
	joins clause = 1 << iota
	groups
	havings
	orders
	limit
	offset
)

// An effect is what a method of db.Query does to the clauses of the query
// that it returns. It clears some, then adds some.
type effect struct {
	adds, clears clause
	// least is how many arguments a method that takes a list of values, and
	// adds nothing for an empty one, needs to add its clause. It is 0 for
	// any other method.
	least int
}

// effects holds the methods of db.Query that return its query with a change
// that is known. When and Scope aren't here, since a function of the caller's
// makes the query that they return. Offset replaces the offset, and added
// reads whether the new one is a clause. TestEffectsAreTheFrameworks reads
// them from the framework's source. A method of model.Builder with one of these
// names has the same effect, but for Select, as TestAModelsBuilderDoesTheSame
// holds.
var effects = map[string]effect{
	"Join": {adds: joins}, "LeftJoin": {adds: joins}, "RightJoin": {adds: joins}, "CrossJoin": {adds: joins},
	"JoinOn": {adds: joins}, "LeftJoinOn": {adds: joins}, "RightJoinOn": {adds: joins},
	"JoinSub": {adds: joins}, "JoinSubOn": {adds: joins}, "LeftJoinSub": {adds: joins},

	"GroupBy": {adds: groups, least: 1},
	"Having":  {adds: havings}, "OrHaving": {adds: havings}, "HavingRaw": {adds: havings},

	"OrderBy": {adds: orders}, "OrderByDesc": {adds: orders}, "OrderByDirection": {adds: orders},
	"OrderBySub": {adds: orders}, "OrderBySubDesc": {adds: orders}, "OrderByRaw": {adds: orders},
	"OrderByRelevance": {adds: orders}, "OrderByVectorDistance": {adds: orders}, "WhereVectorSimilarTo": {adds: orders},
	"Latest": {adds: orders}, "Oldest": {adds: orders}, "InRandomOrder": {adds: orders},
	"InOrderOf": {adds: orders, least: 2},
	"Reorder":   {clears: orders},

	"Limit": {adds: limit}, "WithoutLimit": {clears: limit},
	"ForPage": {adds: limit, clears: offset}, "Offset": {clears: offset},

	"On": {}, "Select": {}, "Reselect": {}, "SelectRaw": {}, "SelectSub": {}, "SelectExists": {}, "Distinct": {},
	"LimitPer": {}, "LockForUpdate": {}, "LockForNoKeyUpdate": {}, "LockOnly": {}, "SharedLock": {}, "SkipLocked": {}, "NoWait": {}, "Union": {}, "UnionAll": {},

	"Where": {}, "WhereEq": {}, "WhereEqIf": {}, "WhereNe": {}, "WhereGt": {}, "WhereGe": {}, "WhereLt": {}, "WhereLe": {},
	"OrWhere": {}, "OrWhereEq": {}, "OrWhereNe": {}, "OrWhereGt": {}, "OrWhereGe": {}, "OrWhereLt": {}, "OrWhereLe": {},
	"WhereGroup": {}, "OrWhereGroup": {}, "WhereGroupOn": {}, "WhereRaw": {}, "OrWhereRaw": {},
	"WhereIn": {}, "WhereNotIn": {}, "WhereNull": {}, "WhereNotNull": {}, "WhereBetween": {}, "WhereColumn": {},
	"WhereExists": {}, "WhereNotExists": {}, "WhereSub": {}, "WhereDistinctFrom": {}, "WhereNotDistinctFrom": {},
	"WhereContains": {}, "WhereContainsIf": {}, "WhereLike": {}, "OrWhereLike": {}, "WhereNotLike": {}, "OrWhereNotLike": {},
	"WherePast": {}, "WhereNowOrPast": {}, "WhereFuture": {}, "WhereNowOrFuture": {},
	"WhereToday": {}, "WhereBeforeToday": {}, "WhereTodayOrBefore": {}, "WhereAfterToday": {}, "WhereTodayOrAfter": {},
	"WhereDate": {}, "WhereTime": {}, "WhereYear": {}, "WhereMonth": {}, "WhereDay": {},
	"WhereJSONContains": {}, "WhereJSONDoesntContain": {}, "WhereJSONContainsKey": {}, "WhereJSONDoesntContainKey": {},
	"WhereJSONLength": {}, "WhereFullText": {},
}

// added gives the clauses that c, whose effect is e, is known to add.
func (e effect) added(info *types.Info, c call.Call) clause {
	if c.Name == "Offset" {
		if v := info.Types[c.Args[0]].Value; v != nil && constant.Sign(v) > 0 {
			return offset
		}
	}
	if e.least > 0 && (len(c.Args) < e.least || c.Spread()) {
		return 0
	}

	return e.adds
}

// none is the place of the values of a write that takes none.
const none = -1

// writes holds, for each method of db.Query that always ends in the check of
// the clauses, the place of its values among its arguments. UpdateOrInsert
// isn't here, since it ends there only when it finds a row. model.Builder has
// some of them, with the values in the same place.
// TestWritesAreTheFrameworks reads them from the framework's source.
var writes = map[string]int{
	"Update": 1, "UpdateReturning": 1, "UpdateReturningInto": 2, "UpdateFrom": 3,
	"Increment": none, "Decrement": none,
	"Delete": none, "DeleteReturning": none, "DeleteReturningInto": none,
}

// The framework's words (db/write.go:639, :670), with the alias of the
// subquery. TestCheckIsTheFrameworks reads them from its source.
const (
	clausesWords   = `an update or delete can't have joins, groups, an order, or a limit: filter by a subquery instead, such as WhereIn("id", subquery)`
	subqueryFormat = "the query reads the subquery %s, so it can't insert, update, or delete rows"
)

// tableHint follows subqueryFormat, which doesn't say what can write.
const tableHint = "write to a table with db.Table, and filter it by a subquery"

// Run reports each update and delete that the framework refuses for its
// query. An update without values does nothing, or fails in words of its own,
// so one is reported only when its values are known to hold one.
func Run(pass *analysis.Pass) {
	r := reader{pass, schema.NewReader(pass.ResultOf[tables.Analyzer].(tables.Tables).Lookup)}
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		c := call.Of(pass.TypesInfo, n.(*ast.CallExpr))
		values, ok := writes[c.Name]
		if !ok {
			return
		}
		// A method called on a chain is the builder's own, whatever its name.
		q, ok := r.read(c.Receiver)
		if !ok {
			return
		}
		// The arguments may be one call of several results.
		if values != none && (values >= len(c.Args) || !hold(pass.TypesInfo, c.Args[values])) {
			return
		}
		// A model's builder panics first on a column that the model lacks.
		if !c.ReachesQuery(pass, r.models) {
			return
		}
		// The framework looks for a subquery first.
		if q.subquery {
			if q.alias != nil {
				pass.ReportRangef(c.Selector, "%s", hint.Add(fmt.Sprintf(subqueryFormat, constant.StringVal(q.alias)), tableHint))
			}
			return
		}
		if q.clauses != 0 {
			pass.ReportRangef(c.Selector, clausesWords)
		}
	})
}

// A query is what is known of a db.Query.
type query struct {
	// clauses are those that it is known to have.
	clauses clause
	// subquery is whether db.TableSub started it, and alias the alias it
	// was given, or nil when that isn't a constant.
	subquery bool
	alias    constant.Value
}

// A reader replays the calls that make a query.
type reader struct {
	pass   *analysis.Pass
	models *schema.Reader
}

// read replays the calls that make the query e, from db.Table, db.TableSub, or
// model.Query on. It gives false when e isn't written as such a chain, when a
// method in it has no known effect, or when a model's builder may panic there.
func (r reader) read(e ast.Expr) (query, bool) {
	info := r.pass.TypesInfo
	expr, ok := ast.Unparen(e).(*ast.CallExpr)
	if !ok {
		return query{}, false
	}
	c := call.Of(info, expr)
	switch c.Owner {
	case call.DB:
		q := query{subquery: c.Name == "TableSub"}
		if q.subquery && len(c.Args) == 2 {
			q.alias = info.Types[c.Args[1]].Value
		}

		return q, q.subquery || c.Name == "Table"
	case call.Model:
		return query{}, c.Name == "Query" && c.ReachesQuery(r.pass, r.models)
	case call.Query, call.Builder:
		does, known := effects[c.Name]
		// Select of a model's union reads it as a subquery.
		if !known || c.Owner == call.Builder && c.Name == "Select" {
			return query{}, false
		}
		q, ok := r.read(c.Receiver)
		if !ok || !c.ReachesQuery(r.pass, r.models) {
			return query{}, false
		}
		q.clauses = q.clauses&^does.clears | does.added(info, c)

		return q, true
	}

	return query{}, false
}

// optional is the interface of a value that an update leaves out when it is
// absent, as a validation.Sometimes is (db/write.go:789).
var optional = types.NewInterfaceType([]*types.Func{
	types.NewFunc(token.NoPos, nil, "OptionalValue", types.NewSignatureType(nil, nil, nil, nil, types.NewTuple(
		types.NewVar(token.NoPos, nil, "", types.Universe.Lookup("any").Type()),
		types.NewVar(token.NoPos, nil, "", types.Typ[types.Bool]),
	), false)),
}, nil).Complete()

// hold reports whether e is a literal of values, one of which the update is
// known to keep. One of an interface's type may hold a value that it leaves
// out.
func hold(info *types.Info, e ast.Expr) bool {
	lit, ok := ast.Unparen(e).(*ast.CompositeLit)

	return ok && slices.ContainsFunc(lit.Elts, func(elt ast.Expr) bool {
		t := info.TypeOf(elt.(*ast.KeyValueExpr).Value)

		return !types.IsInterface(t) && !types.Implements(t, optional)
	})
}
