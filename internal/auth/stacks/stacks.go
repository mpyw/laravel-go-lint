// Package stacks reads the functions that change the middleware of an application, for the
// guards that they leave in its stacks: the values of auth.Session.
package stacks

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/mpyw/laravel-go-lint/internal/app/removed"
	"github.com/mpyw/laravel-go-lint/internal/model/schema"
	"github.com/mpyw/laravel-go-lint/internal/route/handler"
	"github.com/mpyw/laravel-go-lint/internal/route/registration"
	"github.com/mpyw/laravel-go-lint/internal/testfile"
)

const (
	framework = "go.laravel.com"
	authPath  = framework + "/auth"
)

// A Function is one that may be an application's middleware.
type Function struct {
	Name string
	// Web is the literal of the only guard of the web stack, or nil.
	Web ast.Node
	// Tokens is set when it is certain to turn personal access tokens on.
	Tokens bool
	// Replaced are the reports of the guards whose place a later one takes, and of the second
	// guard of a stack that takes one.
	Replaced []Replaced
}

// A Replaced is a report on a guard at Pos: Words, and the Advice that a hint gives, or "".
type Replaced struct {
	Pos           token.Pos
	Words, Advice string
}

// single is the error of the boot for a web stack with two guards, in an application whose API
// routes read tokens or the session (api_auth.go:27).
const single = "API authentication needs a single auth.Session in the web middleware group"

// Of reads each function of the package that may be an application's middleware, but
// for those that may take a guard out again.
func Of(pass *analysis.Pass, in *inspector.Inspector) (all []Function) {
	tests := testfile.Of(pass)
	for n := range in.PreorderSeq((*ast.FuncDecl)(nil), (*ast.FuncLit)(nil)) {
		if tests.Has(n.Pos()) {
			continue
		}
		var typ *ast.FuncType
		var body *ast.BlockStmt
		switch n := n.(type) {
		case *ast.FuncDecl:
			typ, body = n.Type, n.Body
		case *ast.FuncLit:
			typ, body = n.Type, n.Body
		}
		if body == nil || typ.Params.NumFields() == 0 || len(typ.Params.List[0].Names) == 0 {
			continue
		}
		param := typ.Params.List[0].Names[0]
		if removed.Named(pass.TypesInfo.TypeOf(param), framework) != "Middleware" {
			continue
		}
		added, ok := additions(pass, body, pass.TypesInfo.Defs[param])
		if !ok {
			continue
		}
		var name string
		switch n := n.(type) {
		case *ast.FuncDecl:
			name = pass.TypesInfo.Defs[n.Name].(*types.Func).FullName()
		case *ast.FuncLit:
			name = handler.Name(pass, n)
		}
		on := turnedOn(pass, body, pass.TypesInfo.Defs[param])
		f := Function{Name: name, Web: only(added["Web"]), Tokens: on["Tokens"]}
		// The boot makes a guard for API routes of the one of the web stack.
		stops := on["Tokens"] || on["StatefulAPI"]
		for _, stack := range []string{"Global", "Web", "API", "Reverb"} {
			if stack == "Web" && stops {
				// The boot looks at the user type of none, nor at what is between them.
				if guards := certain(added[stack]); len(guards) > 1 {
					f.Replaced = append(f.Replaced, Replaced{guards[1].Pos(), single, "keep one of them"})
				}
				continue
			}
			for _, d := range Overtaken(pass, added[stack], param.Name+"."+stack) {
				f.Replaced = append(f.Replaced, Replaced{d.Pos, d.Message, ""})
			}
		}
		all = append(all, f)
	}

	return all
}

// additions gives what body, of a middleware function with the parameter param, appends to
// each stack, in order. A nil stands for a middleware that may not be there, or for one that
// isn't a guard of a known type. It reports false when the body may leave early, may take a
// guard out, or uses param in a way that isn't followed.
func additions(pass *analysis.Pass, body *ast.BlockStmt, param types.Object) (added map[string][]ast.Expr, ok bool) {
	certain := map[*ast.CallExpr]bool{}
	for _, stmt := range body.List {
		if expr, ok := stmt.(*ast.ExprStmt); ok {
			if call, ok := ast.Unparen(expr.X).(*ast.CallExpr); ok {
				certain[call] = true
			}
		}
	}
	added, ok = map[string][]ast.Expr{}, !leaves(body)
	known := map[*ast.Ident]bool{}
	know := func(e ast.Expr) {
		if id, ok := ast.Unparen(e).(*ast.Ident); ok {
			known[id] = true
		}
	}
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.CallExpr:
			name, stack, of := removed.Method(pass, n)
			switch {
			case name == "":
			case name == "Append":
				know(of)
				for _, arg := range n.Args {
					if !certain[n] || guardUser(pass, arg) == nil {
						arg = nil
					}
					added[stack] = append(added[stack], arg)
				}
			case !n.Ellipsis.IsValid() && !slices.ContainsFunc(n.Args, func(arg ast.Expr) bool {
				return sessionUser(pass, arg) != nil || types.IsInterface(pass.TypesInfo.TypeOf(arg))
			}):
				// It changes middleware of other types alone.
				know(of)
			}
		case *ast.SelectorExpr:
			if removed.Setting(n.Sel.Name) {
				know(n.X)
			}
		case *ast.Ident:
			ok = ok && (pass.TypesInfo.Uses[n] != param || known[n])
		}

		return true
	})

	return added, ok
}

// turnedOn gives the settings, such as Tokens and StatefulAPI, that body, of a middleware
// function that doesn't leave early, is certain to set to true.
func turnedOn(pass *analysis.Pass, body *ast.BlockStmt, param types.Object) map[string]bool {
	// uses counts the names of each of the two, and sets the statements that set it to true.
	uses, sets := map[string]int{}, map[string]int{}
	setting := func(e ast.Expr) string {
		if sel, ok := e.(*ast.SelectorExpr); ok {
			if id, ok := ast.Unparen(sel.X).(*ast.Ident); ok && pass.TypesInfo.Uses[id] == param {
				return sel.Sel.Name
			}
		}

		return ""
	}
	ast.Inspect(body, func(n ast.Node) bool {
		if e, ok := n.(ast.Expr); ok {
			uses[setting(e)]++
		}

		return true
	})
	for _, stmt := range body.List {
		if set, ok := stmt.(*ast.AssignStmt); ok && len(set.Rhs) == 1 {
			if v := pass.TypesInfo.Types[set.Rhs[0]].Value; v != nil && v.Kind() == constant.Bool && constant.BoolVal(v) {
				sets[setting(ast.Unparen(set.Lhs[0]))]++
			}
		}
	}

	on := map[string]bool{}
	for name, times := range sets {
		on[name] = times == uses[name]
	}

	return on
}

// leaves reports whether body may leave its function, or jump, before its end.
func leaves(body *ast.BlockStmt) bool {
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.ReturnStmt:
			found = true
		case *ast.BranchStmt:
			found = found || n.Tok == token.GOTO
		}

		return true
	})

	return found
}

// guardUser gives the user type of e when it is an auth.Session, or nil for anything else, and
// for one of a type parameter.
func guardUser(pass *analysis.Pass, e ast.Expr) types.Type {
	user := sessionUser(pass, e)
	if user == nil || Generic(user) {
		return nil
	}

	return user
}

// sessionUser gives the type argument of e when it is an auth.Session, or nil.
func sessionUser(pass *analysis.Pass, e ast.Expr) types.Type {
	t := pass.TypesInfo.TypeOf(e)
	if removed.Named(t, authPath) != "Session" {
		return nil
	}
	if pointer, ok := types.Unalias(t).(*types.Pointer); ok {
		t = pointer.Elem()
	}

	return types.Unalias(t).(*types.Named).TypeArgs().At(0)
}

// LeftOut reports whether call is the Without of a router or a route that may leave out an
// auth.Session.
func LeftOut(pass *analysis.Pass, call *ast.CallExpr) bool {
	return RouterMethod(pass, call) == "Without" && slices.ContainsFunc(call.Args, func(e ast.Expr) bool {
		return sessionUser(pass, e) != nil || call.Ellipsis.IsValid() || types.IsInterface(pass.TypesInfo.TypeOf(e))
	})
}

// RouterMethod gives the name of the method of a router, or of a route, that call calls, or "".
func RouterMethod(pass *analysis.Pass, call *ast.CallExpr) string {
	name, _ := registration.RouterMethod(pass.TypesInfo, call)
	if name == "" {
		name, _ = registration.RouteMethod(pass.TypesInfo, call)
	}

	return name
}

// certain gives the guards of a stack without the nils.
func certain(stack []ast.Expr) []ast.Expr {
	return slices.DeleteFunc(slices.Clone(stack), func(e ast.Expr) bool { return e == nil })
}

// only gives the literal of the single guard of a stack, or nil.
func only(stack []ast.Expr) ast.Node {
	stack = certain(stack)
	if len(stack) != 1 {
		return nil
	}
	e := ast.Unparen(stack[0])
	if address, ok := e.(*ast.UnaryExpr); ok {
		e = ast.Unparen(address.X)
	}
	lit, ok := e.(*ast.CompositeLit)
	if !ok {
		return nil
	}

	return lit
}

// Overtaken reports each guard of a stack whose place a guard of another user type takes
// right after it (internal/authguard/authguard.go:48). A middleware between the two may read
// the user of the first, and a nil stands for one.
func Overtaken(pass *analysis.Pass, stack []ast.Expr, in string) (all []analysis.Diagnostic) {
	for start := 0; start < len(stack); start++ {
		end := start
		for end < len(stack) && stack[end] != nil && guardUser(pass, stack[end]) != nil {
			end++
		}
		if end == start {
			continue
		}
		last := guardUser(pass, stack[end-1])
		for _, e := range stack[start:end] {
			user := guardUser(pass, e)
			if types.Identical(user, last) {
				continue
			}
			words := schema.TypeWords("auth.Session[%s] logs no one in on "+in+", since the auth.Session[%s] after it replaces it: keep one of them", user, last)
			if words != "" {
				all = append(all, analysis.Diagnostic{Pos: e.Pos(), End: e.End(), Message: words})
			}
		}
		start = end
	}

	return all
}

// Generic reports whether t names a type parameter.
func Generic(t types.Type) bool {
	switch t := types.Unalias(t).(type) {
	case *types.TypeParam:
		return true
	case *types.Pointer:
		return Generic(t.Elem())
	case *types.Named:
		for arg := range t.TypeArgs().Types() {
			if Generic(arg) {
				return true
			}
		}
	}

	return false
}
