// Package call reads the calls that dbquery and dbmigrate check: those of
// functions of go.laravel.com/db and go.laravel.com/model, and of the methods
// of db.DB, of their query builders, and of a table's blueprint and columns.
package call

import (
	"go/ast"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/model/calls"
	"github.com/mpyw/laravel-go-lint/internal/model/check"
	"github.com/mpyw/laravel-go-lint/internal/model/schema"
)

// The owners of the functions and methods that dbquery and dbmigrate check: a
// package, or a method's receiver as types.Func.FullName writes it.
const (
	DB        = "go.laravel.com/db"
	Conn      = "(*go.laravel.com/db.DB)"
	Query     = "(*go.laravel.com/db.Query)"
	Blueprint = "(*go.laravel.com/db.Blueprint)"
	Column    = "(*go.laravel.com/db.Column)"
	Model     = "go.laravel.com/model"
	Builder   = "(*go.laravel.com/model.Builder[T])"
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
		Owner: strings.TrimSuffix(fn.Origin().FullName(), "."+fn.Name()),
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
		// The method's own receiver gives the model, also when the Builder is
		// embedded in the type that the call selects the method from.
		// typeutil's callee is the generic method, whose receiver holds T.
		m.Model = c.method.Obj().(*types.Func).Signature().Recv().Type().(*types.Pointer).Elem().(*types.Named).TypeArgs().At(0)

		return check.Passes(pass, reader, m)
	case Model:
		// model.FindMany starts with model.Query[T].
		m := reader.Read(calls.Of(pass.TypesInfo, c.expr)[0].Model)

		return m != nil && m.Usable() && !m.JoinRow
	}

	return true
}
