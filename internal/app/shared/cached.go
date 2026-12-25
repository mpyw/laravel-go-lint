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
)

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
	in.WithStack([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node, push bool, stack []ast.Node) bool {
		if !push || strings.HasSuffix(pass.Fset.Position(n.Pos()).Filename, "_test.go") {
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
	reads := cachedReads{info: pass.TypesInfo, tainted: map[types.Object]string{}}
	// The variables around the call, and those of the function.
	reads.follow(cachedOutermost(stack))
	// A call that runs only for some visitors may have a key for them alone.
	if slices.ContainsFunc(stack, reads.asks) {
		return
	}
	read := reads.returned(fill)
	if read == "" {
		return
	}
	context := types.ExprString(call.Args[0])
	quoted := constant.StringVal(key)
	who, fix := "user", `add the user's ID to the key, as in `+strconv.Quote(strings.TrimSuffix(quoted, ":")+":")+`+auth.ID(`+context+`)`
	if strings.HasSuffix(read, "Session()") {
		who, fix = "visitor", "put what it reads into the key"
	}
	pass.ReportRangef(call.Args[1], "every %s gets what the first one cached under %s, since the function reads %s: %s", who, strconv.Quote(quoted), read, fix)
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
}

// follow marks the variables of code that get such a value, however they get it.
func (r cachedReads) follow(code ast.Node) {
	for grew := true; grew; {
		grew = false
		mark := func(to []ast.Expr, from []ast.Expr) {
			for i, e := range to {
				id, ok := ast.Unparen(e).(*ast.Ident)
				if !ok || len(from) == 0 {
					continue
				}
				v := r.info.ObjectOf(id)
				read := r.source(from[min(i, len(from)-1)], false)
				if v != nil && read != "" && r.tainted[v] == "" {
					r.tainted[v], grew = read, true
				}
			}
		}
		ast.Inspect(code, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.AssignStmt:
				mark(n.Lhs, n.Rhs)
			case *ast.ValueSpec:
				names := make([]ast.Expr, len(n.Names))
				for i, name := range n.Names {
					names[i] = name
				}
				mark(names, n.Values)
			case *ast.RangeStmt:
				mark([]ast.Expr{n.Key, n.Value}, []ast.Expr{n.X})
			}

			return true
		})
	}
}

// source is the call that e's value comes from, such as auth.ID, or "". With all, a
// comparison with nobody and a check of auth count too, as they do in a condition.
func (r cachedReads) source(e ast.Expr, all bool) (read string) {
	ast.Inspect(e, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.BinaryExpr:
			// Whether anyone is signed in says nothing of who.
			return all || n.Op != token.EQL && n.Op != token.NEQ || !r.isNobody(n.X) && !r.isNobody(n.Y)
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
				return all
			}
		}

		return read == ""
	})

	return read
}

// isNobody reports whether e is nil or "", which stand for a guest.
func (r cachedReads) isNobody(e ast.Expr) bool {
	v := r.info.Types[e]

	return v.IsNil() || v.Value != nil && v.Value.Kind() == constant.String && constant.StringVal(v.Value) == ""
}

// asks reports whether n runs what is in it only for some visitors.
func (r cachedReads) asks(n ast.Node) bool {
	switch n := n.(type) {
	case *ast.IfStmt:
		return r.source(n.Cond, true) != ""
	case *ast.SwitchStmt:
		return n.Tag != nil && r.source(n.Tag, true) != ""
	case *ast.CaseClause:
		return slices.ContainsFunc(n.List, func(e ast.Expr) bool { return r.source(e, true) != "" })
	}

	return false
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
			read = r.source(ret.Results[0], false)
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
