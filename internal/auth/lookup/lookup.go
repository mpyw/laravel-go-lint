// Package lookup reports a lookup of a user that returns a query's not-found error. auth
// asks a Find, a FindForLogin, a FindByEmail, and a guard of auth.Via for nil and nil when
// no user matches, and answers a request with any error that they give: a query's is a
// 404. So a user who is gone isn't logged out, and an unknown login gets no error on its
// form.
package lookup

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"
)

const (
	authPath  = "go.laravel.com/auth"
	modelPath = "go.laravel.com/model"
)

// gone says, for each lookup, what a user sees when it gives the not-found error. The
// key "" is a guard of auth.Via.
var gone = map[string]string{
	"Find":         "a session of a user who is gone gets a 404 on every page instead of being logged out, since Find",
	"FindForLogin": "a login that no user matches gets a 404 instead of an error on its form, since FindForLogin",
	"FindByEmail":  "a password reset for an address that no user has gets a 404, since FindByEmail",
	"":             "a request that no user matches gets a 404, not a 401 or a guest's page, since this guard of auth.Via",
}

// A lookup is a function that auth gets a user from.
type lookup struct {
	// kind is a key of gone.
	kind string
	// user is the type of the users that the function gives.
	user types.Type
	body *ast.BlockStmt
}

// Run reports each lookup of the package that returns the error of a query that finds one
// model, as it got it.
func Run(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	for _, found := range lookups(pass, in) {
		report(pass, found)
	}
}

// lookups returns the methods of the package's Users, and the functions of the package that
// auth.Via and RequestGuard.Or are given.
func lookups(pass *analysis.Pass, in *inspector.Inspector) []lookup {
	var found []lookup
	declared := map[types.Object]*ast.FuncDecl{}
	in.Preorder([]ast.Node{(*ast.FuncDecl)(nil)}, func(n ast.Node) {
		decl := n.(*ast.FuncDecl)
		method := pass.TypesInfo.Defs[decl.Name].(*types.Func)
		declared[method] = decl
		if _, ok := gone[method.Name()]; !ok || decl.Body == nil {
			return
		}
		signature := method.Type().(*types.Signature)
		if user := provided(signature); user != nil {
			found = append(found, lookup{method.Name(), user, decl.Body})
		}
	})
	in.Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		call := n.(*ast.CallExpr)
		if !guards(pass.TypesInfo, call) {
			return
		}
		guard := ast.Unparen(call.Args[0])
		signature, ok := pass.TypesInfo.TypeOf(guard).Underlying().(*types.Signature)
		if !ok {
			// auth.Via(nil) panics at boot.
			return
		}
		user := userResult(signature)
		var object types.Object
		switch guard := guard.(type) {
		case *ast.FuncLit:
			found = append(found, lookup{"", user, guard.Body})
			return
		case *ast.Ident:
			object = pass.TypesInfo.Uses[guard]
		case *ast.SelectorExpr:
			object = pass.TypesInfo.Uses[guard.Sel]
		}
		if decl := declared[object]; decl != nil && decl.Body != nil {
			found = append(found, lookup{"", user, decl.Body})
			// A function that several guards are given is one lookup.
			delete(declared, object)
		}
	})

	return found
}

// guards reports whether call gives auth.Via or RequestGuard.Or its function.
func guards(info *types.Info, call *ast.CallExpr) bool {
	fn := typeutil.StaticCallee(info, call)

	return fn != nil && fn.Pkg() != nil && fn.Pkg().Path() == authPath && (fn.Name() == "Via" || fn.Name() == "Or") && len(call.Args) == 1
}

// provided returns U when signature is that of a method of a type that implements
// auth.Users[U]: the method is a lookup, and its receiver has every method of Users.
func provided(signature *types.Signature) types.Type {
	recv := signature.Recv()
	if recv == nil {
		return nil
	}
	user := userResult(signature)
	if user == nil || !takesText(signature) {
		return nil
	}
	for _, name := range []string{"AuthIdentifier", "AuthPassword", "AuthRememberToken"} {
		if object, _, _ := types.LookupFieldOrMethod(user, false, recv.Pkg(), name); object == nil {
			return nil
		}
	}
	for _, name := range []string{"Find", "FindForLogin", "FindByEmail", "UpdatePassword", "UpdateRememberToken"} {
		if object, _, _ := types.LookupFieldOrMethod(recv.Type(), true, recv.Pkg(), name); object == nil {
			return nil
		}
	}

	return user
}

// userResult returns U when signature gives (*U, error), or nil.
func userResult(signature *types.Signature) types.Type {
	results := signature.Results()
	if results.Len() != 2 || !types.Identical(results.At(1).Type(), types.Universe.Lookup("error").Type()) {
		return nil
	}
	pointer, ok := results.At(0).Type().(*types.Pointer)
	if !ok {
		return nil
	}

	return pointer.Elem()
}

// takesText reports whether signature takes a context and a string, as the lookups of
// auth.Users do.
func takesText(signature *types.Signature) bool {
	params := signature.Params()
	if params.Len() != 2 || types.TypeString(params.At(0).Type(), nil) != "context.Context" {
		return false
	}

	return types.Identical(params.At(1).Type(), types.Typ[types.String])
}

// report reports the first return of each query's not-found error that found gives back.
func report(pass *analysis.Pass, found lookup) {
	// A function that asks first whether the row is there, or that may change its error
	// after it returns, is left alone.
	handled := false
	var queries []*ast.AssignStmt
	ast.Inspect(found.body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.DeferStmt:
			handled = true
		case *ast.SelectorExpr:
			switch n.Sel.Name {
			case "Exists", "DoesntExist", "Count":
				handled = true
			}
		case *ast.FuncLit:
			return false
		case *ast.AssignStmt:
			if len(n.Rhs) == 1 && len(n.Lhs) == 2 && findsOne(pass.TypesInfo, n.Rhs[0]) {
				queries = append(queries, n)
			}
		}

		return true
	})
	if handled {
		return
	}
	for _, query := range queries {
		model, ok := query.Lhs[0].(*ast.Ident)
		failure, named := query.Lhs[1].(*ast.Ident)
		if !ok || !named || failure.Name == "_" {
			continue
		}
		// A Users may ask for another row once it has the user, which a guard does the
		// other way round, such as a token before its user.
		ofUser := types.Identical(pass.TypesInfo.TypeOf(query.Lhs[0]), found.user)
		if found.kind != "" && !ofUser {
			continue
		}
		object := pass.TypesInfo.ObjectOf(failure)
		at := givenBack(pass.TypesInfo, found.body, query, object)
		if at == nil {
			continue
		}
		fix := "return nil, nil where errors.Is(" + failure.Name + ", sql.ErrNoRows)"
		if ofUser && model.Name != "_" {
			fix = "return auth.Found(&" + model.Name + ", " + failure.Name + ")"
		}
		pass.Reportf(at.Pos(), "%s returns the query's not-found error: %s", gone[found.kind], fix)
	}
}

// findsOne reports whether value is a call that gives one model, or a *db.NotFoundError
// when there is none.
func findsOne(info *types.Info, value ast.Expr) bool {
	call, ok := ast.Unparen(value).(*ast.CallExpr)
	if !ok {
		return false
	}
	fn := typeutil.StaticCallee(info, call)
	if fn == nil || fn.Pkg() == nil || fn.Pkg().Path() != modelPath {
		return false
	}
	recv := fn.Type().(*types.Signature).Recv()
	if recv == nil {
		return fn.Name() == "Find"
	}

	return fn.Name() == "First" || fn.Name() == "Find" || fn.Name() == "Sole"
}

// givenBack returns the first return statement after query that returns failure as the
// function's error, when nothing else can read it: every use of it is a comparison with
// nil, or such a return, and no branch for it answers otherwise. It returns nil when some
// code may handle the error.
func givenBack(info *types.Info, body *ast.BlockStmt, query *ast.AssignStmt, failure types.Object) *ast.ReturnStmt {
	// used holds the identifiers of failure that are allowed.
	used := map[*ast.Ident]bool{}
	allow := func(expr ast.Expr) {
		if ident, ok := expr.(*ast.Ident); ok && info.ObjectOf(ident) == failure {
			used[ident] = true
		}
	}
	var first *ast.ReturnStmt
	handled := false
	// Past the next write of failure, it holds the error of something else.
	end := nextWrite(info, body, query, failure)
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.ReturnStmt:
			if len(n.Results) == 2 && n.Pos() > query.End() && n.Pos() < end {
				if ident, ok := n.Results[1].(*ast.Ident); ok && info.ObjectOf(ident) == failure {
					used[ident] = true
					if first == nil {
						first = n
					}
				}
			}
		case *ast.IfStmt:
			compared, operator := comparedWithNil(info, n.Cond, failure)
			if compared == nil || n.Pos() < query.Pos() || n.Pos() > end {
				return true
			}
			used[compared] = true
			// The branch that runs when the query fails must give the error back.
			switch {
			case operator == token.NEQ:
				handled = handled || !endsWith(info, n.Body, failure)
			case n.Else != nil:
				block, ok := n.Else.(*ast.BlockStmt)
				handled = handled || !ok || !endsWith(info, block, failure)
			}
		}

		return true
	})
	ast.Inspect(body, func(n ast.Node) bool {
		if assign, ok := n.(*ast.AssignStmt); ok {
			for _, lhs := range assign.Lhs {
				allow(lhs)
			}
		}

		return true
	})
	for ident, object := range info.Uses {
		if object == failure && ident.Pos() > query.End() && ident.End() <= end && !used[ident] {
			handled = true
		}
	}
	if handled {
		return nil
	}

	return first
}

// nextWrite returns the end of the next statement after query that assigns failure, and
// allows no other use in it than what it writes, or the end of body when there is none.
func nextWrite(info *types.Info, body *ast.BlockStmt, query *ast.AssignStmt, failure types.Object) token.Pos {
	end := body.End()
	ast.Inspect(body, func(n ast.Node) bool {
		assign, ok := n.(*ast.AssignStmt)
		if !ok || assign.Pos() <= query.End() || assign.End() >= end {
			return true
		}
		for _, lhs := range assign.Lhs {
			if ident, ok := lhs.(*ast.Ident); ok && info.ObjectOf(ident) == failure {
				end = assign.End()
			}
		}

		return true
	})

	return end
}

// comparedWithNil returns the use of failure in cond, and the operator, when cond is
// failure != nil or failure == nil.
func comparedWithNil(info *types.Info, cond ast.Expr, failure types.Object) (*ast.Ident, token.Token) {
	binary, ok := cond.(*ast.BinaryExpr)
	if !ok || binary.Op != token.NEQ && binary.Op != token.EQL || !info.Types[binary.Y].IsNil() {
		return nil, token.ILLEGAL
	}
	ident, ok := binary.X.(*ast.Ident)
	if !ok || info.Uses[ident] != failure {
		return nil, token.ILLEGAL
	}

	return ident, binary.Op
}

// endsWith reports whether the last statement of block returns failure as the function's
// error.
func endsWith(info *types.Info, block *ast.BlockStmt, failure types.Object) bool {
	if len(block.List) == 0 {
		return false
	}
	ret, ok := block.List[len(block.List)-1].(*ast.ReturnStmt)
	if !ok || len(ret.Results) != 2 {
		return false
	}
	ident, ok := ret.Results[1].(*ast.Ident)

	return ok && info.Uses[ident] == failure
}
