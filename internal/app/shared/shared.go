// Package shared reports writes, made while a request is served, to what every request
// shares: the application's one Config (config/config.go:34-35), and a feature flag that a
// package variable holds, which Before and ForGuests write (feature/feature.go:119-132). A
// function with a *web.Request parameter serves a request, and no other code is certain
// to run after the application has started. Line numbers are those of go.laravel.com
// v0.5.0.
package shared

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/testfile"
	"github.com/mpyw/laravel-go-lint/internal/variable"
)

const (
	feature = "go.laravel.com/feature"
	before  = "(*" + feature + ".Flag[S, V]).Before"
	guests  = "(*" + feature + ".Flag[S, V]).ForGuests"

	configFrom = "go.laravel.com/config.From"
	appConfig  = "(*go.laravel.com.App).Config"
)

// Run reports the writes in the functions that serve a request. Tests may write as they
// please, so test files are left alone.
func Run(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	nodes := []ast.Node{(*ast.CallExpr)(nil), (*ast.AssignStmt)(nil), (*ast.IncDecStmt)(nil)}
	in.WithStack(nodes, func(n ast.Node, push bool, stack []ast.Node) bool {
		if !push || !serving(pass.TypesInfo, stack) || strings.HasSuffix(pass.Fset.Position(n.Pos()).Filename, "_test.go") {
			return true
		}
		switch n := n.(type) {
		case *ast.CallExpr:
			flag(pass, n)
		case *ast.IncDecStmt:
			write(pass, stack, n.X)
		case *ast.AssignStmt:
			for _, lhs := range n.Lhs {
				write(pass, stack, lhs)
			}
		}

		return true
	})
}

// serving reports whether a function around the node has a *web.Request parameter.
func serving(info *types.Info, stack []ast.Node) bool {
	return slices.ContainsFunc(stack, func(n ast.Node) bool { return serves(info, n) })
}

// serves reports whether n is a function with a *web.Request parameter.
func serves(info *types.Info, n ast.Node) bool {
	params, _ := parameters(info, n)

	return slices.ContainsFunc(params, func(v *types.Var) bool { return isRequest(v.Type()) })
}

// parameters are those of a function, with a method's receiver. It is false for another
// node.
func parameters(info *types.Info, n ast.Node) ([]*types.Var, bool) {
	var t types.Type
	switch f := n.(type) {
	case *ast.FuncDecl:
		t = info.Defs[f.Name].Type()
	case *ast.FuncLit:
		t = info.TypeOf(f)
	default:
		return nil, false
	}
	sig := t.(*types.Signature)
	params := slices.Collect(sig.Params().Variables())
	if recv := sig.Recv(); recv != nil {
		params = append(params, recv)
	}

	return params, true
}

func isRequest(t types.Type) bool {
	p, ok := types.Unalias(t).(*types.Pointer)
	if !ok {
		return false
	}
	named, ok := types.Unalias(p.Elem()).(*types.Named)

	return ok && named.Obj().Pkg() != nil && named.Obj().Pkg().Path() == "go.laravel.com/web" && named.Obj().Name() == "Request"
}

// write reports lhs when it writes into the Config that every request shares: a chain of
// fields, elements, and pointers from config.From(r) or app.Config(). The report gives no
// fix: the write may be for one user, as after a check of who that is, and one made before
// the application starts is for everyone.
func write(pass *analysis.Pass, stack []ast.Node, lhs ast.Expr) {
	for e := lhs; ; {
		switch x := ast.Unparen(e).(type) {
		case *ast.SelectorExpr:
			e = x.X
		case *ast.IndexExpr:
			e = x.X
		case *ast.StarExpr:
			e = x.X
		case *ast.CallExpr:
			if !isConfig(pass.TypesInfo, stack, x) {
				return
			}
			pass.ReportRangef(lhs, "this changes the configuration of every request, since they all share one Config")

			return
		default:
			return
		}
	}
}

// isConfig reports whether call gives the Config of the application that serves the
// request: config.From of the request or its context, or the Config method of an App that
// lasts. A handler that makes an application of its own may change that one.
func isConfig(info *types.Info, stack []ast.Node, call *ast.CallExpr) bool {
	switch nameOf(info, call) {
	case configFrom:
		of := ast.Unparen(call.Args[0])
		if c, ok := of.(*ast.CallExpr); ok && len(c.Args) == 0 {
			// r.Context().
			if sel, ok := ast.Unparen(c.Fun).(*ast.SelectorExpr); ok && sel.Sel.Name == "Context" {
				of = sel.X
			}
		}

		return lasts(info, stack, of)
	case appConfig:
		// A method is only called through a selector.
		return lasts(info, stack, ast.Unparen(call.Fun).(*ast.SelectorExpr).X)
	}

	return false
}

// lasts reports whether e is what the function was given, and not made by it: a parameter
// that nothing changes, of the outermost function of stack or of one that serves a
// request, a package variable, or a field of either.
func lasts(info *types.Info, stack []ast.Node, e ast.Expr) bool {
	var id *ast.Ident
	switch x := ast.Unparen(e).(type) {
	case *ast.Ident:
		id = x
	case *ast.SelectorExpr:
		if info.Selections[x] != nil {
			return lasts(info, stack, x.X)
		}
		id = x.Sel
	default:
		return false
	}
	v, _ := info.Uses[id].(*types.Var)
	if v == nil {
		return false
	}
	if v.Parent() == v.Pkg().Scope() {
		return true
	}
	outermost := true
	for _, n := range stack {
		params, ok := parameters(info, n)
		if !ok {
			continue
		}
		if (outermost || serves(info, n)) && slices.Contains(params, v) {
			return !variable.Changed(info, n, v)
		}
		outermost = false
	}

	return false
}

func nameOf(info *types.Info, call *ast.CallExpr) string {
	fn, _ := typeutil.Callee(info, call).(*types.Func)
	if fn == nil {
		return ""
	}

	return fn.Origin().FullName()
}

// flag reports a Before or ForGuests of a flag that a package variable holds. The report
// gives no fix, as that of a write gives none: where the flag is defined, no condition
// around the call holds.
func flag(pass *analysis.Pass, call *ast.CallExpr) {
	name := nameOf(pass.TypesInfo, call)
	if name != before && name != guests {
		return
	}
	// A method is only called through a selector.
	sel := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	v := packageVariable(pass.TypesInfo, sel.X)
	if v == nil {
		return
	}
	pass.ReportRangef(sel.Sel, "this changes %s for every request, since they all share the flag", v.Name())
}

// packageVariable is the package variable that e reads, itself or through calls of Before and
// ForGuests, which return the flag, or nil.
func packageVariable(info *types.Info, e ast.Expr) *types.Var {
	var id *ast.Ident
	switch x := ast.Unparen(e).(type) {
	case *ast.Ident:
		id = x
	case *ast.SelectorExpr:
		// A field has no scope, so it isn't a package variable.
		id = x.Sel
	case *ast.CallExpr:
		if name := nameOf(info, x); name != before && name != guests {
			return nil
		}
		// A method is only called through a selector.
		return packageVariable(info, ast.Unparen(x.Fun).(*ast.SelectorExpr).X)
	default:
		return nil
	}
	v, _ := info.Uses[id].(*types.Var)
	// A method expression may name the type through an alias, which is no variable.
	if v == nil || v.Parent() != v.Pkg().Scope() {
		return nil
	}

	return v
}

// A value of the cache is stored for every visitor. So the value that the function of
// Remember or Flexible computes for the first one is what each gets until it expires
// (cache/cache.go:382-397, :405-440). The report is of a key that is a constant, when
// what the function returns is made of what it reads of who is signed in, or of the
// session.

const (
	cachedPackage = "go.laravel.com/cache"
	cachedAuth    = "go.laravel.com/auth."
	cachedRequest = "(*go.laravel.com/web.Request)."
)

// cachedFills are the functions that store what their function returns, each with whether
// it is a method, whose receiver is then asked for.
var cachedFills = map[string]bool{
	cachedPackage + ".Remember":               false,
	cachedPackage + ".Flexible":               false,
	"(*" + cachedPackage + ".Cache).Remember": true,
	"(*" + cachedPackage + ".Cache).Flexible": true,
}

// Cached reports each call that stores one visitor's value under a key for all.
func Cached(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	tests := testfile.Of(pass)
	in.WithStack([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node, push bool, stack []ast.Node) bool {
		if !push || tests.Has(n.Pos()) {
			return true
		}
		cachedCall(pass, n.(*ast.CallExpr), stack)

		return true
	})
}

// cachedCall reports call, when it is one of cachedFills under a constant key.
func cachedCall(pass *analysis.Pass, call *ast.CallExpr, stack []ast.Node) {
	name := nameOf(pass.TypesInfo, call)
	method, ok := cachedFills[name]
	// A function given as a value has no literal to read, and one call of several
	// results may give all the arguments.
	if !ok || len(call.Args) < 4 || method && !cachedStore(pass.TypesInfo, call) {
		return
	}
	// The context, the key, one or two durations, and the function.
	key := pass.TypesInfo.Types[call.Args[1]].Value
	fill, isLiteral := ast.Unparen(call.Args[len(call.Args)-1]).(*ast.FuncLit)
	if key == nil || !isLiteral {
		return
	}
	// A value that lasts no time isn't stored (cache/cache.go:230-232).
	if ttl := pass.TypesInfo.Types[call.Args[len(call.Args)-2]].Value; ttl != nil && constant.Sign(ttl) <= 0 {
		return
	}
	reads := cachedReads{info: pass.TypesInfo, tainted: map[types.Object]string{}, computed: map[types.Object]bool{}, lengths: map[types.Object]bool{}}
	// The variables around the call, and those of the function. One that gets the user
	// after the call may hold nobody in it.
	reads.follow(cachedOutermost(stack), call.End())
	// A call that runs only for some visitors may have a key for them alone.
	if cachedConditional(stack) || reads.guarded(cachedOutermost(stack), call.Pos()) {
		return
	}
	read := reads.returned(fill)
	if read == "" {
		return
	}
	context := types.ExprString(call.Args[0])
	quoted := constant.StringVal(key)
	who, fix := "user", "write "+strconv.Quote(strings.TrimSuffix(quoted, ":")+":")+`+auth.ID(`+context+`)`
	if strings.HasSuffix(read, "Session()") {
		who, fix = "visitor", "put what it reads into the key"
	}
	pass.ReportRangef(call.Args[1], "every %[1]s sees the value of the first %[1]s, since the function reads %[2]s and the key is %[3]s for all: %[4]s", who, read, strconv.Quote(quoted), fix)
}

// cachedStore reports whether the cache that the method of call is called on is one of the
// application's stores, which every visitor shares: cache.Use, cache.Memo, cache.From, or
// a Memo of one. A cache that the application made may have a prefix for one user.
func cachedStore(info *types.Info, call *ast.CallExpr) bool {
	// A method is only called through a selector, once its type arguments are off.
	fun := ast.Unparen(call.Fun)
	if instance, ok := fun.(*ast.IndexExpr); ok {
		fun = ast.Unparen(instance.X)
	}
	for on := ast.Unparen(fun.(*ast.SelectorExpr).X); ; {
		made, ok := on.(*ast.CallExpr)
		if !ok {
			return false
		}
		switch nameOf(info, made) {
		case cachedPackage + ".Use", cachedPackage + ".Memo", cachedPackage + ".From":
			return true
		case "(*" + cachedPackage + ".Cache).Memo":
			on = ast.Unparen(ast.Unparen(made.Fun).(*ast.SelectorExpr).X)
		default:
			return false
		}
	}
}

// cachedOutermost is the outermost function of stack, or its file in the value of a package
// variable.
func cachedOutermost(stack []ast.Node) ast.Node {
	i := slices.IndexFunc(stack, func(n ast.Node) bool {
		switch n.(type) {
		case *ast.FuncDecl, *ast.FuncLit:
			return true
		}

		return false
	})

	return stack[max(i, 0)]
}

// cachedReads finds what is made of who the visitor is.
type cachedReads struct {
	info *types.Info
	// tainted are the variables that hold such a value, each with what it was read with.
	tainted map[types.Object]string
	// computed are those that may hold what something else made of the user.
	computed map[types.Object]bool
	// lengths are those that hold a length.
	lengths map[types.Object]bool
}

// follow marks the variables of code that get such a value before end, however they get it.
func (r cachedReads) follow(code ast.Node, end token.Pos) {
	r.each(code, end, func(v types.Object, value ast.Expr) bool {
		grew := !r.lengths[v] && r.isLength(value)
		r.lengths[v] = r.lengths[v] || grew

		return grew
	})
	r.each(code, end, func(v types.Object, value ast.Expr) (grew bool) {
		read := r.source(value)
		if read == "" {
			return false
		}
		if r.tainted[v] == "" {
			r.tainted[v], grew = read, true
		}
		if !r.computed[v] && !r.isUser(value) {
			r.computed[v], grew = true, true
		}

		return grew
	})
}

// each gives mark each variable of code with each value that it gets before end, until mark
// learns nothing new.
func (r cachedReads) each(code ast.Node, end token.Pos, mark func(v types.Object, value ast.Expr) bool) {
	for grew := true; grew; {
		grew = false
		pairs := func(to []ast.Expr, from []ast.Expr) {
			for i, e := range to {
				id, ok := ast.Unparen(e).(*ast.Ident)
				if !ok || len(from) == 0 {
					continue
				}
				if v := r.info.ObjectOf(id); v != nil && mark(v, from[min(i, len(from)-1)]) {
					grew = true
				}
			}
		}
		ast.Inspect(code, func(n ast.Node) bool {
			if n != nil && n.Pos() > end {
				return false
			}
			switch n := n.(type) {
			case *ast.AssignStmt:
				pairs(n.Lhs, n.Rhs)
			case *ast.ValueSpec:
				names := make([]ast.Expr, len(n.Names))
				for i, name := range n.Names {
					names[i] = name
				}
				pairs(names, n.Values)
			case *ast.RangeStmt:
				pairs([]ast.Expr{n.Key, n.Value}, []ast.Expr{n.X})
			}

			return true
		})
	}
}

// source is the call that e's value comes from, such as auth.ID, or "". A comparison with
// nobody and a check of auth give no user, and nor does a value that only names its maker.
func (r cachedReads) source(e ast.Expr) (read string) {
	ast.Inspect(e, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.BinaryExpr:
			// Whether anyone is signed in says nothing of who.
			return !r.asksForAnyone(n)
		case *ast.CompositeLit:
			return !r.namesMaker(n)
		case *ast.Ident:
			if read == "" {
				read = r.tainted[r.info.Uses[n]]
			}
		case *ast.CallExpr:
			name := nameOf(r.info, n)
			switch {
			case name == cachedAuth+"ID", name == cachedAuth+"User":
				read = "auth." + name[len(cachedAuth):]
			case name == cachedRequest+"User":
				read = types.ExprString(selected(n)) + ".User"
			case name == cachedRequest+"Session":
				read = types.ExprString(selected(n)) + ".Session()"
			case strings.HasPrefix(name, cachedAuth):
				// What a check gives isn't the user.
				return false
			}
		}

		return read == ""
	})

	return read
}

// namesMaker reports whether e is a struct or a map that is the same for everyone, but for
// who made it: each field that holds a user holds the user itself, or a text of it, and
// another holds none, as in Report{Total: n, By: auth.ID(ctx)}.
func (r cachedReads) namesMaker(e *ast.CompositeLit) bool {
	switch r.info.TypeOf(e).Underlying().(type) {
	case *types.Struct, *types.Map:
	default:
		return false
	}
	shared := false
	for _, element := range e.Elts {
		if pair, ok := element.(*ast.KeyValueExpr); ok {
			element = pair.Value
		}
		if r.source(element) == "" {
			shared = true
		} else if !r.isUser(element) {
			return false
		}
	}

	return shared
}

// isUser reports whether e, which is made of a user, is only the user, a part of it, or a
// text of one. A function that is given the user and a context may ask for anything of the
// user, such as orders, and what a session holds is the visitor's own.
func (r cachedReads) isUser(e ast.Expr) bool {
	return !slices.ContainsFunc(slices.Collect(ast.Preorder(e)), func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.Ident:
			return r.computed[r.info.Uses[n]]
		case *ast.CallExpr:
			switch nameOf(r.info, n) {
			case cachedAuth + "ID", cachedAuth + "User":
				return false
			case cachedRequest + "Session":
				return true
			}
			given := append([]ast.Expr{n.Fun}, n.Args...)

			return slices.ContainsFunc(n.Args, r.isContext) && slices.ContainsFunc(given, func(part ast.Expr) bool { return r.source(part) != "" })
		}

		return false
	})
}

// isContext reports whether e is a context, as a *web.Request is too.
func (r cachedReads) isContext(e ast.Expr) bool {
	deadline, _, _ := types.LookupFieldOrMethod(r.info.TypeOf(e), true, nil, "Deadline")

	return deadline != nil
}

// asksForAnyone reports whether b compares with nobody: with nil or "", or the length of
// a text with 0, or with 1 as in len(id) >= 1, or with a number that isn't known.
func (r cachedReads) asksForAnyone(b *ast.BinaryExpr) bool {
	number := func(e ast.Expr, n int64) bool {
		v := r.info.Types[e].Value

		return v == nil || constant.Compare(constant.ToInt(v), token.EQL, constant.MakeInt64(n))
	}
	switch b.Op {
	case token.EQL, token.NEQ:
		if r.isNobody(b.X) || r.isNobody(b.Y) {
			return true
		}
	case token.LSS, token.LEQ, token.GTR, token.GEQ:
	default:
		return false
	}

	return r.isLength(b.X) && (number(b.Y, 0) || number(b.Y, 1) && (b.Op == token.LSS || b.Op == token.GEQ)) ||
		r.isLength(b.Y) && (number(b.X, 0) || number(b.X, 1) && (b.Op == token.GTR || b.Op == token.LEQ))
}

// isLength reports whether e is a length, or is made of one.
func (r cachedReads) isLength(e ast.Expr) bool {
	return slices.ContainsFunc(slices.Collect(ast.Preorder(e)), func(n ast.Node) bool {
		id, ok := n.(*ast.Ident)

		return ok && (r.info.Uses[id] == types.Universe.Lookup("len") || r.lengths[r.info.Uses[id]])
	})
}

// isNobody reports whether e is nil or "", which stand for a guest.
func (r cachedReads) isNobody(e ast.Expr) bool {
	v := r.info.Types[e]

	return v.IsNil() || v.Value != nil && v.Value.Kind() == constant.String && constant.StringVal(v.Value) == ""
}

// cachedConditional reports whether the last node of stack is in a branch, which only
// some visitors may take: the condition may hold what says who they are.
func cachedConditional(stack []ast.Node) bool {
	for i, n := range stack[:len(stack)-1] {
		switch n := n.(type) {
		case *ast.IfStmt:
			if stack[i+1] == ast.Node(n.Body) || stack[i+1] == n.Else {
				return true
			}
		case *ast.CaseClause, *ast.CommClause:
			return true
		}
	}

	return false
}

// guarded reports whether code may end before pos for some visitors: an if or a switch
// that returns before it, whose condition isn't one that says nothing of who they are.
func (r cachedReads) guarded(code ast.Node, pos token.Pos) (guarded bool) {
	ast.Inspect(code, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			// Its returns don't end the code around it.
			return n == code || n.End() > pos
		case *ast.IfStmt:
			guarded = guarded || n.End() < pos && !r.anyone(n.Cond) && returns(n)
		case *ast.SwitchStmt, *ast.TypeSwitchStmt, *ast.SelectStmt:
			guarded = guarded || n.End() < pos && returns(n)
		}

		return !guarded
	})

	return guarded
}

// anyone reports whether cond is the same for every visitor who is signed in: a
// comparison with nil or "", or a check of whether anyone is.
func (r cachedReads) anyone(cond ast.Expr) bool {
	switch x := ast.Unparen(cond).(type) {
	case *ast.BinaryExpr:
		return r.asksForAnyone(x)
	case *ast.UnaryExpr:
		call, ok := ast.Unparen(x.X).(*ast.CallExpr)

		return ok && nameOf(r.info, call) == cachedAuth+"Check"
	}

	return false
}

// returns reports whether a return of the function is in n.
func returns(n ast.Node) (found bool) {
	ast.Inspect(n, func(n ast.Node) bool {
		if _, ok := n.(*ast.ReturnStmt); ok {
			found = true
		}
		_, literal := n.(*ast.FuncLit)

		return !literal
	})

	return found
}

// returned is what the value that fill returns is read with, or "".
func (r cachedReads) returned(fill *ast.FuncLit) (read string) {
	var result types.Object
	if names := fill.Type.Results.List[0].Names; len(names) > 0 {
		result = r.info.Defs[names[0]]
	}
	ast.Inspect(fill.Body, func(n ast.Node) bool {
		if _, ok := n.(*ast.FuncLit); ok {
			return false
		}
		ret, ok := n.(*ast.ReturnStmt)
		switch {
		case !ok || read != "":
		case len(ret.Results) == 0:
			read = r.tainted[result]
		default:
			read = r.source(ret.Results[0])
		}

		return true
	})

	return read
}

// selected is what the method of call is called on.
func selected(call *ast.CallExpr) ast.Expr {
	fun := ast.Unparen(call.Fun)
	if instance, ok := fun.(*ast.IndexExpr); ok {
		fun = ast.Unparen(instance.X)
	}

	return fun.(*ast.SelectorExpr).X
}
