// Package encrypted reports the conditions of go.laravel.com/model on a column that
// is stored encrypted, such as
//
//	model.Query[User]().WhereEq("github_token", token).First(ctx)
//
// where the field of github_token is a crypt.Encrypted. Each encryption of a value
// gives another text (crypt/encrypted.go:49), and the database compares the text
// that it holds, so no row is ever equal to a value, and every row differs from it.
// Nothing fails. WhereNull and WhereNotNull work, and so does a condition on nil, or
// on "", which may be a default that no model wrote. Line numbers are those of
// go.laravel.com v0.5.0.
package encrypted

import (
	"go/ast"
	"go/constant"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/mpyw/laravel-go-lint/internal/database/call"
	"github.com/mpyw/laravel-go-lint/internal/model/schema"
)

// A hash must be keyed, since anyone who reads the table can try each phone number
// against a plain one, and it must be the same each time, which hash.Make's is not.
// The framework has no function for one, so the reports name HMAC, which Go has.
const (
	cause = " is a crypt.Encrypted, which is stored as another text each time it is encrypted"
	keyed = "a keyed hash (HMAC) of the value, kept in a column of its own"
	hash  = ": compare " + keyed
	look  = ": look the row up by " + keyed
	// The rules compare the field's own value, so naming the hash's column does nothing.
	query = ": in place of this rule, query for " + keyed

	equal   = "no row matches this, since %s" + cause + hash
	differs = "every row that holds %s matches this, since it" + cause + hash
	// No hash keeps the order of the values.
	ordered = "this compares the stored text of %s, not its value, since it" + cause
	found   = "%s finds no row, so it tries to create one on each call, since %s" + cause + look
	unique  = "model.Unique lets through a value that a row already holds, since %s" + cause + query
	exists  = "model.Exists refuses every value, since %s" + cause + query
	upsert  = "model.Upsert never updates a row for a conflict of %s, since it" + cause + ": name columns that are not encrypted"
)

// methods are the methods of model.Builder that compare a column with a value: the
// place of the column, that of the value, and the report.
var methods = map[string]struct {
	column, value int
	report        string
}{
	"WhereEq": {0, 1, equal}, "OrWhereEq": {0, 1, equal}, "WhereEqIf": {1, 2, equal},
	"WhereNe": {0, 1, differs}, "OrWhereNe": {0, 1, differs},
	"WhereIn": {0, 1, equal}, "WhereNotIn": {0, 1, differs},
	"WhereGt": {0, 1, ordered}, "WhereGe": {0, 1, ordered}, "WhereLt": {0, 1, ordered}, "WhereLe": {0, 1, ordered},
	"OrWhereGt": {0, 1, ordered}, "OrWhereGe": {0, 1, ordered}, "OrWhereLt": {0, 1, ordered}, "OrWhereLe": {0, 1, ordered},
}

// operators are the reports of Where and OrWhere by their operator. Another, such as
// like, may match the stored text on purpose.
var operators = map[string]string{
	"=": equal, "!=": differs, "<>": differs, "<": ordered, "<=": ordered, ">": ordered, ">=": ordered,
}

// Run reports each condition on an encrypted column.
func Run(pass *analysis.Pass, models *schema.Reader) {
	r := reader{pass, models}
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		expr := n.(*ast.CallExpr)
		c := call.Of(pass.TypesInfo, expr)
		switch c.Owner {
		case call.Builder:
			r.builder(c)
		case call.Model:
			r.function(expr, c)
		}
	})
}

type reader struct {
	pass   *analysis.Pass
	models *schema.Reader
}

// builder reads a method of model.Builder.
func (r reader) builder(c call.Call) {
	// The arguments may be one call of several results.
	if len(c.Args) < 2 {
		return
	}
	spec, ok := methods[c.Name]
	if (c.Name == "Where" || c.Name == "OrWhere") && len(c.Args) == 3 {
		var operator string
		if operator, ok = call.Text(r.pass.TypesInfo, c.Args[1]); ok {
			spec.value = 2
			spec.report, ok = operators[operator]
		}
	}
	if !ok || !r.compared(c.Args[spec.value]) {
		return
	}
	r.column(c.Model(), c.Args[spec.column], func(name string) {
		r.pass.ReportRangef(c.Args[spec.column], spec.report, name)
	})
}

// function reads a function of model.
func (r reader) function(expr *ast.CallExpr, c call.Call) {
	if len(c.Args) == 1 && c.Name != "Unique" && c.Name != "Exists" {
		return
	}
	switch c.Name {
	case "FirstOrCreate", "UpdateOrCreate":
		literal, ok := ast.Unparen(c.Args[1]).(*ast.CompositeLit)
		if !ok {
			return
		}
		for _, element := range literal.Elts {
			entry := element.(*ast.KeyValueExpr)
			if r.compared(entry.Value) {
				r.column(r.typeArgument(expr), entry.Key, func(name string) {
					r.pass.ReportRangef(entry.Key, found, c.Name, name)
				})
			}
		}
	case "Upsert":
		literal, ok := ast.Unparen(c.Args[2]).(*ast.CompositeLit)
		if !ok {
			return
		}
		for _, element := range literal.Elts {
			r.column(r.typeArgument(expr), element, func(name string) {
				r.pass.ReportRangef(element, upsert, name)
			})
		}
	case "Unique", "Exists":
		if len(c.Args) != 1 {
			return
		}
		report := unique
		if c.Name == "Exists" {
			report = exists
		}
		r.column(r.typeArgument(expr), c.Args[0], func(name string) {
			r.pass.ReportRangef(c.Args[0], report, name)
		})
	}
}

// typeArgument is the T that expr, a call of a generic function of model, has.
func (r reader) typeArgument(expr *ast.CallExpr) types.Type {
	fun := ast.Unparen(expr.Fun)
	if index, ok := fun.(*ast.IndexExpr); ok {
		fun = ast.Unparen(index.X)
	}
	if selector, ok := fun.(*ast.SelectorExpr); ok {
		fun = selector.Sel
	}

	return r.pass.TypesInfo.Instances[fun.(*ast.Ident)].TypeArgs.At(0)
}

// compared reports whether value is certain to be compared as a value, and not to
// be NULL, "", a raw expression, or a subquery.
func (r reader) compared(value ast.Expr) bool {
	tv := r.pass.TypesInfo.Types[value]
	if tv.Value != nil && tv.Value.Kind() == constant.String {
		return constant.StringVal(tv.Value) != ""
	}
	switch t := types.Unalias(tv.Type).Underlying().(type) {
	case *types.Basic:
		return t.Kind() != types.UntypedNil
	case *types.Slice:
		return true
	}

	return isEncrypted(tv.Type)
}

// column calls report with the name of the column that e, a constant, gives, when
// it is one of model's columns whose field is encrypted.
func (r reader) column(model types.Type, e ast.Expr, report func(name string)) {
	name, ok := call.Text(r.pass.TypesInfo, e)
	m := r.models.Read(model)
	if !ok || m == nil || !m.Usable() {
		return
	}
	columns, _ := schema.ColumnFields(model)
	for _, c := range columns {
		t := c.Field.Type()
		if p, ok := types.Unalias(t).(*types.Pointer); ok {
			t = p.Elem()
		}
		if c.Column == name && isEncrypted(t) {
			report(name)
		}
	}
}

// isEncrypted reports whether t is a crypt.Encrypted.
func isEncrypted(t types.Type) bool {
	named, ok := types.Unalias(t).(*types.Named)

	return ok && named.Obj().Pkg() != nil && named.Obj().Pkg().Path() == "go.laravel.com/crypt" && named.Obj().Name() == "Encrypted"
}
