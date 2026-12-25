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

// words says, for each lookup, what a user sees when it gives the not-found error. The
// key "" is a guard of auth.Via.
var words = map[string]string{
	"Find":         "a session of a user who is gone gets a 404 on every page instead of being logged out, since Find",
	"FindForLogin": "a login that no user matches gets a 404 instead of an error on its form, since FindForLogin",
	"FindByEmail":  "a password reset for an address that no user has gets a 404, since FindByEmail",
	"":             "a request that no user matches gets a 404, not a 401 or a guest's page, since this guard of auth.Via",
}

// A lookup is a function that auth gets a user from.
type lookup struct {
	// kind is a key of words.
	kind string
	// user is the type of the users that the function gives.
	user types.Type
	// start is where the function starts, with its results.
	start token.Pos
	body  *ast.BlockStmt
}

// Run reports each lookup of the package that returns the error of a query that finds one
// user, as it got it.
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
	called := calls(pass.TypesInfo, in)
	declared := map[types.Object]*ast.FuncDecl{}
	in.Preorder([]ast.Node{(*ast.FuncDecl)(nil)}, func(n ast.Node) {
		decl := n.(*ast.FuncDecl)
		method := pass.TypesInfo.Defs[decl.Name].(*types.Func)
		declared[method] = decl
		if _, ok := words[method.Name()]; !ok || decl.Body == nil {
			return
		}
		if user := provided(method.Signature()); user != nil && !called(method) {
			found = append(found, lookup{method.Name(), user, decl.Pos(), decl.Body})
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
			found = append(found, lookup{"", user, guard.Pos(), guard.Body})
			return
		case *ast.Ident:
			object = pass.TypesInfo.Uses[guard]
		case *ast.SelectorExpr:
			object = pass.TypesInfo.Uses[guard.Sel]
		}
		if decl := declared[object]; decl != nil && decl.Body != nil {
			found = append(found, lookup{"", user, decl.Pos(), decl.Body})
			// A function that several guards are given is one lookup.
			delete(declared, object)
		}
	})

	return found
}

// calls returns a function that reports whether the package refers to a lookup itself, by
// its own type or by an interface, such as auth.Users. What calls one may give its error
// to auth.Found.
func calls(info *types.Info, in *inspector.Inspector) func(*types.Func) bool {
	methods := map[*types.Func]bool{}
	names := map[string]bool{}
	in.Preorder([]ast.Node{(*ast.SelectorExpr)(nil)}, func(n ast.Node) {
		fn, ok := info.Uses[n.(*ast.SelectorExpr).Sel].(*types.Func)
		if !ok {
			return
		}
		methods[fn.Origin()] = true
		if recv := fn.Signature().Recv(); recv != nil && types.IsInterface(recv.Type()) && userResult(fn.Signature()) != nil {
			names[fn.Name()] = true
		}
	})

	return func(method *types.Func) bool { return methods[method] || names[method.Name()] }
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

// report reports the returns of found that give back the not-found error of a query of the
// user.
func report(pass *analysis.Pass, found lookup) {
	ast.Inspect(found.body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.BlockStmt:
			for i, stmt := range n.List {
				if query, ok := stmt.(*ast.AssignStmt); ok {
					reportQuery(pass, found, query, n.List[i+1:])
				}
			}
		}

		return true
	})
}

// reportQuery reports the return that gives back the not-found error of query, which the
// statements of after follow, when query finds one user of found and no code may handle
// the error.
func reportQuery(pass *analysis.Pass, found lookup, query *ast.AssignStmt, after []ast.Stmt) {
	info := pass.TypesInfo
	if len(query.Rhs) != 1 || !types.Identical(finds(info, query.Rhs[0]), found.user) {
		return
	}
	user, ok := query.Lhs[0].(*ast.Ident)
	failure, named := query.Lhs[1].(*ast.Ident)
	if !ok || !named {
		return
	}
	gone := missing{info, info.ObjectOf(user), info.ObjectOf(failure)}
	if gone.user == nil || gone.failure == nil || !gone.certain(found, query) {
		return
	}
	at, failed := gone.follow(after)
	if at == nil {
		return
	}
	// auth.Found gives the user when the error is nil. So it is right only where the error
	// is never nil, or where the code gives that user already.
	fix := "return nil, nil where errors.Is(" + failure.Name + ", sql.ErrNoRows)"
	if gone.gives(at.Results[0]) || failed && info.Types[at.Results[0]].IsNil() {
		fix = "return auth.Found(&" + user.Name + ", " + failure.Name + ")"
	}
	pass.Reportf(at.Pos(), "%s returns the query's not-found error: %s", words[found.kind], fix)
}

// finds returns T when value is a call that gives one T, or a *db.NotFoundError when there
// is none, or nil.
func finds(info *types.Info, value ast.Expr) types.Type {
	call, ok := ast.Unparen(value).(*ast.CallExpr)
	if !ok {
		return nil
	}
	fn := typeutil.StaticCallee(info, call)
	if fn == nil || fn.Pkg() == nil || fn.Pkg().Path() != modelPath {
		return nil
	}
	switch fn.Name() {
	case "First", "Find", "Sole":
		return info.TypeOf(call).(*types.Tuple).At(0).Type()
	}

	return nil
}

// missing is a run of a lookup in which a query finds no user.
type missing struct {
	info *types.Info
	// user and failure are the variables that the query writes.
	user, failure types.Object
}

// certain reports whether nothing may change the error out of sight, as a defer, a function
// literal, or any code when the function doesn't declare it may, and nothing may know before query that the user is there.
// Any call before query that takes a context may know it. A guard may find another model
// first, such as a token, whose user may be gone.
func (m missing) certain(found lookup, query *ast.AssignStmt) bool {
	certain := m.failure.Pos() >= found.start && m.failure.Pos() < found.body.End()
	ast.Inspect(found.body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.DeferStmt:
			certain = false
		case *ast.FuncLit:
			certain = certain && !m.uses(n, m.failure)
		case *ast.UnaryExpr:
			if n.Op == token.AND && m.is(n.X, m.failure) {
				certain = false
			}
		case *ast.CallExpr:
			if n.End() > query.Pos() || !takesContext(m.info, n) {
				return true
			}
			other := finds(m.info, n)
			if found.kind != "" || other == nil || types.Identical(other, found.user) {
				certain = false
			}
		}

		return true
	})

	return certain
}

// takesContext reports whether call is given a context, which a *web.Request is too.
func takesContext(info *types.Info, call *ast.CallExpr) bool {
	for _, arg := range call.Args {
		if method, _, _ := types.LookupFieldOrMethod(info.TypeOf(arg), true, nil, "Deadline"); method != nil {
			return true
		}
	}

	return false
}

// follow returns the return statement among stmts that is certain to run and to give the
// error of the query, or nil. failed says that the error is never nil there, whether or
// not the query found a user.
func (m missing) follow(stmts []ast.Stmt) (at *ast.ReturnStmt, failed bool) {
	for _, stmt := range stmts {
		switch stmt := stmt.(type) {
		case *ast.ReturnStmt:
			if len(stmt.Results) != 2 || !m.is(stmt.Results[1], m.failure) {
				return nil, false
			}

			return stmt, failed
		case *ast.IfStmt:
			switch m.comparedWithNil(stmt) {
			case token.NEQ:
				at, _ = m.follow(stmt.Body.List)

				return at, true
			case token.EQL:
				// The body runs only when there is a user.
				if stmt.Else != nil {
					block, ok := stmt.Else.(*ast.BlockStmt)
					if !ok {
						return nil, false
					}
					at, _ = m.follow(block.List)

					return at, false
				}
				failed = failed || returns(stmt.Body)

				continue
			}
		}
		if m.mayAnswer(stmt) {
			return nil, false
		}
	}

	return nil, false
}

// mayAnswer reports whether stmt may leave the statements around it, or reads or writes
// the user or the error.
func (m missing) mayAnswer(stmt ast.Stmt) bool {
	may := m.uses(stmt, m.user) || m.uses(stmt, m.failure)
	ast.Inspect(stmt, func(n ast.Node) bool {
		switch n.(type) {
		case *ast.ReturnStmt, *ast.BranchStmt, *ast.LabeledStmt:
			may = true
		}

		return true
	})

	return may
}

// uses reports whether node names object.
func (m missing) uses(node ast.Node, object types.Object) bool {
	found := false
	ast.Inspect(node, func(n ast.Node) bool {
		if ident, ok := n.(*ast.Ident); ok && m.info.ObjectOf(ident) == object {
			found = true
		}

		return true
	})

	return found
}

// is reports whether expr is object, and nothing else.
func (m missing) is(expr ast.Expr, object types.Object) bool {
	ident, ok := ast.Unparen(expr).(*ast.Ident)

	return ok && m.info.ObjectOf(ident) == object
}

// gives reports whether expr is the address of the user.
func (m missing) gives(expr ast.Expr) bool {
	unary, ok := ast.Unparen(expr).(*ast.UnaryExpr)

	return ok && unary.Op == token.AND && m.is(unary.X, m.user)
}

// comparedWithNil returns the operator when the condition of stmt is failure != nil or
// failure == nil, or token.ILLEGAL.
func (m missing) comparedWithNil(stmt *ast.IfStmt) token.Token {
	binary, ok := stmt.Cond.(*ast.BinaryExpr)
	if !ok || stmt.Init != nil || !m.is(binary.X, m.failure) || !m.info.Types[binary.Y].IsNil() {
		return token.ILLEGAL
	}

	return binary.Op
}

// returns reports whether block ends with a return.
func returns(block *ast.BlockStmt) bool {
	if len(block.List) == 0 {
		return false
	}
	_, ok := block.List[len(block.List)-1].(*ast.ReturnStmt)

	return ok
}
