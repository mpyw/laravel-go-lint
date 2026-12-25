// Package lookup reports a lookup of a user that returns a query's not-found error. auth
// asks a Find, a FindForLogin, a FindByEmail, and a guard of auth.Via for nil and nil when
// no user matches, and answers a request with any error that they give: a query's is a
// 404. So a user who is gone isn't logged out, and an unknown login gets no error on its
// form.
//
// A Find is auth's only once laravel.Users is given its type. Until then, another package
// may wrap that type and give the error to auth.Found, and its pages may rely on the 404.
// So the report of a method is in the package that calls laravel.Users, and a fact on the
// method tells that package of it.
package lookup

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"reflect"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/app/ended"
	"github.com/mpyw/laravel-go-lint/internal/hint"
	"github.com/mpyw/laravel-go-lint/internal/queue/dispatch"
	"github.com/mpyw/laravel-go-lint/internal/queue/jobtype"
	"github.com/mpyw/laravel-go-lint/internal/route/pathvalue"
)

const (
	framework = "go.laravel.com"
	authPath  = framework + "/auth"
	modelPath = framework + "/model"
)

// words says, for each lookup, what a user sees when it gives the not-found error. The
// key "" is a guard of auth.Via.
var words = map[string]string{
	"Find":         "a session of a user who is gone gets a 404 on every page instead of being logged out",
	"FindForLogin": "a login that no user matches gets a 404 instead of an error on its form",
	"FindByEmail":  "a password reset for an address that no user has gets a 404",
	"":             "a request that no user matches gets a 404, not a 401 or a guest's page",
}

// message has what a user sees, the lookup that is the cause, and its fix.
const message = "%s, since %s returns the query's not-found error: %s"

// A Fact is that of a method that returns a query's not-found error, and that its package
// doesn't give to auth itself.
type Fact struct {
	// Fix is what to change in the method.
	Fix string
}

// AFact marks Fact as an analysis fact.
func (*Fact) AFact() {}

// Reports are the reports on a package.
type Reports []analysis.Diagnostic

// Analyzer records the Fact of each method, and gives the Reports of each package.
var Analyzer = &analysis.Analyzer{
	Name:       "laravellookups",
	Doc:        "find the lookups of users that return a query's not-found error, and those that auth is given",
	Requires:   []*analysis.Analyzer{inspect.Analyzer},
	Run:        func(pass *analysis.Pass) (any, error) { return check(pass), nil },
	FactTypes:  []analysis.Fact{new(Fact)},
	ResultType: reflect.TypeFor[Reports](),
}

// A lookup is a function that auth gets a user from.
type lookup struct {
	// kind is a key of words.
	kind string
	// method is the function when it has the name of a lookup, and nil for a guard.
	method *types.Func
	// user is the type of the users that the function gives.
	user types.Type
	// start is where the function starts, with its results.
	start token.Pos
	body  *ast.BlockStmt
}

// Run reports each lookup of auth's that returns the error of a query that finds one user,
// as it got it.
func Run(pass *analysis.Pass) {
	for _, d := range pass.ResultOf[Analyzer].(Reports) {
		pass.Report(d)
	}
}

func check(pass *analysis.Pass) (reports Reports) {
	if strings.HasPrefix(pass.Pkg.Path()+"/", framework+"/") || !pathvalue.Reaches(pass.Pkg) {
		return nil
	}
	report := func(at ast.Node, kind, subject, fix string) {
		reports = append(reports, analysis.Diagnostic{Pos: at.Pos(), Message: fmt.Sprintf(message, words[kind], subject, fix)})
	}
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	called := calls(pass, in)
	given := registered(pass, in)
	for _, found := range lookups(pass, in, called) {
		faults := faultsOf(pass.TypesInfo, found)
		if found.method != nil && !slices.ContainsFunc(given, func(g provider) bool { return g.method == found.method }) {
			if len(faults) > 0 {
				pass.ExportObjectFact(found.method, &Fact{faults[0].fix})
			}

			continue
		}
		subject := "this guard of auth.Via"
		if found.method != nil {
			subject = found.kind
		}
		for _, f := range faults {
			report(f.at, found.kind, subject, f.fix)
		}
	}
	for _, g := range given {
		var fact Fact
		if pass.ImportObjectFact(g.method, &fact) && !called(g.method) && hint.Ours(pass, g.method.Pkg()) {
			report(g.at, g.method.Name(), ended.Name(g.method), fact.Fix+" there")
		}
	}

	return reports
}

// A provider is a lookup of the type of a value that laravel.Users is given at a place.
type provider struct {
	method *types.Func
	at     ast.Expr
}

// registered returns the lookups of the types that the package gives to laravel.Users
// outside its tests, wherever they are declared. That of an interface has no body.
func registered(pass *analysis.Pass, in *inspector.Inspector) (given []provider) {
	in.Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		call := n.(*ast.CallExpr)
		fn := typeutil.StaticCallee(pass.TypesInfo, call)
		if fn == nil || fn.FullName() != framework+".Users" || dispatch.InTest(pass, call.Pos()) {
			return
		}
		for _, name := range []string{"Find", "FindForLogin", "FindByEmail"} {
			if method := jobtype.Method(pass.TypesInfo.TypeOf(call.Args[0]), name); method != nil {
				given = append(given, provider{method.Origin(), call.Args[0]})
			}
		}
	})

	return given
}

// lookups returns the functions of the package that have the name and the results of a lookup
// of auth.Users, and those that auth.Via and RequestGuard.Or are given. Whether one of the
// first is a lookup is known where laravel.Users is given its type.
func lookups(pass *analysis.Pass, in *inspector.Inspector, called func(*types.Func) bool) []lookup {
	var found []lookup
	declared := map[types.Object]*ast.FuncDecl{}
	in.Preorder([]ast.Node{(*ast.FuncDecl)(nil)}, func(n ast.Node) {
		decl := n.(*ast.FuncDecl)
		method := pass.TypesInfo.Defs[decl.Name].(*types.Func)
		declared[method] = decl
		if _, ok := words[method.Name()]; !ok || decl.Body == nil {
			return
		}
		if user := userResult(method.Signature()); user != nil && !called(method) {
			found = append(found, lookup{method.Name(), method, user, decl.Pos(), decl.Body})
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
			found = append(found, lookup{"", nil, user, guard.Pos(), guard.Body})
			return
		case *ast.Ident:
			object = pass.TypesInfo.Uses[guard]
		case *ast.SelectorExpr:
			object = pass.TypesInfo.Uses[guard.Sel]
		}
		if decl := declared[object]; decl != nil && decl.Body != nil {
			found = append(found, lookup{"", nil, user, decl.Pos(), decl.Body})
			// A function that several guards are given is one lookup.
			delete(declared, object)
		}
	})

	return found
}

// calls returns a function that reports whether the package refers to a lookup itself
// outside its tests, by its own type or by an interface, such as auth.Users. What calls one
// may give its error to auth.Found. A test may only look at what it gives.
func calls(pass *analysis.Pass, in *inspector.Inspector) func(*types.Func) bool {
	methods := map[*types.Func]bool{}
	names := map[string]bool{}
	in.Preorder([]ast.Node{(*ast.SelectorExpr)(nil)}, func(n ast.Node) {
		fn, ok := pass.TypesInfo.Uses[n.(*ast.SelectorExpr).Sel].(*types.Func)
		if !ok || dispatch.InTest(pass, n.Pos()) {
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

// userResult returns U when signature gives (*U, error), or nil.
func userResult(signature *types.Signature) types.Type {
	results := signature.Results()
	if results.Len() != 2 || !types.Identical(results.At(1).Type(), types.Universe.Lookup("error").Type()) {
		return nil
	}
	pointer, ok := types.Unalias(results.At(0).Type()).(*types.Pointer)
	if !ok {
		return nil
	}

	return pointer.Elem()
}

// A fault is a return of a lookup that gives back a query's not-found error.
type fault struct {
	at  *ast.ReturnStmt
	fix string
}

// faultsOf returns the returns of found that give back the not-found error of a query of
// the user. A guard that may read a parameter of its route has none: like FromRoute, it may
// mean the 404 of a page that isn't there.
func faultsOf(info *types.Info, found lookup) (faults []fault) {
	if found.method == nil && mayReadRoute(info, found.body) {
		return nil
	}
	ast.Inspect(found.body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.BlockStmt:
			for i, stmt := range n.List {
				if query, ok := stmt.(*ast.AssignStmt); ok {
					faults = append(faults, faultOf(info, found, query, n.List[i+1:])...)
				}
			}
		}

		return true
	})

	return faults
}

// faultOf returns the return that gives back the not-found error of query, which the
// statements of after follow, when query finds one user of found and no code may handle
// the error.
func faultOf(info *types.Info, found lookup, query *ast.AssignStmt, after []ast.Stmt) []fault {
	if len(query.Rhs) != 1 {
		return nil
	}
	// types.Identical takes two types that aren't known for the same one.
	one := finds(info, query.Rhs[0])
	if one == nil || !types.Identical(one, found.user) {
		return nil
	}
	user, ok := query.Lhs[0].(*ast.Ident)
	failure, named := query.Lhs[1].(*ast.Ident)
	if !ok || !named {
		return nil
	}
	gone := missing{info, info.ObjectOf(user), info.ObjectOf(failure)}
	if gone.user == nil || gone.failure == nil || !gone.certain(found, query) {
		return nil
	}
	at, failed := gone.follow(after)
	if at == nil {
		return nil
	}
	// auth.Found gives the user when the error is nil. So it is right only where the error
	// is never nil, or where the code gives that user already.
	fix := "return nil, nil where errors.Is(" + failure.Name + ", sql.ErrNoRows)"
	if gone.gives(at.Results[0]) || failed && info.Types[at.Results[0]].IsNil() {
		fix = "return auth.Found(&" + user.Name + ", " + failure.Name + ")"
	}

	return []fault{{at, fix}}
}

// ofRoute are the fields and methods of a request, and of its context, that may tell of its
// route: of its path, of its host, whose parts a route's domain names, or of what a
// middleware keeps in the context.
var ofRoute = []string{"PathValue", "PathInt", "Pattern", "RequestURI", "Route", "RouteField", "RouteIs", "FullURL", "FullURLWithQuery", "FullURLWithoutQuery", "Host", "Hostname", "Root", "Value"}

// mayReadRoute reports whether body may read a parameter of its route: it does so itself,
// or it lets a request or its context out of sight, to a function that isn't the framework's
// or into a variable. A variable that := makes of a context is read where it is used.
func mayReadRoute(info *types.Info, body *ast.BlockStmt) bool {
	may := false
	ast.PreorderStack(body, nil, func(n ast.Node, stack []ast.Node) bool {
		expr, ok := n.(ast.Expr)
		if !ok {
			return true
		}
		request := isRequest(info.TypeOf(expr))
		if !request && !isContext(info.Types[expr]) {
			return true
		}
		switch parent := stack[len(stack)-1].(type) {
		case *ast.ParenExpr:
			// The parentheses are a request or a context too.
		case *ast.SelectorExpr:
			may = may || slices.Contains(ofRoute, parent.Sel.Name) || parent.Sel.Name == "URL" && !readsQuery(stack)
		case *ast.CallExpr:
			fn := typeutil.StaticCallee(info, parent)
			read, _ := pathvalue.Of(info, parent)
			may = may || read.Func != "" || fn == nil || !strings.HasPrefix(fn.Pkg().Path()+"/", framework+"/")
		case *ast.AssignStmt:
			may = may || request || parent.Tok != token.DEFINE
		default:
			may = true
		}

		return true
	})

	return may
}

// readsQuery reports whether only the query of the URL of a request is read, the selector
// of which ends stack.
func readsQuery(stack []ast.Node) bool {
	selector, ok := stack[len(stack)-2].(*ast.SelectorExpr)

	return ok && (selector.Sel.Name == "Query" || selector.Sel.Name == "RawQuery")
}

// isRequest reports whether t is a *web.Request or a *http.Request.
func isRequest(t types.Type) bool {
	pointer, ok := types.Unalias(t).(*types.Pointer)
	if !ok {
		return false
	}
	name := types.TypeString(types.Unalias(pointer.Elem()), nil)

	return name == framework+"/web.Request" || name == "net/http.Request"
}

// isContext reports whether an expression is a value of context.Context.
func isContext(tv types.TypeAndValue) bool {
	return tv.IsValue() && types.TypeString(types.Unalias(tv.Type), nil) == "context.Context"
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
