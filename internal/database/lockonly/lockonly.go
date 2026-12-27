// Package lockonly reports a LockOnly of go.laravel.com/db that names a table by its own
// name where the query gives it an alias, such as
//
//	db.Table("orders as o").LockOnly("orders").First[Order](ctx)
//
// PostgreSQL and MySQL refuse for update of "orders" there: only o is a table of the
// query. MariaDB gets no names, and SQLite no lock (db/read.go:571), so a test on SQLite
// passes.
package lockonly

import (
	"fmt"
	"go/ast"
	"regexp"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/mpyw/laravel-go-lint/internal/database/call"
)

// reads are the methods of db.Query that run it with its lock. Those whose names end in
// Func aren't here, since a function of the caller's gets the query and may join a table.
// The oracle runs each of them.
var reads = []string{
	"Avg", "Chunk", "ChunkByID", "ChunkByIDDesc", "Count", "CountDistinct", "Cursor", "CursorPaginate", "Exists", "Find", "FindInto",
	"First", "FirstInto", "Get", "GetInto", "LazyByID", "LazyByIDDesc", "Max", "Min", "Paginate", "Pluck", "SimplePaginate", "Sole",
	"SoleInto", "Sum", "Value",
}

// joins has the place of the name that each method gives the table that it joins.
// TestMethodsAreTheFrameworks reads them from the framework's source, and unsure too.
var joins = map[string]int{
	"Join": 0, "LeftJoin": 0, "RightJoin": 0, "CrossJoin": 0, "JoinOn": 0, "LeftJoinOn": 0, "RightJoinOn": 0,
	"JoinSub": 1, "JoinSubOn": 1, "LeftJoinSub": 1,
}

// unsure are the methods after which the query may have another table, or no lock: When
// and Scope give it to a function, a union can't lock its rows, and a query with a limit
// for each group drops the lock (db/read.go:276).
var unsure = []string{"LimitPer", "Scope", "Union", "UnionAll", "When"}

// Run reports each such name in a chain that goes from db.Table to the method that runs
// the query.
func Run(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		c := call.Of(pass.TypesInfo, n.(*ast.CallExpr))
		if c.Owner == call.Query && slices.Contains(reads, c.Name) {
			chain(pass, c.Receiver)
		}
	})
}

// chain reports the names of the last LockOnly of the query e, which takes the place of
// an earlier one.
func chain(pass *analysis.Pass, e ast.Expr) {
	var (
		lock   *call.Call
		joined []string
	)
	for {
		expr, ok := ast.Unparen(e).(*ast.CallExpr)
		if !ok {
			return
		}
		c := call.Of(pass.TypesInfo, expr)
		if c.Owner == call.DB && c.Name == "Table" {
			if lock != nil {
				names(pass, *lock, c.Args[0], joined)
			}

			return
		}
		if c.Owner != call.Query || slices.Contains(unsure, c.Name) {
			return
		}
		if place, ok := joins[c.Name]; ok {
			// The arguments may be one call of several results.
			if place >= len(c.Args) {
				return
			}
			table, ok := call.Text(pass.TypesInfo, c.Args[place])
			if !ok {
				return
			}
			_, name, _ := called(table)
			joined = append(joined, name)
		}
		if c.Name == "LockOnly" && lock == nil {
			lock = &c
		}
		e = c.Receiver
	}
}

// names reports each argument of lock that is the own name of from, a table with an
// alias. A joined table may have that name.
func names(pass *analysis.Pass, lock call.Call, from ast.Expr, joined []string) {
	table, ok := call.Text(pass.TypesInfo, from)
	if !ok {
		return
	}
	own, alias, aliased := called(table)
	if !aliased {
		return
	}
	for _, arg := range lock.Args {
		name, ok := call.Text(pass.TypesInfo, arg)
		if !ok || name != own && name != last(own) {
			continue
		}
		// Two names that differ by case alone may be one to a database.
		if slices.ContainsFunc(append(joined, alias), func(other string) bool { return strings.EqualFold(other, name) }) {
			continue
		}
		pass.ReportRangef(arg, "%s", fmt.Sprintf("LockOnly(%q) makes this query fail on PostgreSQL and MySQL, since db.Table gives %s the alias %s: write %q", name, own, alias, alias))
	}
}

var aliasRE = regexp.MustCompile(`(?s)^(.*) [aA][sS] (.*)$`)

// called splits the name of a table as the framework's cutAlias does (db/dialect.go:147):
// at the last " as ", in any case. It gives the table's own name, and the name that the
// query calls it by, which is its alias if it has one.
func called(table string) (own, name string, aliased bool) {
	if m := aliasRE.FindStringSubmatch(table); m != nil {
		return strings.TrimSpace(m[1]), strings.TrimSpace(m[2]), true
	}

	return table, last(table), false
}

// last is the name of a table without its schema.
func last(name string) string {
	return name[strings.LastIndex(name, ".")+1:]
}
