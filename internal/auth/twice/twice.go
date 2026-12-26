// Package twice reports two of one thing for which auth takes only one: two auth.Session
// middleware in one stack, and two providers of one user type in laravel.Options.Users.
package twice

import (
	"go/ast"
	"go/types"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/app/removed"
	"github.com/mpyw/laravel-go-lint/internal/auth/setup"
	"github.com/mpyw/laravel-go-lint/internal/model/schema"
	"github.com/mpyw/laravel-go-lint/internal/program"
)

const (
	framework = "go.laravel.com"
	authPath  = framework + "/auth"
)

// Run reports, outside tests, each auth.Session whose place a later one of another user
// type takes, and each second provider of a user type in the options.
func Run(pass *analysis.Pass) {
	if program.Framework(pass.Pkg) {
		return
	}
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	test := func(n ast.Node) bool { return strings.HasSuffix(pass.Fset.File(n.Pos()).Name(), "_test.go") }
	in.Preorder([]ast.Node{(*ast.CallExpr)(nil), (*ast.BlockStmt)(nil)}, func(n ast.Node) {
		if test(n) {
			return
		}
		switch n := n.(type) {
		case *ast.CallExpr:
			routeMiddleware(pass, n)
		case *ast.BlockStmt:
			stacks(pass, n)
		}
	})
	for _, list := range setup.Lists(pass, in) {
		if !test(list) {
			providers(pass, list)
		}
	}
}

// A guard is an auth.Session of user, given at arg.
type guard struct {
	user types.Type
	arg  ast.Expr
}

// guards gives the auth.Session values among args.
func guards(pass *analysis.Pass, args []ast.Expr) (found []guard) {
	for _, arg := range args {
		t := pass.TypesInfo.TypeOf(arg)
		if pointer, ok := types.Unalias(t).(*types.Pointer); ok {
			t = pointer.Elem()
		}
		named, ok := types.Unalias(t).(*types.Named)
		if ok && named.Obj().Pkg() != nil && named.Obj().Pkg().Path() == authPath && named.Obj().Name() == "Session" && named.TypeArgs().Len() == 1 {
			found = append(found, guard{named.TypeArgs().At(0), arg})
		}
	}

	return found
}

// replaced reports each guard of a stack, in the order that the stack runs them, whose
// place the last one takes (internal/authguard/authguard.go:21).
func replaced(pass *analysis.Pass, stack []guard, in string) {
	if len(stack) < 2 {
		return
	}
	last := stack[len(stack)-1]
	for _, g := range stack[:len(stack)-1] {
		if types.Identical(g.user, last.user) {
			continue
		}
		words := schema.TypeWords("auth.Session[%s] logs no one in on "+in+", since auth.Session[%s] runs after it and takes its place: keep one of them", g.user, last.user)
		if words != "" {
			pass.ReportRangef(g.arg, "%s", words)
		}
	}
}

// routeMiddleware reports the guards of one call of a route's Middleware.
func routeMiddleware(pass *analysis.Pass, call *ast.CallExpr) {
	fn := typeutil.StaticCallee(pass.TypesInfo, call)
	if fn == nil || fn.Name() != "Middleware" || fn.Signature().Recv() == nil || fn.Pkg().Path() != framework+"/routing" || call.Ellipsis.IsValid() {
		return
	}
	replaced(pass, guards(pass, call.Args), "this route")
}

// stacks reports the guards that the statements of one block append to the same stack of an
// application. A block that takes a middleware out of a stack is left alone, and so is one
// that prepends to it, whose guard runs before the session starts unless more is prepended.
func stacks(pass *analysis.Pass, block *ast.BlockStmt) {
	added := map[string][]guard{}
	var names []string
	for _, stmt := range block.List {
		switch {
		case sets(pass, stmt):
			return
		case leaves(stmt):
			// What follows may not run.
			added, names = map[string][]guard{}, nil
		}
		expr, ok := stmt.(*ast.ExprStmt)
		if !ok {
			continue
		}
		call, ok := expr.X.(*ast.CallExpr)
		if !ok || call.Ellipsis.IsValid() {
			continue
		}
		name, stack, of := removed.Method(pass, call)
		switch {
		case name == "Remove" || name == "Replace" || name == "Prepend":
			return
		case stack != "" && name == "Append":
			key := types.ExprString(of) + "." + stack
			if _, ok := added[key]; !ok {
				names = append(names, key)
			}
			added[key] = append(added[key], guards(pass, call.Args)...)
		}
	}
	for _, key := range names {
		replaced(pass, added[key], key)
	}
}

// sets reports whether stmt assigns an application's middleware, or one of its stacks.
func sets(pass *analysis.Pass, stmt ast.Stmt) bool {
	assign, ok := stmt.(*ast.AssignStmt)

	return ok && slices.ContainsFunc(assign.Lhs, func(lhs ast.Expr) bool {
		t := pass.TypesInfo.TypeOf(lhs)

		return t != nil && (removed.Named(t, framework+"/web") == "Stack" || removed.Named(t, framework) == "Middleware")
	})
}

// leaves reports whether stmt may leave the statements around it.
func leaves(stmt ast.Stmt) bool {
	found := false
	ast.Inspect(stmt, func(n ast.Node) bool {
		switch n.(type) {
		case *ast.ReturnStmt, *ast.BranchStmt:
			found = true
		}

		return true
	})

	return found
}

// providers reports the first provider of a list whose user type an earlier one has, as
// laravel.New does (users.go:31).
func providers(pass *analysis.Pass, lit *ast.CompositeLit) {
	var users, values []types.Type
	for _, elt := range lit.Elts {
		call, ok := setup.Element(elt).(*ast.CallExpr)
		if !ok {
			continue
		}
		user := userOf(pass.TypesInfo, call)
		if user == nil {
			continue
		}
		value := pass.TypesInfo.TypeOf(call.Args[0])
		at := slices.IndexFunc(users, func(t types.Type) bool { return types.Identical(t, user) })
		if at < 0 {
			users, values = append(users, user), append(values, value)
			continue
		}
		// %T writes the type that a value of an interface holds, which isn't known.
		if types.IsInterface(value) || types.IsInterface(values[at]) {
			return
		}
		if words := schema.TypeWords("Options.Users has two for %s, %s and %s: keep one", user, values[at], value); words != "" {
			pass.ReportRangef(call, "%s", words)
		}

		return
	}
}

// userOf returns the user type of a call of laravel.Users, or nil for any other call.
func userOf(info *types.Info, call *ast.CallExpr) types.Type {
	fn := typeutil.StaticCallee(info, call)
	if fn == nil || fn.Origin().FullName() != framework+".Users" {
		return nil
	}
	fun := ast.Unparen(call.Fun)
	if index, ok := fun.(*ast.IndexExpr); ok {
		fun = ast.Unparen(index.X)
	}
	if sel, ok := fun.(*ast.SelectorExpr); ok {
		fun = sel.Sel
	}

	return info.Instances[fun.(*ast.Ident)].TypeArgs.At(0)
}
