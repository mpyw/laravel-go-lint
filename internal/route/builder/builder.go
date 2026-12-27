// Package builder reports the calls whose result is dropped of the functions
// and methods of go.laravel.com that return a changed copy, such as
// q.Where("active", "=", true), route.Middleware(auth.Authenticate{}), or
// log.With(ctx, "tenant", id) as a statement of its own. The framework says
// nothing: the query has no condition, no route gets the middleware, and no log line
// the tenant.
//
//declscope:core
package builder

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/typename"
)

// A Builder is a function whose only effect is its result.
type Builder struct {
	// Returns is the word for what it returns, such as "router".
	Returns string
	// Makes says that it makes a value, and isn't given one that it could change.
	Makes bool
	// Answers says that it makes a *web.Response, which is sent only when a handler
	// returns it, or an error, as web.JSON and queue.Release do. It never gives nil, as a check would.
	Answers bool
	// Refuses says that it may panic for a value that isn't nil, as db.Connection does
	// for a name that isn't configured. Code may call it to see whether it does.
	Refuses bool
	// Calls are the places of the arguments that it calls.
	Calls []int
}

// Run reports each call of a builder in a statement that drops its result, or that
// gives it to a variable that nothing reads.
func Run(pass *analysis.Pass) {
	runUnread(pass)
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	statements := []ast.Node{(*ast.ExprStmt)(nil), (*ast.AssignStmt)(nil), (*ast.GoStmt)(nil), (*ast.DeferStmt)(nil)}
	in.WithStack(statements, func(n ast.Node, push bool, stack []ast.Node) bool {
		if !push {
			return false
		}
		_, assigned := n.(*ast.AssignStmt)
		for _, e := range dropped(n) {
			call, ok := ast.Unparen(e).(*ast.CallExpr)
			if !ok {
				continue
			}
			fn, b, ok := called(pass, call)
			if !ok || meant(pass, call, assigned) || checked(pass, call, stack) || !quiet(pass, call, fn, b) {
				continue
			}
			switch {
			case b.Answers:
				fix := ""
				if returned(pass, call, stack) {
					fix = ": return it"
				}
				pass.ReportRangef(call, "this %s %s, since its %s isn't returned%s", fn.Name(), answers[b.Returns], b.Returns, fix)
			case b.Makes:
				pass.ReportRangef(call, "this %s does nothing, since it returns %s, which is dropped: use the %s it returns", fn.Name(), typename.WithArticle("new "+b.Returns), b.Returns)
			default:
				fix := "use the " + b.Returns + " it returns"
				if code := kept(pass, call, fn, stack); code != "" {
					fix = "write " + code
				}
				pass.ReportRangef(call, "this %s changes nothing, since it returns a new %s, which is dropped: %s", fn.Name(), b.Returns, fix)
			}
		}

		return true
	})
}

// meant says whether code may drop a result on purpose: to see that the framework
// doesn't refuse a value with a panic, which _ = says, or that it does, or that the old
// value stays as it was, as a test may.
//
//declscope:shared // unread.go leaves such a call alone too
func meant(pass *analysis.Pass, call *ast.CallExpr, assigned bool) bool {
	test := strings.HasSuffix(pass.Fset.File(call.Pos()).Name(), "_test.go")

	return test && assigned || (test || assigned) && refuses(pass, call)
}

// checked says whether a dropped call may be a check of a value, since a function around the
// statement, whose nodes stack has, recovers from the panic for a wrong one.
//
//declscope:shared // unread.go leaves such a call alone too
func checked(pass *analysis.Pass, call *ast.CallExpr, stack []ast.Node) bool {
	return slices.ContainsFunc(stack, func(n ast.Node) bool { return recovers(pass, n) }) && refuses(pass, call)
}

// recovers says whether n is a function that defers one that calls recover.
func recovers(pass *analysis.Pass, n ast.Node) bool {
	var body *ast.BlockStmt
	switch n := n.(type) {
	case *ast.FuncDecl:
		body = n.Body
	case *ast.FuncLit:
		body = n.Body
	}
	// A function that is written in assembly has none, and a type in its head may hold a statement.
	if body == nil {
		return false
	}
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		if later, ok := n.(*ast.DeferStmt); ok {
			found = found || callsRecover(pass, later.Call)
		}
		_, inner := n.(*ast.FuncLit)

		return !inner && !found
	})

	return found
}

// callsRecover says whether the function of a deferred call, a literal or one that the package
// declares, calls recover.
func callsRecover(pass *analysis.Pass, call *ast.CallExpr) bool {
	var body ast.Node
	if lit, ok := ast.Unparen(call.Fun).(*ast.FuncLit); ok {
		body = lit.Body
	} else if fn := typeutil.StaticCallee(pass.TypesInfo, call); fn != nil {
		for _, file := range pass.Files {
			for _, decl := range file.Decls {
				if d, ok := decl.(*ast.FuncDecl); ok && pass.TypesInfo.Defs[d.Name] == fn.Origin() {
					body = d
				}
			}
		}
	}
	found := false
	if body != nil {
		ast.Inspect(body, func(n ast.Node) bool {
			id, ok := n.(*ast.Ident)
			found = found || ok && pass.TypesInfo.Uses[id] == types.Universe.Lookup("recover")

			return !found
		})
	}

	return found
}

// refuses says whether a builder in an expression may refuse its value: the call itself,
// one before it in the chain, one in an argument, or one in a function that it is given.
func refuses(pass *analysis.Pass, e ast.Expr) bool {
	may := false
	ast.Inspect(e, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok {
			_, b, _ := called(pass, call)
			may = may || b.Refuses
		}

		return !may
	})

	return may
}

// returned says whether the function around a statement can return what a call gives, the
// last node of stack being the statement. After go or defer, it has gone on by then.
func returned(pass *analysis.Pass, call *ast.CallExpr, stack []ast.Node) bool {
	switch stack[len(stack)-1].(type) {
	case *ast.GoStmt, *ast.DeferStmt:
		return false
	}
	var results *types.Tuple
	for _, n := range stack {
		switch n := n.(type) {
		case *ast.FuncDecl:
			results = pass.TypesInfo.Defs[n.Name].(*types.Func).Signature().Results()
		case *ast.FuncLit:
			results = pass.TypesInfo.TypeOf(n).(*types.Signature).Results()
		}
	}

	return results.Len() > 0 && types.Identical(results.At(results.Len()-1).Type(), pass.TypesInfo.TypeOf(call))
}

// kept is the code that keeps what call gives, which stack drops, in the local variable that
// call changes a copy of. It is "" where the code after it reads the variable nowhere but in
// such a call, since a parameter of the caller stays as it was.
func kept(pass *analysis.Pass, call *ast.CallExpr, fn *types.Func, stack []ast.Node) string {
	switch stack[len(stack)-1].(type) {
	case *ast.GoStmt, *ast.DeferStmt:
		return ""
	}
	from, given := ast.Expr(nil), "(…)"
	if sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr); ok && fn.Signature().Recv() != nil {
		from = sel.X
	} else if len(call.Args) > 0 {
		from, given = call.Args[0], "("+types.ExprString(call.Args[0])+", …)"
	}
	id, ok := from.(*ast.Ident)
	if !ok {
		return ""
	}
	v, ok := pass.TypesInfo.Uses[id].(*types.Var)
	if !ok || v.Parent() == nil || v.Parent() == v.Pkg().Scope() || !types.AssignableTo(pass.TypesInfo.TypeOf(call), v.Type()) {
		return ""
	}
	function := stack[0]
	for _, n := range stack {
		switch n.(type) {
		case *ast.FuncDecl, *ast.FuncLit:
			function = n
		}
	}
	read := false
	ast.Inspect(function, func(n ast.Node) bool {
		if s, ok := n.(*ast.ExprStmt); ok {
			if other, ok := ast.Unparen(s.X).(*ast.CallExpr); ok && startOf(pass, other) != nil {
				return false
			}
		}
		other, ok := n.(*ast.Ident)
		read = read || ok && other.Pos() > call.End() && pass.TypesInfo.Uses[other] == v

		return !read
	})
	if !read {
		return ""
	}

	return id.Name + " = " + types.ExprString(call.Fun) + given
}

// answers are what a function that Answers doesn't do when its result is dropped, by the
// word of what it returns.
var answers = map[string]string{"error": "does nothing", "response": "sends nothing"}

// called is the builder that a call names.
//
//declscope:shared // unread.go names the builder with it
func called(pass *analysis.Pass, call *ast.CallExpr) (*types.Func, Builder, bool) {
	fn := typeutil.StaticCallee(pass.TypesInfo, call)
	if fn == nil || fn.Pkg() == nil || !strings.HasPrefix(fn.Pkg().Path(), "go.laravel.com") {
		return nil, Builder{}, false
	}
	b, ok := Builders[fn.Origin().FullName()]

	return fn, b, ok
}

// startOf is the variable that a chain of builders starts from, as q in
// q.Where("id", ">", 1).Limit(5) or ctx in log.With(ctx, "tenant", id).
//
//declscope:shared // unread.go looks for the variable in the call that is assigned to it
func startOf(pass *analysis.Pass, call *ast.CallExpr) *ast.Ident {
	for {
		fn, b, ok := called(pass, call)
		if !ok || b.Makes || !quiet(pass, call, fn, b) {
			return nil
		}
		// Each builder that isn't a method is given the value that it copies first.
		var from ast.Expr
		if sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr); ok && fn.Signature().Recv() != nil {
			from = sel.X
		} else {
			from = call.Args[0]
		}
		switch x := ast.Unparen(from).(type) {
		case *ast.Ident:
			return x
		case *ast.CallExpr:
			call = x
		default:
			return nil
		}
	}
}

// quiet says whether the functions that a builder calls, such as that of
// WhereGroup, are written in the call and have no effect either.
func quiet(pass *analysis.Pass, call *ast.CallExpr, fn *types.Func, b Builder) bool {
	if len(b.Calls) == 0 || len(call.Args) == 0 {
		return true
	}
	// (*db.Query).WhereGroup(q, f) is given its receiver first.
	first := 0
	if sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr); ok {
		if s := pass.TypesInfo.Selections[sel]; s != nil && s.Kind() == types.MethodExpr {
			first = 1
		}
	}
	if _, several := pass.TypesInfo.TypeOf(call.Args[0]).(*types.Tuple); several {
		return false
	}
	last := first + fn.Signature().Params().Len() - 1
	for _, place := range b.Calls {
		for i := first + place; i < len(call.Args) && (i == first+place || i > last); i++ {
			lit, ok := ast.Unparen(call.Args[i]).(*ast.FuncLit)
			if !ok || !harmlessly(pass, lit) {
				return false
			}
		}
	}

	return true
}

// harmlessly says whether a function literal only makes what it returns: what it
// assigns to is its own, and what it calls has no effect.
func harmlessly(pass *analysis.Pass, lit *ast.FuncLit) bool {
	own := func(e ast.Expr) bool {
		id, ok := e.(*ast.Ident)
		if !ok {
			return false
		}
		obj := pass.TypesInfo.ObjectOf(id)

		return obj == nil || lit.Pos() <= obj.Pos() && obj.Pos() < lit.End()
	}
	ok := true
	ast.Inspect(lit.Body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.SendStmt, *ast.GoStmt, *ast.DeferStmt, *ast.SelectStmt, *ast.RangeStmt:
			ok = false
		case *ast.UnaryExpr:
			ok = ok && n.Op != token.ARROW
		case *ast.IncDecStmt:
			ok = ok && own(n.X)
		case *ast.AssignStmt:
			ok = ok && !slices.ContainsFunc(n.Lhs, func(e ast.Expr) bool { return !own(e) })
		case *ast.CallExpr:
			if !pass.TypesInfo.Types[n.Fun].IsType() {
				fn, b, known := called(pass, n)
				ok = ok && known && quiet(pass, n, fn, b)
			}
		}

		return ok
	})

	return ok
}

// dropped are the expressions of a statement whose values it drops.
func dropped(n ast.Node) []ast.Expr {
	switch n := n.(type) {
	case *ast.ExprStmt:
		return []ast.Expr{n.X}
	case *ast.GoStmt:
		return []ast.Expr{n.Call}
	case *ast.DeferStmt:
		return []ast.Expr{n.Call}
	}
	// One call that gives several values isn't a builder's, which gives one,
	// so only the first of the names is read then.
	assign := n.(*ast.AssignStmt)
	var out []ast.Expr
	for i, value := range assign.Rhs {
		if id, ok := assign.Lhs[i].(*ast.Ident); ok && id.Name == "_" {
			out = append(out, value)
		}
	}

	return out
}
