// Package bound reports a slice that raw SQL binds to in (?), such as ids in
//
//	db.Select[User](ctx, "select * from users where id in (?)", ids)
//
// go.laravel.com/db binds each argument that isn't a db.Expr as one value
// (db/expand.go:162), so the query gets the slice, and not its items, which
// db.In gives it. The drivers of SQLite and MySQL refuse a slice. PostgreSQL's
// takes one only for a column that holds an array or JSON, and then compares the
// column with the whole slice.
//
// It also reports more values than the SQL has placeholders, as in
//
//	db.Select[User](ctx, "select * from users where id = ?", id, team)
//
// SQLite's driver doesn't count them, so it runs the query and drops the last
// values, or gives them to a later ? of the query. MySQL's and PostgreSQL's
// refuse it. PostgreSQL's takes some of the first arguments as options of the
// query, and not as values, so a call with such an option has no report.
package bound

import (
	"go/ast"
	"go/types"
	"regexp"
	"slices"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/mpyw/laravel-go-lint/internal/database/call"
	"github.com/mpyw/laravel-go-lint/internal/model/schema"
	"github.com/mpyw/laravel-go-lint/internal/queue/jobtype"
	"github.com/mpyw/laravel-go-lint/internal/typename"
)

// queries holds the place of the SQL among the arguments of each function and
// method that takes SQL and then the values of its placeholders.
// TestQueriesAreTheFrameworks reads them from the framework's source.
var queries = map[string]map[string]int{
	call.DB: {
		"Raw": 0, "Exec": 1, "Select": 1, "SelectOne": 1, "Cursor": 1,
		"SelectInto": 2, "SelectOneInto": 2, "SelectSets": 2,
	},
	call.Conn:    {"Exec": 1, "Select": 1, "SelectOne": 1, "SelectInto": 2, "SelectOneInto": 2, "SelectSets": 2},
	call.Query:   {"SelectRaw": 0, "WhereRaw": 0, "OrWhereRaw": 0, "HavingRaw": 0, "OrderByRaw": 0},
	call.Builder: {"WhereRaw": 0, "OrWhereRaw": 0, "HavingRaw": 0, "OrderByRaw": 0},
}

// format is in our words, since those of the failure are each driver's.
const format = "in (?) doesn't get the items of %[1]s, since db binds a %[2]s as one value: write db.In(%[1]s) instead of %[1]s"

const surplus = "SQLite drops %[1]s, or gives it to a later ? of the query, and other databases refuse the query, since this SQL has %[2]d ? outside quotes for %[3]d values: remove %[1]s, or write a ? for it"

// Run reports each slice that is the only value of an in (?), and each call
// with more values than placeholders.
func Run(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		c := call.Of(pass.TypesInfo, n.(*ast.CallExpr))
		place, ok := queries[c.Owner][c.Name]
		// One call may give all the arguments.
		if !ok || place >= len(c.Args) || c.Spread() {
			return
		}
		sql, ok := call.Text(pass.TypesInfo, c.Args[place])
		if !ok {
			return
		}
		args, lists := c.Args[place+1:], placeholders(sql)
		// An option leaves it unknown which value a placeholder gets.
		if slices.ContainsFunc(args, func(arg ast.Expr) bool { return isOption(pass.TypesInfo.TypeOf(arg)) }) {
			return
		}
		if len(args) > len(lists) && countable(sql) && bindable(pass.TypesInfo, args) {
			extra := args[len(lists)]
			pass.ReportRangef(extra, surplus, types.ExprString(ast.Unparen(extra)), len(lists), len(args))
		}
		// With another number of values, as when a comment holds a question mark,
		// it isn't known which value a placeholder gets.
		if len(args) != len(lists) {
			return
		}
		for i, arg := range args {
			t := pass.TypesInfo.TypeOf(arg)
			if !lists[i] || !isList(t) {
				continue
			}
			if message := schema.TypeWords(format, types.ExprString(ast.Unparen(arg)), t); message != "" {
				pass.ReportRangef(arg, "%s", message)
			}
		}
	})
}

var (
	opens  = regexp.MustCompile(`(?i)\bin\s*\(\s*$`)
	closes = regexp.MustCompile(`^\s*\)`)
)

// placeholders tells of each placeholder of sql whether it is alone in an in
// (?). It finds them as expand does (db/expand.go:162): not in quotes, and not as
// the ?? of an operator.
func placeholders(sql string) (lists []bool) {
	var quote byte
	for i := 0; i < len(sql); i++ {
		c := sql[i]
		switch {
		case quote != 0:
			if c == quote {
				quote = 0
			}
		case c == '\'' || c == '"' || c == '`':
			quote = c
		case c == '?' && i+1 < len(sql) && sql[i+1] == '?':
			i++
		case c == '?':
			lists = append(lists, opens.MatchString(sql[:i]) && closes.MatchString(sql[i+1:]))
		}
	}

	return lists
}

// unsure matches what may make a database count other placeholders than
// placeholders does: a comment, a numbered or a named parameter, the brackets
// that SQLite quotes a name with, the ?? that SQLite reads as a ?, and a
// backslash, which MySQL reads as an escape.
var unsure = regexp.MustCompile(`--|/\*|#|\?\?|\?[0-9]|[:@$\[\\]`)

// countable reports whether each database counts the placeholders of sql as
// placeholders does.
func countable(sql string) bool {
	return !unsure.MatchString(sql)
}

// bindable reports whether database/sql takes each of args for a value, so that
// a driver that doesn't count them runs the query. A db.Expr, which may hold
// placeholders of its own, isn't one, and neither is a value of an interface,
// which may hold one.
func bindable(info *types.Info, args []ast.Expr) bool {
	return !slices.ContainsFunc(args, func(arg ast.Expr) bool {
		return !isScalar(info.TypeOf(arg))
	})
}

// mode is a type of pgx, which the driver of PostgreSQL is.
const mode = "github.com/jackc/pgx/v5.QueryExecMode"

// isOption reports whether pgx may take a value of type t for an option of the
// query. It takes a QueryExecMode and a value with a RewriteQuery method from the
// front of the arguments (conn.go of pgx v5.12.0, in exec and Query). The other
// two that Query takes there, a slice and a map, aren't values to isScalar.
func isOption(t types.Type) bool {
	return typename.Is(t, mode) || jobtype.Method(t, "RewriteQuery") != nil
}

// isScalar reports whether database/sql takes a value of type t: a boolean, a
// number, a string, bytes, a time.Time, and a driver.Valuer.
func isScalar(t types.Type) bool {
	if basic, ok := t.Underlying().(*types.Basic); ok {
		return basic.Info()&(types.IsBoolean|types.IsInteger|types.IsFloat|types.IsString) != 0
	}

	return isBytes(t) || typename.Is(t, "time.Time") || isValuer(t)
}

// valuer is the method of a driver.Valuer.
const valuer = "Value"

// isValuer reports whether t has the method of a driver.Valuer.
func isValuer(t types.Type) bool {
	method := jobtype.Method(t, valuer)
	if method == nil {
		return false
	}
	signature := method.Signature()

	return signature.Params().Len() == 0 && signature.Results().Len() == 2 &&
		typename.Is(signature.Results().At(0).Type(), "database/sql/driver.Value")
}

// isList reports whether t is a slice that db.In can give an in (?). Bytes are one
// value. A slice with a method may choose what it binds as, such as a
// driver.Valuer or a json.RawMessage.
func isList(t types.Type) bool {
	slice, ok := t.Underlying().(*types.Slice)
	if !ok || types.NewMethodSet(types.NewPointer(t)).Len() > 0 {
		return false
	}

	return !isBytes(t) && isItem(slice.Elem())
}

// isItem reports whether a value of type t can be bound, as each item that db.In
// is given is: a basic value, bytes, and a type that gives its own value, such as
// a time.Time or a uuid.UUID. A driver refuses any other struct, map, or slice, so
// db.In is no fix for a slice of them.
func isItem(t types.Type) bool {
	switch t.Underlying().(type) {
	case *types.Basic, *types.Interface:
		return true
	}

	// A driver finds no method with type parameters, and neither does Method.
	return isBytes(t) || jobtype.Method(t, "Value") != nil || jobtype.Method(t, "MarshalText") != nil
}

func isBytes(t types.Type) bool {
	slice, ok := t.Underlying().(*types.Slice)
	if !ok {
		return false
	}
	basic, ok := slice.Elem().Underlying().(*types.Basic)

	return ok && basic.Kind() == types.Uint8
}
