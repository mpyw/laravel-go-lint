// Package cursor reports the queries in a loop over a cursor of the same
// transaction, such as
//
//	for user, err := range db.Cursor[User](tx, "select * from users") {
//		…
//		model.Create(tx, &Post{UserID: user.ID})
//	}
//
// in the function given to db.Transaction. A transaction has one connection,
// which the cursor holds until its loop ends. The framework refuses each other
// query with the same context before a driver sees it (db/serial.go:53), so the
// query fails on every database, once the cursor finds a row. Outside a
// transaction, each query has a connection of its own, and nothing fails.
package cursor

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/mpyw/laravel-go-lint/internal/app/ended"
	"github.com/mpyw/laravel-go-lint/internal/database/call"
	"github.com/mpyw/laravel-go-lint/internal/model/schema"
	"github.com/mpyw/laravel-go-lint/internal/model/tables"
)

// openWords are the framework's (db/serial.go:84).
// TestWordsAreTheFrameworks reads them from its source.
const openWords = "a cursor holds the transaction's connection until its loop ends: read the rows with Select or Get first when the loop needs to run queries"

// Run reports each query in the loop of a cursor, where both have the context of
// one transaction.
func Run(pass *analysis.Pass) {
	r := reader{
		pass:      pass,
		functions: pass.ResultOf[ended.Analyzer].(*ended.Functions),
		models:    schema.NewReader(pass.ResultOf[tables.Analyzer].(tables.Tables).Lookup),
		decls:     map[types.Object]*ast.FuncDecl{},
		seen:      map[*ast.BlockStmt]bool{},
	}
	for _, file := range pass.Files {
		for _, decl := range file.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok && fn.Body != nil {
				r.decls[pass.TypesInfo.Defs[fn.Name]] = fn
			}
		}
	}
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.CallExpr)(nil), (*ast.CompositeLit)(nil)}, func(n ast.Node) {
		r.function(inTransaction(pass.TypesInfo, n))
	})
}

// inTransaction returns the function that n gives the framework to run in a
// transaction, or nil: that of db.Transaction and the functions like it, the Run
// of a seeder, since db:seed runs all of them in one transaction
// (laravel/seed.go:168), and that of a migration without NoTransaction
// (db/migrate.go:193).
func inTransaction(info *types.Info, n ast.Node) ast.Expr {
	switch n := n.(type) {
	case *ast.CallExpr:
		if c := call.Of(info, n); c.Owner == call.DB && strings.HasPrefix(c.Name, "Transaction") {
			return c.Args[len(c.Args)-1]
		}
	case *ast.CompositeLit:
		named, ok := types.Unalias(info.TypeOf(n)).(*types.Named)
		if !ok {
			return nil
		}
		switch named.Obj().Pkg().Path() + "." + named.Obj().Name() {
		case "go.laravel.com.Seeder":
			return field(n, "Run")
		case "go.laravel.com/db.Migration":
			if without := field(n, "NoTransaction"); without == nil || isFalse(info, without) {
				return field(n, "Run")
			}
		}
	}

	return nil
}

func isFalse(info *types.Info, e ast.Expr) bool {
	value := info.Types[e].Value

	return value != nil && !constant.BoolVal(value)
}

// field returns the value that lit gives its field called name, or nil.
func field(lit *ast.CompositeLit, name string) ast.Expr {
	for _, elt := range lit.Elts {
		if kv, ok := elt.(*ast.KeyValueExpr); ok && types.ExprString(kv.Key) == name {
			return kv.Value
		}
	}

	return nil
}

type reader struct {
	pass      *analysis.Pass
	functions *ended.Functions
	models    *schema.Reader
	decls     map[types.Object]*ast.FuncDecl
	// seen holds the functions read, since two seeders may share one.
	seen map[*ast.BlockStmt]bool
}

// A transaction is a function that runs in one, and the parameter that is its
// context.
type transaction struct {
	body *ast.BlockStmt
	tx   *types.Var
}

// function reads e, a function literal or the name of a function of the package.
func (r reader) function(e ast.Expr) {
	var typ *ast.FuncType
	var body *ast.BlockStmt
	switch e := ast.Unparen(e).(type) {
	case *ast.FuncLit:
		typ, body = e.Type, e.Body
	case *ast.Ident:
		if decl := r.decls[r.pass.TypesInfo.Uses[e]]; decl != nil {
			typ, body = decl.Type, decl.Body
		}
	}
	if body == nil || r.seen[body] || len(typ.Params.List[0].Names) == 0 {
		return
	}
	r.seen[body] = true
	in := transaction{body, r.pass.TypesInfo.Defs[typ.Params.List[0].Names[0]].(*types.Var)}
	ast.Inspect(body, func(n ast.Node) bool {
		loop, ok := n.(*ast.RangeStmt)
		if !ok {
			// A function literal may run at another time, or in another transaction.
			_, literal := n.(*ast.FuncLit)

			return !literal
		}
		if !r.holds(in, loop.X) {
			return true
		}
		for _, query := range r.refused(in, loop) {
			r.pass.ReportRangef(query, openWords)
		}

		return false
	})
}

// holds reports whether e is a cursor that holds the connection of the
// transaction: one with its context, of a query without a connection of its own.
// model.Builder's Cursor runs no query for a type that holds a join row
// (model/clauses.go:225).
func (r reader) holds(in transaction, e ast.Expr) bool {
	expr, ok := ast.Unparen(e).(*ast.CallExpr)
	if !ok {
		return false
	}
	c := call.Of(r.pass.TypesInfo, expr)
	if c.Name != "Cursor" || len(c.Args) == 0 || r.functions.Source(in.body, c.Args[0]) != in.tx {
		return false
	}
	switch c.Owner {
	case call.DB:
		return true
	case call.Query:
		return r.functions.Unbound(c.Receiver)
	case call.Builder:
		m := r.models.Read(c.Model())

		return m != nil && m.Usable() && !m.JoinRow && r.functions.Unbound(c.Receiver)
	}

	return false
}

// refused returns the calls in the body of loop that query with the context of
// the transaction while the cursor is open.
//
// A cursor whose query fails gives its error to the loop once, and holds nothing.
// So a query for that case, in the body of if err != nil, has no report. The loop
// has none at all when it uses the error in another way, since the code around
// that may run for an error only.
func (r reader) refused(in transaction, loop *ast.RangeStmt) (queries []ast.Node) {
	var failure types.Object
	if id, ok := loop.Value.(*ast.Ident); ok {
		failure = r.pass.TypesInfo.Defs[id]
	}
	unsure := loop.Tok == token.ASSIGN
	var visit func(n ast.Node) bool
	visit = func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.DeferStmt:
			// It runs after the loop.
			return false
		case *ast.FuncLit, *ast.GoStmt:
			// Its queries may run once the loop has ended, but what it says of
			// the error may decide what runs before.
			unsure = r.uses(n, failure) || unsure

			return false
		case *ast.Ident:
			unsure = unsure || r.uses(n, failure)
		case *ast.AssignStmt:
			// An assignment to the loop's error isn't a use of it.
			for _, value := range n.Rhs {
				ast.Inspect(value, visit)
			}

			return false
		case *ast.IfStmt:
			if !r.isFailure(n.Cond, failure) {
				return true
			}
			if n.Init != nil {
				ast.Inspect(n.Init, visit)
			}
			if n.Else != nil {
				ast.Inspect(n.Else, visit)
			}

			return false
		case *ast.RangeStmt:
			if r.holds(in, n.X) {
				queries = append(queries, n.X)

				return false
			}
		case *ast.CallExpr:
			if r.queries(in, n) {
				queries = append(queries, n)
			}
		}

		return true
	}
	ast.Inspect(loop.Body, visit)
	if unsure {
		return nil
	}

	return queries
}

// uses reports whether n uses failure, the error of a loop, or nil.
func (r reader) uses(n ast.Node, failure types.Object) bool {
	found := false
	ast.Inspect(n, func(n ast.Node) bool {
		id, ok := n.(*ast.Ident)
		found = found || ok && failure != nil && r.pass.TypesInfo.Uses[id] == failure

		return !found
	})

	return found
}

// isFailure reports whether cond is failure != nil.
func (r reader) isFailure(cond ast.Expr, failure types.Object) bool {
	c, ok := ast.Unparen(cond).(*ast.BinaryExpr)
	if !ok || c.Op != token.NEQ || !r.pass.TypesInfo.Types[c.Y].IsNil() {
		return false
	}
	id, ok := ast.Unparen(c.X).(*ast.Ident)

	return ok && r.pass.TypesInfo.Uses[id] == failure
}

// queries reports whether n runs a query on the connection of the transaction:
// one of the framework's functions, or one of the application's that gives its
// context to one.
func (r reader) queries(in transaction, n *ast.CallExpr) bool {
	for _, given := range r.functions.Given(n) {
		if given.Joins && r.functions.Source(in.body, given.Arg) == in.tx {
			return true
		}
	}

	return false
}
