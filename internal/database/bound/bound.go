// Package bound reports a slice that raw SQL binds to in (?), such as ids in
//
//	db.Select[User](ctx, "select * from users where id in (?)", ids)
//
// go.laravel.com/db binds each argument that isn't a db.Expr as one value
// (db/expand.go:162), so the query gets the slice, and not its items, which
// db.In gives it. The drivers of SQLite and MySQL refuse a slice. PostgreSQL's
// takes one only for a column that holds an array or JSON, and then compares the
// column with the whole slice.
package bound

import (
	"go/ast"
	"go/types"
	"regexp"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/mpyw/laravel-go-lint/internal/database/call"
	"github.com/mpyw/laravel-go-lint/internal/model/schema"
	"github.com/mpyw/laravel-go-lint/internal/queue/jobtype"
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

// Run reports each slice that is the only value of an in (?).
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
