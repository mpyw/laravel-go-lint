// Package online reports an index that is built with Online in a migration that
// runs in a transaction, such as
//
//	{Name: "2026_11_10_160000_index_posts_slug", Run: indexPostsSlug}
//
// where indexPostsSlug calls table.Index("slug").Online(). The framework writes
// create index concurrently for PostgreSQL (db/schema_grammar.go:311), which
// refuses that in a transaction. The other databases get a plain index, so a test
// on SQLite passes, and the migration fails when it is deployed.
package online

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/mpyw/laravel-go-lint/internal/database/call"
	"github.com/mpyw/laravel-go-lint/internal/typename"
	"github.com/mpyw/laravel-go-lint/internal/variable"
)

// The report, with what to do, and the three things to do. The first takes what
// says which db.Migration it is.
const (
	format = "Online makes this migration fail on PostgreSQL, since PostgreSQL can't build an index online in a transaction: %s"

	outside = "add NoTransaction: true to "
	apart   = "move the index to a migration of its own, with NoTransaction: true"
	plain   = "remove Online, which the index of a new table doesn't need"
)

// flag is the field of db.Migration that runs a migration outside a transaction
// (db/migrate.go:185).
const flag = "NoTransaction"

// Run reports each index that a migration builds online in the transaction that
// the framework gives it. It is silent in a package that sets NoTransaction on its
// own, as list[i].NoTransaction = true does.
func Run(pass *analysis.Pass) {
	r := reader{pass: pass, decls: map[types.Object]*ast.FuncDecl{}, seen: map[*ast.BlockStmt]bool{}}
	for _, file := range pass.Files {
		for _, decl := range file.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok && fn.Body != nil {
				r.decls[pass.TypesInfo.Defs[fn.Name]] = fn
			}
		}
	}
	var migrations []*ast.CompositeLit
	set := false
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.CompositeLit)(nil), (*ast.SelectorExpr)(nil)}, func(n ast.Node) {
		switch n := n.(type) {
		case *ast.CompositeLit:
			if typename.Is(pass.TypesInfo.TypeOf(n), call.DB+".Migration") {
				migrations = append(migrations, n)
			}
		case *ast.SelectorExpr:
			set = set || n.Sel.Name == flag
		}
	})
	if set {
		return
	}
	for _, migration := range migrations {
		r.migration(migration)
	}
}

type reader struct {
	pass  *analysis.Pass
	decls map[types.Object]*ast.FuncDecl
	// seen holds the functions read, since two migrations may share one.
	seen map[*ast.BlockStmt]bool
}

// migration reads the function of lit, a db.Migration whose fields have keys, when
// it runs in a transaction.
func (r reader) migration(lit *ast.CompositeLit) {
	fields := map[string]ast.Expr{}
	for _, elt := range lit.Elts {
		if kv, ok := elt.(*ast.KeyValueExpr); ok {
			fields[kv.Key.(*ast.Ident).Name] = ast.Unparen(kv.Value)
		}
	}
	if without := fields[flag]; without != nil {
		if value := r.pass.TypesInfo.Types[without].Value; value == nil || constant.BoolVal(value) {
			return
		}
	}
	switch run := fields["Run"].(type) {
	case *ast.FuncLit:
		r.function(run.Type, run.Body, "this db.Migration")
	case *ast.Ident:
		if decl := r.decls[r.pass.TypesInfo.Uses[run]]; decl != nil {
			r.function(decl.Type, decl.Body, "the db.Migration that runs "+run.Name)
		}
	}
}

// function reports the indexes that a migration's function builds online. The
// migration is what a report calls the function's db.Migration.
func (r reader) function(typ *ast.FuncType, body *ast.BlockStmt, migration string) {
	names := typ.Params.List[0].Names
	if len(names) == 0 || r.seen[body] || r.asks(body) {
		return
	}
	r.seen[body] = true
	tx := r.pass.TypesInfo.Defs[names[0]].(*types.Var)
	if variable.Changed(r.pass.TypesInfo, body, tx) {
		return
	}
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			// It may run at another time, or never.
			return false
		case *ast.CallExpr:
			c := call.Of(r.pass.TypesInfo, n)
			if c.Owner != call.Schema || len(c.Args) != 3 || !r.is(c.Args[0], tx) {
				return true
			}
			// Only Create and Alter take a function third.
			define, ok := ast.Unparen(c.Args[2]).(*ast.FuncLit)
			if !ok {
				return true
			}
			fix := apart
			switch {
			case c.Name == "Create":
				fix = plain
			case r.only(body, n) && r.one(define):
				fix = outside + migration
			}
			r.indexes(define, fix)
		}

		return true
	})
}

// asks reports whether body asks a connection for its database, or whether it is
// in a transaction, itself or in a function of the application, such as isMySQL(c),
// and so may build the index only where it can. It may call the framework's method
// later, as a value.
func (r reader) asks(body *ast.BlockStmt) bool {
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.Ident:
			if fn, ok := r.pass.TypesInfo.Uses[n].(*types.Func); ok && fn.Pkg() != nil && fn.Pkg().Path() == call.DB {
				found = found || fn.Name() == "Dialect" || fn.Name() == "InTransaction"
			}
		case *ast.CallExpr:
			found = found || r.tells(n)
		}

		return !found
	})

	return found
}

// tells reports whether expr gives a context or a connection to a function that isn't
// the framework's, and that gives something else than an error for it.
func (r reader) tells(expr *ast.CallExpr) bool {
	if strings.HasPrefix(call.Of(r.pass.TypesInfo, expr).Owner, "go.laravel.com/") {
		return false
	}
	sig, ok := r.pass.TypesInfo.TypeOf(expr.Fun).Underlying().(*types.Signature)
	if !ok || sig.Results().Len() == 0 || typename.Is(sig.Results().At(0).Type(), "error") {
		return false
	}

	return slices.ContainsFunc(expr.Args, func(arg ast.Expr) bool {
		t := r.pass.TypesInfo.TypeOf(arg)

		return typename.Is(t, "context.Context") || typename.Is(t, "*"+call.DB+".DB")
	})
}

// only reports whether body does nothing but alter and to return its error, written
// as return alter or as if err := alter; err != nil { ... } and return nil.
func (r reader) only(body *ast.BlockStmt, alter *ast.CallExpr) bool {
	is := func(e ast.Expr) bool { return ast.Unparen(e) == alter }
	null := func(e ast.Expr) bool { return r.pass.TypesInfo.Types[e].IsNil() }
	switch first := body.List[0].(type) {
	case *ast.ReturnStmt:
		return slices.ContainsFunc(first.Results, is)
	case *ast.IfStmt:
		set, ok := first.Init.(*ast.AssignStmt)
		if !ok || !is(set.Rhs[0]) || first.Else != nil {
			return false
		}
		cond, ok := ast.Unparen(first.Cond).(*ast.BinaryExpr)
		if !ok || cond.Op != token.NEQ || !null(cond.Y) {
			return false
		}
		// A function with a result has more than an if without an else.
		last, ok := body.List[1].(*ast.ReturnStmt)

		return ok && len(last.Results) == 1 && null(last.Results[0])
	}

	return false
}

// one reports whether define, the function that Alter calls with its blueprint, does
// nothing but add one index. A second build that fails leaves the first index in
// place, and then the migration can't run again.
func (r reader) one(define *ast.FuncLit) bool {
	if len(define.Body.List) != 1 {
		return false
	}
	stmt, ok := define.Body.List[0].(*ast.ExprStmt)
	if !ok {
		return false
	}
	_, ok = call.Start(r.pass.TypesInfo, stmt.X)

	return ok
}

// indexes reports each index that define, the function that Create or Alter calls
// with its blueprint, adds with Online in the same expression. A primary key is
// never built online (db/schema_grammar.go:299).
func (r reader) indexes(define *ast.FuncLit, fix string) {
	blueprint := r.pass.TypesInfo.TypeOf(define).(*types.Signature).Params().At(0)
	if variable.Changed(r.pass.TypesInfo, define.Body, blueprint) {
		return
	}
	ast.Inspect(define.Body, func(n ast.Node) bool {
		if _, ok := n.(*ast.FuncLit); ok {
			return false
		}
		expr, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		// The only Online of what starts at a blueprint is an index's.
		c := call.Of(r.pass.TypesInfo, expr)
		if c.Name != "Online" {
			return true
		}
		if add, _ := call.Start(r.pass.TypesInfo, c.Receiver); add.Name != "Primary" && r.is(add.Receiver, blueprint) {
			r.pass.ReportRangef(c.Selector, format, fix)
		}

		return true
	})
}

// is reports whether e is v by its name.
func (r reader) is(e ast.Expr, v *types.Var) bool {
	id, ok := ast.Unparen(e).(*ast.Ident)

	return ok && r.pass.TypesInfo.Uses[id] == v
}
