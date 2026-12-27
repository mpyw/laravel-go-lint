// Package lacking reports the calls of auth that need what the application doesn't set up:
// personal access tokens, which Tokens of laravel.Middleware turns on for the user type of the
// web stack's auth.Session (auth/tokens.go:148-159, api_auth.go:13-67), or a session, which
// no API route and no bare route has without an auth.Session or StatefulAPI
// (auth/guard.go:882-888). Line numbers are those of go.laravel.com v0.7.0.
//
// Any package of a program may set either up, so what each names is a fact, and the report is in
// package main. One place that may set it up, in any package, leaves the program without a
// report. So does a call that the program isn't certain to run for a route.
package lacking

import (
	"cmp"
	"fmt"
	"go/ast"
	"go/types"
	"path"
	"reflect"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/app/removed"
	"github.com/mpyw/laravel-go-lint/internal/auth/application"
	"github.com/mpyw/laravel-go-lint/internal/auth/doubt"
	"github.com/mpyw/laravel-go-lint/internal/auth/stacks"
	"github.com/mpyw/laravel-go-lint/internal/hint"
	"github.com/mpyw/laravel-go-lint/internal/model/schema"
	"github.com/mpyw/laravel-go-lint/internal/program"
	"github.com/mpyw/laravel-go-lint/internal/route/handler"
	"github.com/mpyw/laravel-go-lint/internal/route/pathvalue"
	"github.com/mpyw/laravel-go-lint/internal/testfile"
	"github.com/mpyw/laravel-go-lint/internal/typename"
)

const (
	laravelPath    = "go.laravel.com"
	authPath       = laravelPath + "/auth"
	middlewarePath = laravelPath + "/middleware"
	required       = "RequirePassword"

	// disabled is the error of each function of tokens in an application without them, and
	// foreign that for another user type than theirs.
	disabled = "enable personal access tokens by setting m.Tokens = true in bootstrap/app.go"
	foreign  = "personal access tokens belong to %s, not %s"

	// unguarded is the panic without a guard, and of that of a function with a user type.
	unguarded = "ctx has no authentication: on a route, append auth.Session to the web middleware group, after StartSession, enable personal access tokens with m.Tokens = true, or protect the route with auth.Via; " + outside
	of        = "ctx has no authentication for %s: on a route, append auth.Session[%[1]s]{} to the web middleware group, after StartSession, enable personal access tokens with m.Tokens = true, or protect the route with auth.Via; " + outside
	outside   = "a queued job, a command, and a scheduled task have no logged-in user, so pass one with auth.WithUser(ctx, &user)"
	// sessionless is the error with a guard that has no session, and unconfirmed that of
	// auth.RequirePassword.
	sessionless = "%s needs a session, but this request uses a request guard or auth.WithUser instead of auth.Session"
	unconfirmed = "RequirePassword needs a session: use it on routes with StartSession and auth.Session"

	move = "only the routes of Routes.Web have auth.Session: register it there"
)

// tokens are the functions that need personal access tokens.
var tokens = []string{"CreateToken", "FindToken", "RevokeAllTokens", "Tokens"}

// sessions are the functions that need a session, and what the error calls each.
var sessions = map[string]string{
	"Attempt":                    "Attempt",
	"AttemptThrottled":           "Attempt",
	"ChallengedUser":             "ChallengedUser",
	"CompleteTwoFactorChallenge": "CompleteTwoFactorChallenge",
	"ConfirmPassword":            "ConfirmPassword",
	"ConfirmTwoFactor":           "ConfirmTwoFactor",
	"DisableTwoFactor":           "DisableTwoFactor",
	"EnableTwoFactor":            "EnableTwoFactor",
	"Login":                      "Login",
	"LoginWithTwoFactor":         "Login",
	"Logout":                     "Logout",
	"LogoutCurrentDevice":        "LogoutCurrentDevice",
	"LogoutOtherDevices":         "LogoutOtherDevices",
	"PendingTwoFactorSetup":      "PendingTwoFactorSetup",
	"RegenerateRecoveryCodes":    "RegenerateRecoveryCodes",
}

// A Fact holds what a package and all those that it imports say. A driver gives a package only
// the facts of its direct imports, so each has the rest too.
type Fact struct{ Packages []Package }

// AFact marks Fact as an analysis fact.
func (*Fact) AFact() {}

// A Package is what one package says outside its tests.
type Package struct {
	Path   string
	Guards []Guard
	Calls  []Call
	// Tokens and Stateful are set where it names those settings of laravel.Middleware.
	Tokens, Stateful bool
	// Session is set by another auth.Session than those of Guards, and by code that may give
	// the web stack to other routes. Other is set by another guard, such as auth.Via.
	Session, Other bool
	// Starts is set where it may start a session without a guard.
	Starts bool
	// Runs is set where a package that isn't a program starts an application.
	Runs bool
}

// A Guard is the only auth.Session that the middleware function In adds to the web stack.
type Guard struct {
	In string
	// User is the whole name of the user type, and Words its name as the framework writes it.
	User, Words string
	// Tokens is set when the function turns personal access tokens on.
	Tokens bool
}

// A Call is one of a function of auth in the function In, or a RequirePassword that In gives a
// router or a route. User and Words are those of its user type, if it has one.
type Call struct {
	Name, In, User, Words string
	Place                 string
	// at is known only in the package of the call.
	at analysis.Range
}

// Analyzer records the Fact of each package, and gives its Reports.
var Analyzer = &analysis.Analyzer{
	Name:       "laravelauthneeds",
	Doc:        "find the calls of auth that need personal access tokens or a session, and what sets them up",
	Requires:   []*analysis.Analyzer{inspect.Analyzer, handler.Analyzer, application.Analyzer},
	FactTypes:  []analysis.Fact{(*Fact)(nil)},
	ResultType: reflect.TypeFor[program.Reports](),
	Run:        func(pass *analysis.Pass) (any, error) { return check(pass), nil },
}

// Run reports each call that fails in the application of the package.
func Run(pass *analysis.Pass) {
	for _, d := range pass.ResultOf[Analyzer].(program.Reports) {
		pass.Report(d)
	}
}

func check(pass *analysis.Pass) program.Reports {
	if program.Framework(pass.Pkg) {
		return nil
	}
	packages := map[string]Package{}
	for _, f := range program.Facts(pass) {
		for _, p := range f.Fact.(*Fact).Packages {
			packages[p.Path] = p
		}
	}
	// A package that never meets the framework only passes on what its imports say.
	if pathvalue.Reaches(pass.Pkg) {
		if own := read(pass); !reflect.DeepEqual(own, Package{Path: own.Path}) {
			packages[own.Path] = own
		}
	}
	if len(packages) == 0 {
		return nil
	}
	fact := &Fact{}
	for _, p := range packages {
		fact.Packages = append(fact.Packages, p)
	}
	slices.SortFunc(fact.Packages, func(a, b Package) int { return cmp.Compare(a.Path, b.Path) })
	pass.ExportPackageFact(fact)
	app := pass.ResultOf[application.Analyzer].(*application.Application)
	if app == nil {
		return nil
	}

	return reports(pass, app, fact.Packages)
}

func reports(pass *analysis.Pass, app *application.Application, packages []Package) (all program.Reports) {
	// whole is what the packages say together.
	var whole Package
	for _, p := range packages {
		whole.Guards = append(whole.Guards, p.Guards...)
		whole.Calls = append(whole.Calls, p.Calls...)
		whole.Tokens, whole.Stateful = whole.Tokens || p.Tokens, whole.Stateful || p.Stateful
		whole.Session, whole.Other = whole.Session || p.Session, whole.Other || p.Other
		whole.Starts, whole.Runs = whole.Starts || p.Starts, whole.Runs || p.Runs
	}
	if whole.Runs {
		// The calls may be for that application.
		return nil
	}
	var guard *Guard
	for _, g := range whole.Guards {
		if g.In == app.Middleware {
			guard = &g
		}
	}
	// The only guard with a session is that of the web stack, so other routes have none.
	alone := guard != nil && len(whole.Guards) == 1 && !whole.Session && !whole.Stateful
	routes := pass.ResultOf[handler.Analyzer].(handler.Result).Fact
	stateless := routes.Within(app.Others...)
	// The calls of the package itself come first: their reports are at the mistake. A place is
	// the path of the package and a file of it.
	own := func(c Call) bool { return path.Dir(c.Place) == pass.Pkg.Path() }
	calls := slices.Concat(slices.DeleteFunc(slices.Clone(whole.Calls), func(c Call) bool { return !own(c) }), slices.DeleteFunc(whole.Calls, own))
	said := false
	for _, c := range calls {
		words, advice, place := "", "", ""
		switch {
		case slices.Contains(tokens, c.Name):
			switch {
			case !app.Runs[c.In]:
			case !whole.Tokens:
				// One setting is the fix of all.
				if !said {
					words = disabled
				}
			case guard != nil && guard.Tokens && guard.User != c.User && guard.Words != "":
				words = fmt.Sprintf(foreign, guard.Words, c.Words)
			}
		case alone && app.OthersRun[c.In] && stateless[c.In]:
			words, advice = without(c, guard, whole), move
		}
		at := c.at
		if !own(c) {
			at, place = program.Main(pass.Pkg), fmt.Sprintf("auth.%s at %s", c.Name, c.Place)
		}
		if words == "" || !own(c) && !hint.Ours(pass, types.NewPackage(path.Dir(c.Place), "")) {
			continue
		}
		said = said || words == disabled
		all = append(all, analysis.Diagnostic{Pos: at.Pos(), End: at.End(), Message: hint.Add(words, advice, place)})
	}

	return all
}

// without is what c fails with on a route without a session, or "" when that isn't certain. guard
// is the only one of the program with a session.
func without(c Call, guard *Guard, whole Package) string {
	switch {
	case !whole.Tokens && !whole.Other:
		// No request has a guard there.
		if c.Name == required || c.User == "" {
			return unguarded
		}

		return fmt.Sprintf(of, c.Words)
	case !guard.Tokens:
		return ""
	case c.Name == required:
		if whole.Starts {
			return ""
		}

		return unconfirmed
	case c.User != "" && (c.User != guard.User || whole.Other):
		// Another guard may be of another type, which panics with other words.
		return ""
	}

	return fmt.Sprintf(sessionless, sessions[c.Name])
}

// read finds what a package says. It reads no test.
func read(pass *analysis.Pass) Package {
	info := pass.TypesInfo
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	p := Package{Path: pass.Pkg.Path()}
	// installed are the names of the types of the guards.
	var installed []ast.Node
	for _, f := range stacks.Of(pass, in) {
		if f.Web == nil {
			continue
		}
		lit := f.Web.(*ast.CompositeLit)
		user := types.Unalias(info.TypeOf(lit)).(*types.Named).TypeArgs().At(0)
		installed = append(installed, lit.Type)
		p.Guards = append(p.Guards, Guard{f.Name, typename.Whole(user), schema.TypeWords("%s", user), f.Tokens})
	}
	tests := testfile.Of(pass)
	for cur := range in.Root().Preorder((*ast.CallExpr)(nil), (*ast.Ident)(nil)) {
		if tests.Has(cur.Node().Pos()) {
			continue
		}
		if call, ok := cur.Node().(*ast.CallExpr); ok {
			p.Calls = append(p.Calls, calls(pass, cur, call)...)
			continue
		}
		id := cur.Node().(*ast.Ident)
		switch object := info.Uses[id].(type) {
		case *types.Var:
			if !object.IsField() || object.Pkg() == nil || object.Pkg().Path() != laravelPath {
				continue
			}
			switch {
			case object.Name() == "Tokens":
				p.Tokens = true
			case object.Name() == "StatefulAPI":
				p.Stateful = true
			case object.Name() == "Web" && typename.Is(object.Type(), laravelPath+"/web.Stack"):
				p.Session = p.Session || !changes(cur)
			}
		case *types.TypeName:
			within := func(node ast.Node) bool { return node.Pos() <= id.Pos() && id.Pos() < node.End() }
			switch {
			case removed.Named(object.Type(), authPath) == "Session" && !slices.ContainsFunc(installed, within) && !renames(info, cur):
				p.Session = true
			case removed.Named(object.Type(), middlewarePath) == "StartSession":
				p.Starts = true
			}
		case *types.Func:
			switch typename.Function(object.Origin()) {
			case authPath + ".Via", authPath + ".WithUser":
				p.Other = true
			case "(*" + laravelPath + "/web.Request).SetSession":
				p.Starts = true
			case laravelPath + ".Run", laravelPath + ".New", laravelPath + "/laraveltest.New":
				p.Runs = p.Runs || program.Main(pass.Pkg) == nil
			}
		}
	}

	return p
}

// renames reports whether cur is where an alias gets another name for a type of middleware. The
// names that use the alias count, and not this one.
func renames(info *types.Info, cur inspector.Cursor) bool {
	for c := range cur.Enclosing((*ast.TypeSpec)(nil)) {
		spec := c.Node().(*ast.TypeSpec)

		return spec.Assign.IsValid() && removed.Named(info.TypeOf(spec.Type), authPath) != ""
	}

	return false
}

// changes reports whether the name of a stack at cur only calls a method of it, as
// m.Web.Append does, which gives its middleware to no other code.
func changes(cur inspector.Cursor) bool {
	_, field := cur.Parent().Node().(*ast.SelectorExpr)
	_, method := cur.Parent().Parent().Node().(*ast.SelectorExpr)

	return field && method
}

// calls gives what the call at cur needs, when it is of auth, or gives a router or a route
// auth.RequirePassword.
func calls(pass *analysis.Pass, cur inspector.Cursor, call *ast.CallExpr) (all []Call) {
	info := pass.TypesInfo
	if stacks.RouterMethod(pass, call) == "Middleware" {
		for _, arg := range call.Args {
			if removed.Named(info.TypeOf(arg), authPath) == required {
				all = append(all, Call{Name: required, In: registrar(pass, cur), Place: program.Place(pass, arg.Pos()), at: arg})
			}
		}

		return all
	}
	fn := typeutil.StaticCallee(info, call)
	if fn == nil {
		return nil
	}
	name, ok := strings.CutPrefix(typename.Function(fn.Origin()), authPath+".")
	if _, session := sessions[name]; !ok || !session && !slices.Contains(tokens, name) || doubt.On(info, cur) {
		return nil
	} else if session && !handles(pass, cur, call.Args[0]) {
		return nil
	}
	c := Call{Name: name, In: around(pass, cur), Place: program.Place(pass, call.Pos()), at: call}
	if user := userOf(info.TypeOf(call.Fun).(*types.Signature)); user != nil {
		c.User, c.Words = typename.Whole(user), schema.TypeWords("%s", user)
		if c.Words == "" || stacks.Generic(user) {
			return nil
		}
	}

	return []Call{c}
}

// userOf gives the user type of a function of auth: what its second parameter or its first
// result points to, or nil for one without a user.
func userOf(signature *types.Signature) types.Type {
	for _, list := range []*types.Tuple{signature.Params(), signature.Results()} {
		for v := range list.Variables() {
			if pointer, ok := types.Unalias(v.Type()).(*types.Pointer); ok && !program.Framework(declaring(pointer.Elem())) {
				return pointer.Elem()
			}
		}
	}

	return nil
}

// declaring gives the package that declares t, or nil.
func declaring(t types.Type) *types.Package {
	if named, ok := types.Unalias(t).(*types.Named); ok {
		return named.Obj().Pkg()
	}

	return nil
}

// function gives the innermost function around cur, which is in one.
func function(cur inspector.Cursor) (found inspector.Cursor) {
	for c := range cur.Enclosing((*ast.FuncDecl)(nil), (*ast.FuncLit)(nil)) {
		found = c

		break
	}

	return found
}

// around names the innermost function around cur, which is in one.
func around(pass *analysis.Pass, cur inspector.Cursor) string {
	fn := function(cur).Node()
	if literal, ok := fn.(*ast.FuncLit); ok {
		return handler.Name(pass, literal)
	}

	return pass.TypesInfo.Defs[fn.(*ast.FuncDecl).Name].(*types.Func).FullName()
}

// registrar names the function whose router the code at cur uses: that around it, but for the
// functions of groups. It is "" for code that a condition may keep from running, or in none.
func registrar(pass *analysis.Pass, cur inspector.Cursor) string {
	for !doubt.On(pass.TypesInfo, cur) {
		up := function(cur).Parent()
		call, ok := up.Node().(*ast.CallExpr)
		if !ok || stacks.RouterMethod(pass, call) != "Group" {
			return around(pass, cur)
		}
		cur = up
	}

	return ""
}

// handles reports whether e is the request that the function around cur is given.
func handles(pass *analysis.Pass, cur inspector.Cursor, e ast.Expr) bool {
	id, ok := ast.Unparen(e).(*ast.Ident)
	if !ok {
		return false
	}
	param := pass.TypesInfo.Uses[id]
	var params *ast.FieldList
	switch fn := function(cur).Node().(type) {
	case *ast.FuncDecl:
		params = fn.Type.Params
	case *ast.FuncLit:
		params = fn.Type.Params
	}

	return params.Pos() <= param.Pos() && param.Pos() < params.End()
}
