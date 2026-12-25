// Package blueprint reports the calls of a table's blueprint that
// go.laravel.com/db refuses whatever the database is, such as an Enum without
// values, or a Foreign that references no table. The blueprint keeps the
// error, and the Create or Alter that made it returns it before any SQL runs.
//
// It also reports a column that is given a place in a new table, with After or
// First. The framework writes the place into the create table statement
// (db/schema_grammar.go:426), where MySQL and MariaDB have no such words. SQLite
// and PostgreSQL get none, so a test on SQLite passes.
package blueprint

import (
	"fmt"
	"go/ast"
	"go/types"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/mpyw/laravel-go-lint/internal/database/call"
	"github.com/mpyw/laravel-go-lint/internal/hint"
	"github.com/mpyw/laravel-go-lint/internal/variable"
)

// The framework's words (db/schema_blueprint.go:238, :951, :1018, :510, :687),
// with the name of the column, the table, or the foreign key.
// TestCallsAreTheFrameworks reads them from its source.
const (
	enumFormat    = "the enum column `%s` needs at least one value"
	fixedFormat   = "Fixed is for Binary columns, but `%s` isn't one"
	changeFormat  = "the column `%s` can't change in Create, which makes a new table: use Alter"
	indexFormat   = "an index on `%s` needs at least one column"
	foreignFormat = "the foreign key `%s` references no table: call References or Constrained"
)

// Ours, of a place in a new table, with the method's name and what to do.
const placeFormat = "%s makes Create fail on MySQL and MariaDB, since a new table has its columns in the order of their calls: %s"

// fixedHints follow fixedFormat, by the method that adds the column. A Char has a fixed
// length without Fixed (db/schema_blueprint.go:203).
var fixedHints = map[string]string{
	"String": "for text of a fixed length, use Char without Fixed",
	"Char":   "remove Fixed: a Char column has a fixed length",
}

// indexes are the methods of db.Blueprint that add an index on the columns
// they are given, on every database. FullText and SpatialIndex fail on SQLite
// for another reason first. TestIndexesAreTheFrameworks reads them from the
// framework's source.
var indexes = map[string]bool{"Primary": true, "Unique": true, "Index": true}

// Run reports each call that the framework refuses. The words of some hold
// only the column's name, so they are read wherever the blueprint comes from.
// The others need the Create or Alter that the blueprint is of.
func Run(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		c := call.Of(pass.TypesInfo, n.(*ast.CallExpr))
		switch {
		case c.Owner == call.Blueprint && c.Name == "Enum" && len(c.Args) == 1:
			if name, ok := call.Text(pass.TypesInfo, c.Args[0]); ok {
				pass.ReportRangef(c.Selector, enumFormat, name)
			}
		case c.Name == "Fixed":
			// The receiver of any other method so named adds no column.
			if add, name, ok := call.ColumnOf(pass.TypesInfo, c.Receiver); ok && add.Name != "Binary" {
				pass.ReportRangef(c.Selector, "%s", hint.Add(fmt.Sprintf(fixedFormat, name), fixedHints[add.Name]))
			}
		case (c.Owner == call.Schema || c.Owner == call.SchemaBuilder) && len(c.Args) == 3:
			// Only Create and Alter take a function third.
			definition{pass: pass, table: c.Args[1], creating: c.Name == "Create"}.check(c.Args[2])
		}
	})
}

// A definition is the function that Create or Alter calls with its blueprint.
type definition struct {
	pass *analysis.Pass
	// table is the table's name.
	table ast.Expr
	// creating is whether Create calls the function.
	creating bool
	// blueprint is the function's parameter.
	blueprint *types.Var
}

// check reports the calls that define, a function literal, makes on its
// blueprint itself. A closure in it may run at another time or never, but for
// the one that After is given, which After calls once with the same blueprint.
func (d definition) check(define ast.Expr) {
	lit, ok := ast.Unparen(define).(*ast.FuncLit)
	if !ok {
		return
	}
	d.blueprint = d.pass.TypesInfo.TypeOf(lit).(*types.Signature).Params().At(0)
	if variable.Changed(d.pass.TypesInfo, lit.Body, d.blueprint) {
		return
	}
	ast.Inspect(lit.Body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.ExprStmt:
			// The statement drops the foreign key, so nothing points it at a
			// table later.
			if add, name, ok := d.unreferenced(n.X); ok {
				d.pass.ReportRangef(add.Selector, foreignFormat, name)
			}
		case *ast.CallExpr:
			d.call(call.Of(d.pass.TypesInfo, n))
		}

		return true
	})
}

// call reports c. A method called on the function's own blueprint, or on a
// column that it adds, is db's, so its name tells which it is.
func (d definition) call(c call.Call) {
	switch {
	case c.Name == "Change" && d.creating:
		if add, name, ok := call.ColumnOf(d.pass.TypesInfo, c.Receiver); ok && d.owns(add) {
			d.pass.ReportRangef(c.Selector, changeFormat, name)
		}
	case d.creating && (c.Name == "First" || c.Name == "After" && len(c.Args) == 1 && d.names(c.Args[0])):
		if add, _ := call.Start(d.pass.TypesInfo, c.Receiver); d.owns(add) {
			d.pass.ReportRangef(c.Selector, placeFormat, c.Name, "remove "+c.Name+", and add the column where it belongs among the others")
		}
	case !d.owns(c):
	case c.Name == "After" && len(c.Args) == 2:
		if d.creating && d.names(c.Args[0]) && d.adds(c.Args[1]) {
			d.pass.ReportRangef(c.Selector, placeFormat, c.Name, "move the columns out of After, to where they belong among the others")
		}
		d.check(c.Args[1])
	case indexes[c.Name] && len(c.Args) == 0:
		if table, ok := call.Text(d.pass.TypesInfo, d.table); ok {
			d.pass.ReportRangef(c.Selector, indexFormat, table)
		}
	}
}

// names reports whether e is certain to name a column. The framework writes no
// place for "" (db/schema_grammar.go:426).
func (d definition) names(e ast.Expr) bool {
	name, ok := call.Text(d.pass.TypesInfo, e)

	return ok && name != ""
}

// adds reports whether define, the function that After is given, adds a column with
// a statement of its own, which every run of it reaches.
func (d definition) adds(define ast.Expr) bool {
	lit, ok := ast.Unparen(define).(*ast.FuncLit)
	if !ok {
		return false
	}
	own := definition{pass: d.pass, blueprint: d.pass.TypesInfo.TypeOf(lit).(*types.Signature).Params().At(0)}

	return slices.ContainsFunc(lit.Body.List, func(stmt ast.Stmt) bool {
		s, ok := stmt.(*ast.ExprStmt)
		if !ok {
			return false
		}
		c, ok := call.Start(d.pass.TypesInfo, s.X)

		return ok && c.Adds() && own.owns(c)
	})
}

// owns reports whether c is a call on the function's own blueprint.
func (d definition) owns(c call.Call) bool {
	id, ok := ast.Unparen(c.Receiver).(*ast.Ident)

	return ok && d.pass.TypesInfo.Uses[id] == d.blueprint
}

// unreferenced reads e, a foreign key and its modifiers, such as
// table.Foreign("user_id").CascadeOnDelete(). It gives the call of Foreign and
// the key's name. It gives false when e isn't one, when it points the key at a
// table, and when the name isn't known.
func (d definition) unreferenced(e ast.Expr) (add call.Call, name string, ok bool) {
	expr, ok := ast.Unparen(e).(*ast.CallExpr)
	if !ok {
		return call.Call{}, "", false
	}
	c := call.Of(d.pass.TypesInfo, expr)
	switch {
	case c.Name == "References":
		return call.Call{}, "", false
	case c.Name == "Foreign" && d.owns(c):
		name, ok = d.foreignName(c.Args)

		return c, name, ok
	}
	// Each method of a foreign key returns its own.
	add, name, ok = d.unreferenced(c.Receiver)
	if ok && c.Name == "Name" {
		name, ok = call.Text(d.pass.TypesInfo, c.Args[0])
	}

	return add, name, ok
}

// foreignName mirrors indexName (db/schema_blueprint.go:520) for a foreign key
// on columns. A slice of columns isn't a constant.
func (d definition) foreignName(columns []ast.Expr) (string, bool) {
	table, ok := call.Text(d.pass.TypesInfo, d.table)
	if !ok {
		return "", false
	}
	names := make([]string, len(columns))
	for i, column := range columns {
		if names[i], ok = call.Text(d.pass.TypesInfo, column); !ok {
			return "", false
		}
	}
	name := strings.ToLower(table + "_" + strings.Join(names, "_") + "_foreign")

	return strings.NewReplacer("-", "_", ".", "_").Replace(name), true
}
