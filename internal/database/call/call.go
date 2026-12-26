// Package call reads the calls that dbquery and dbmigrate check: those of
// functions of go.laravel.com/db, go.laravel.com/schema, and
// go.laravel.com/model, and of the methods of db.DB, of their query and schema
// builders, and of a table's blueprint and columns. searchquery reads the calls of
// a search.Builder with it.
package call

import (
	"go/ast"
	"go/constant"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/model/calls"
	"github.com/mpyw/laravel-go-lint/internal/model/check"
	"github.com/mpyw/laravel-go-lint/internal/model/schema"
	"github.com/mpyw/laravel-go-lint/internal/typename"
)

// The owners of the functions and methods that dbquery and dbmigrate check: a
// package, or a method's receiver as types.Func.FullName writes it.
const (
	DB            = "go.laravel.com/db"
	Conn          = "(*go.laravel.com/db.DB)"
	Query         = "(*go.laravel.com/db.Query)"
	Schema        = "go.laravel.com/schema"
	SchemaBuilder = "(*go.laravel.com/db.SchemaBuilder)"
	Blueprint     = "(*go.laravel.com/db.Blueprint)"
	Column        = "(*go.laravel.com/db.Column)"
	Model         = "go.laravel.com/model"
	Builder       = "(*go.laravel.com/model.Builder[T])"
)

// A Call is a call that names its function or method.
type Call struct {
	// Owner is the package of the function, or the receiver of the method.
	Owner, Name string
	// Args are the arguments without the receiver, which a method
	// expression such as (*db.Query).Where takes first. They may be one
	// call of several results, as in Where(condition()).
	Args []ast.Expr
	// Receiver is the value that a method is called on, and Selector the
	// method's name in the call. They are nil for a function.
	Receiver ast.Expr
	Selector *ast.Ident

	expr   *ast.CallExpr
	method *types.Selection
}

// Of reads expr. It gives a Call without an Owner when expr doesn't name a
// function or a method, as when it calls a variable or an interface's method.
func Of(info *types.Info, expr *ast.CallExpr) Call {
	fn := typeutil.StaticCallee(info, expr)
	if fn == nil {
		return Call{}
	}
	c := Call{
		Owner: strings.TrimSuffix(typename.Function(fn.Origin()), "."+fn.Name()),
		Name:  fn.Name(),
		Args:  expr.Args,
		expr:  expr,
	}
	fun := ast.Unparen(expr.Fun)
	if index, ok := fun.(*ast.IndexExpr); ok {
		// A type argument, as in q.UpdateReturning[Post](ctx, values).
		fun = ast.Unparen(index.X)
	}
	// Selections has no entry for a package's function.
	if sel, ok := fun.(*ast.SelectorExpr); ok && info.Selections[sel] != nil {
		c.method, c.Receiver, c.Selector = info.Selections[sel], sel.X, sel.Sel
	}
	if c.method != nil && c.method.Kind() == types.MethodExpr {
		c.Receiver, c.Args = c.Args[0], c.Args[1:]
	}

	return c
}

// Spread reports whether the last argument of c is a slice of its last ones,
// as in GroupBy(columns...).
func (c Call) Spread() bool {
	return c.expr.Ellipsis.IsValid()
}

// Model is the type argument of the builder that c is a method of, such as a
// model.Builder or a search.Builder.
func (c Call) Model() types.Type {
	// The method's own receiver gives the model, also when the Builder is
	// embedded in the type that the call selects the method from.
	// typeutil's callee is the generic method, whose receiver holds T.
	return c.method.Obj().(*types.Func).Signature().Recv().Type().(*types.Pointer).Elem().(*types.Named).TypeArgs().At(0)
}

// ReachesQuery reports whether the framework is known to get past every name
// and type that c gives it, so that a db.Query gets c's other arguments.
// A function or a method of db checks none. A method of model.Builder checks
// its names, and model.FindMany its model, and they panic on a wrong one.
func (c Call) ReachesQuery(pass *analysis.Pass, reader *schema.Reader) bool {
	switch c.Owner {
	case Builder:
		m := calls.Of(pass.TypesInfo, c.expr)[0]
		if m.Spec == nil {
			// FindMany, Having, OrHaving, and WhereSub check no name.
			return true
		}
		m.Model = c.Model()

		return check.Passes(pass, reader, m)
	case Model:
		// model.FindMany starts with model.Query[T].
		m := reader.Read(calls.Of(pass.TypesInfo, c.expr)[0].Model)

		return m != nil && m.Usable() && !m.JoinRow
	}

	return true
}

// dialectal are the methods of db.Blueprint that refuse their column on some
// databases. The blueprint keeps its first error, so there the framework
// never says a word about what is wrong with the column.
// TestColumnsAreTheFrameworks reads them from the framework's source.
var dialectal = map[string]bool{"Set": true, "Vector": true}

// ColumnOf reads e, a column and its modifiers, such as
// table.String("name").Nullable(). It gives the call that adds the column to
// its blueprint, and the column's name, which the framework's words hold. It
// gives false when that call isn't in e, when the name isn't a constant, and
// for a dialectal column.
func ColumnOf(info *types.Info, e ast.Expr) (add Call, name string, ok bool) {
	expr, ok := ast.Unparen(e).(*ast.CallExpr)
	if !ok {
		return Call{}, "", false
	}
	c := Of(info, expr)
	switch {
	case c.Owner == Column:
		// Each method that returns a column returns its own.
		return ColumnOf(info, c.Receiver)
	case c.Owner != Blueprint || dialectal[c.Name] || len(c.Args) == 0:
		// ID takes no name.
		return Call{}, "", false
	}
	name, ok = Text(info, c.Args[0])

	return c, name, ok
}

// Adds reports whether c, a call of a method of a blueprint, adds the column that
// it returns.
func (c Call) Adds() bool {
	results := c.method.Obj().(*types.Func).Signature().Results()

	return results.Len() == 1 && typename.Is(results.At(0).Type(), "*"+DB+".Column")
}

// Start reads e, a call of a method of a blueprint and what is chained to it, such
// as table.ForeignID("user_id").After("id").Constrained(). It gives the first call. db
// has no method that leads from a column, an index, or a foreign key to another one.
func Start(info *types.Info, e ast.Expr) (Call, bool) {
	expr, ok := ast.Unparen(e).(*ast.CallExpr)
	if !ok {
		return Call{}, false
	}
	c := Of(info, expr)
	if c.Owner == Blueprint {
		return c, true
	}

	return Start(info, c.Receiver)
}

// Text is the constant string e.
func Text(info *types.Info, e ast.Expr) (string, bool) {
	value := info.Types[e].Value
	if value == nil {
		return "", false
	}

	return constant.StringVal(value), true
}
