// Package setup finds, across packages, the guards and the user providers that a program sets
// up, and the calls of auth that reach them, and reports what they can't do.
//
// A program is read only when it is certain what it sets up: its main package calls
// laravel.Run or laravel.New once, with options that are written out there or in a function that
// only returns them, as bootstrap.Options of a new application. Another program may import the
// same packages for something else, and give other options.
package setup

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"maps"
	"path"
	"reflect"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/mpyw/laravel-go-lint/internal/app/removed"
	"github.com/mpyw/laravel-go-lint/internal/auth/application"
	"github.com/mpyw/laravel-go-lint/internal/auth/stacks"
	"github.com/mpyw/laravel-go-lint/internal/auth/twofactor"
	"github.com/mpyw/laravel-go-lint/internal/hint"
	"github.com/mpyw/laravel-go-lint/internal/model/check"
	"github.com/mpyw/laravel-go-lint/internal/model/schema"
	"github.com/mpyw/laravel-go-lint/internal/model/tables"
	"github.com/mpyw/laravel-go-lint/internal/program"
	"github.com/mpyw/laravel-go-lint/internal/route/handler"
	"github.com/mpyw/laravel-go-lint/internal/route/pathvalue"
	"github.com/mpyw/laravel-go-lint/internal/testfile"
	"github.com/mpyw/laravel-go-lint/internal/typename"
)

const (
	framework = "go.laravel.com"
	authPath  = framework + "/auth"
)

// A Fact holds what a package and all those that it imports set up. A driver gives a
// package only the facts of its direct imports, so each has the rest too.
type Fact struct{ Packages []Package }

// AFact marks Fact as an analysis fact.
func (*Fact) AFact() {}

// A Package is what one package sets up, but for its tests.
type Package struct {
	Path     string
	Sessions []Session
	Replaced []Replaced
	Calls    []Call
	// AnySession is set by an auth.Session of a type that isn't known, and Changed by code
	// that reads or assigns the Middleware of options, and may then run another function.
	// Unguarded is set by a route that may leave out an auth.Session.
	AnySession, Changed, Unguarded bool
}

// A Session is one use of the type auth.Session[User].
type Session struct {
	User string
	// Read is set when the use is a value written out, whose Username is Username.
	Read     bool
	Username string
	// In is the name of the function of an application's middleware whose web stack has this
	// guard and no other, or "".
	In string
	// Login is the panic of the lookup of a login by ModelUsers.FindForLogin, and Key
	// that of UpdateRememberToken.
	Login, Key string
	// TwoFactor is the error of UpdateTwoFactor, and Advice that of a hint after it, or "".
	TwoFactor, Advice string
	At                Site
}

// A Replaced is a guard of the middleware function In whose place a later one takes, with the
// words of its report, and the advice of a hint after them, or "".
type Replaced struct {
	In, Words, Advice string
	At                Site
}

// A Call is a call of a function of auth, such as ResetPassword, in the function called In.
// User is its type argument, or "" for a function without one, and Words the panic of its
// lookup by email. One of auth.Via, or of auth.ConfirmTwoFactor, has neither.
type Call struct {
	Name, User, Words string
	In                string
	At                Site
}

// A Site is a place of a package.
type Site struct {
	Place string
	// pos is known only in the package of the site.
	pos token.Pos
}

// Reports are the reports on a package, by what is wrong.
type Reports struct {
	// Columns are the panics and errors of auth.ModelUsers for a column that the user model lacks,
	// Verifications the errors of auth.VerifyEmail, and Guards the guards that a later one
	// replaces.
	Columns, Verifications, Guards program.Reports
}

// Analyzer records what each package sets up, and gives its Reports.
var Analyzer = &analysis.Analyzer{
	Name:       "laravelauthsetups",
	Doc:        "find the auth.Session and laravel.Users values of a program, and the calls of auth that reach them",
	Requires:   []*analysis.Analyzer{inspect.Analyzer, tables.Analyzer, handler.Analyzer, application.Analyzer},
	FactTypes:  []analysis.Fact{(*Fact)(nil)},
	ResultType: reflect.TypeFor[Reports](),
	Run:        func(pass *analysis.Pass) (any, error) { return find(pass), nil },
}

func find(pass *analysis.Pass) Reports {
	if program.Framework(pass.Pkg) {
		return Reports{}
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
		return Reports{}
	}
	fact := &Fact{slices.SortedFunc(maps.Values(packages), func(a, b Package) int { return strings.Compare(a.Path, b.Path) })}
	pass.ExportPackageFact(fact)
	reports := Reports{Guards: replacedGuards(pass, fact.Packages)}
	if app := pass.ResultOf[application.Analyzer].(*application.Application); app != nil && app.Listed {
		reports.Columns, reports.Verifications = serving(pass, app, fact.Packages)
	}

	return reports
}

// read reads what the package sets up.
func read(pass *analysis.Pass) Package {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	reader := schema.NewReader(pass.ResultOf[tables.Analyzer].(tables.Tables).Lookup)
	p := Package{Path: pass.Pkg.Path()}
	// installed are the guards that are the only ones of a web stack, by the function.
	installed := map[ast.Node]string{}
	for _, f := range stacks.Of(pass, in) {
		for _, r := range f.Replaced {
			p.Replaced = append(p.Replaced, Replaced{f.Name, r.Words, r.Advice, Site{program.Place(pass, r.Pos), r.Pos}})
		}
		if f.Web != nil {
			installed[f.Web] = f.Name
		}
	}
	keys := map[*ast.Ident]bool{}
	tests := testfile.Of(pass)
	for cur := range in.Root().Preorder((*ast.KeyValueExpr)(nil), (*ast.CallExpr)(nil), (*ast.Ident)(nil)) {
		if tests.Has(cur.Node().Pos()) {
			continue
		}
		var id *ast.Ident
		switch n := cur.Node().(type) {
		case *ast.KeyValueExpr:
			if key, ok := n.Key.(*ast.Ident); ok {
				keys[key] = true
			}
			continue
		case *ast.CallExpr:
			p.Unguarded = p.Unguarded || stacks.LeftOut(pass, n)
			continue
		case *ast.Ident:
			id = n
		}
		object := pass.TypesInfo.Uses[id]
		if object == nil || object.Pkg() == nil {
			continue
		}
		var user types.Type
		if inst, ok := pass.TypesInfo.Instances[id]; ok {
			user = inst.TypeArgs.At(0)
		}
		at := func() Site { return Site{program.Place(pass, id.Pos()), id.Pos()} }
		switch object := object.(type) {
		case *types.Var:
			p.Changed = p.Changed || !keys[id] && program.Option(pass.TypesInfo, id) == "Middleware"
		case *types.TypeName:
			user, ok := sessionUser(pass, id, object)
			if !ok || renames(cur) {
				continue
			}
			if stacks.Generic(user) {
				p.AnySession = true
				continue
			}
			p.Sessions = append(p.Sessions, session(pass, reader, cur, installed, user, at()))
		case *types.Func:
			switch typename.Function(object.Origin()) {
			case authPath + ".Attempt", authPath + ".AttemptThrottled", authPath + ".Logout", authPath + ".Via", authPath + ".ConfirmTwoFactor":
				p.Calls = append(p.Calls, Call{Name: object.Name(), In: around(pass, cur), At: at()})
			case authPath + ".Validate", authPath + ".VerifyEmail", authPath + ".SendResetLink", authPath + ".SendResetLinkWith", authPath + ".ValidateResetToken", authPath + ".ResetPassword":
				// A generic function that calls one says nothing of the type.
				if !stacks.Generic(user) {
					p.Calls = append(p.Calls, Call{object.Name(), typename.Whole(user), columnWords(reader, user, "email"), around(pass, cur), at()})
				}
			}
		}
	}

	return p
}

// sessionUser reports whether id names the type auth.Session, by itself or with an alias, and
// gives its user type.
func sessionUser(pass *analysis.Pass, id *ast.Ident, object *types.TypeName) (types.Type, bool) {
	t := object.Type()
	if inst, ok := pass.TypesInfo.Instances[id]; ok {
		t = inst.Type
	}
	named, ok := types.Unalias(t).(*types.Named)
	if !ok || removed.Named(named, authPath) != "Session" || named.TypeArgs().Len() == 0 {
		return nil, false
	}

	return named.TypeArgs().At(0), true
}

// renames reports whether the type that cur names is only given another name there, as in
// type Guard = auth.Session[User]. What uses that name says what the guard is.
func renames(cur inspector.Cursor) bool {
	for {
		parent := cur.Parent()
		switch n := parent.Node().(type) {
		case *ast.SelectorExpr, *ast.IndexExpr:
			cur = parent
			continue
		case *ast.TypeSpec:
			return n.Assign.IsValid() && n.Type == cur.Node()
		}

		return false
	}
}

// around names the innermost function around cur, or gives "" outside of any.
func around(pass *analysis.Pass, cur inspector.Cursor) string {
	for up := range cur.Enclosing((*ast.FuncDecl)(nil), (*ast.FuncLit)(nil)) {
		if fn, ok := up.Node().(*ast.FuncDecl); ok {
			return pass.TypesInfo.Defs[fn.Name].(*types.Func).FullName()
		}

		return handler.Name(pass, up.Node().(*ast.FuncLit))
	}

	return ""
}

// columnWords is the panic of a query of user's table by column, or "" when the column is
// there, or when the framework panics for another reason first.
func columnWords(reader *schema.Reader, user types.Type, column string) string {
	m := reader.Read(user)
	if m == nil || !m.Usable() || m.JoinRow || m.HasColumn(column) || m.HasEmbed(column) {
		return ""
	}

	return fmt.Sprintf("%s has no column %q: its columns are %s", m.Name, column, strings.Join(m.Columns, ", "))
}

// session reads the use of auth.Session[user] that the identifier at cur names.
func session(pass *analysis.Pass, reader *schema.Reader, cur inspector.Cursor, installed map[ast.Node]string, user types.Type, at Site) Session {
	s := Session{User: typename.Whole(user), At: at}
	lit, ok := literalOf(pass, cur)
	if !ok {
		return s
	}
	var username ast.Expr
	for i, elt := range lit.Elts {
		if kv, ok := elt.(*ast.KeyValueExpr); ok {
			if kv.Key.(*ast.Ident).Name == "Username" {
				username = kv.Value
			}
		} else if i == 0 {
			username = elt
		}
	}
	s.At.pos, s.In, s.Key = lit.Pos(), installed[lit], columnWords(reader, user, "id")
	s.TwoFactor, s.Advice = twofactor.Column(pass, reader, user)
	if username != nil {
		value := pass.TypesInfo.Types[username].Value
		if value == nil {
			return s
		}
		s.Username = constant.StringVal(value)
	}
	s.Read = true
	if s.Username == "" {
		s.Login = columnWords(reader, user, "email")
	} else if words := check.Login(pass, reader, username, user); len(words) > 0 {
		s.Login = words[0]
	}

	return s
}

// literalOf returns the composite literal whose type cur names, when it goes to the
// framework as it is written: it is an argument of a function of the framework, or an
// element of a list of middleware. Another function may change its Username.
func literalOf(pass *analysis.Pass, cur inspector.Cursor) (*ast.CompositeLit, bool) {
	for {
		parent := cur.Parent()
		switch n := parent.Node().(type) {
		case *ast.SelectorExpr, *ast.IndexExpr:
			cur = parent
			continue
		case *ast.CompositeLit:
			if n.Type != cur.Node() {
				return nil, false
			}

			return n, given(pass, parent)
		}

		return nil, false
	}
}

// given reports whether the value at cur is given to the framework.
func given(pass *analysis.Pass, cur inspector.Cursor) bool {
	parent := cur.Parent()
	switch n := parent.Node().(type) {
	case *ast.ParenExpr, *ast.UnaryExpr, *ast.KeyValueExpr:
		return given(pass, parent)
	case *ast.CallExpr:
		sel, ok := ast.Unparen(n.Fun).(*ast.SelectorExpr)

		return ok && program.Framework(pass.TypesInfo.Uses[sel.Sel].Pkg())
	case *ast.CompositeLit:
		list, ok := pass.TypesInfo.TypeOf(n).Underlying().(*types.Slice)

		return ok && removed.Named(list.Elem(), framework+"/web") == "Middleware"
	}

	return false
}

// replacedGuards reports the guards that a later one replaces in the function that options of
// the package name as their Middleware, at the guard, or at the name of a function of another
// package. Nothing is certain where code of the program changes that option.
func replacedGuards(pass *analysis.Pass, packages []Package) (reports program.Reports) {
	if slices.ContainsFunc(packages, func(p Package) bool { return p.Changed }) {
		return nil
	}
	said := map[string]bool{}
	for n := range pass.ResultOf[inspect.Analyzer].(*inspector.Inspector).PreorderSeq((*ast.KeyValueExpr)(nil)) {
		pair := n.(*ast.KeyValueExpr)
		id, ok := pair.Key.(*ast.Ident)
		if !ok || pathvalue.InTest(pass, n) || program.Option(pass.TypesInfo, id) != "Middleware" {
			continue
		}
		name := handler.Name(pass, pair.Value)
		if name == "" || said[name] {
			continue
		}
		said[name] = true
		for _, p := range packages {
			for _, r := range p.Replaced {
				switch {
				case r.In != name:
				case p.Path == pass.Pkg.Path():
					reports = append(reports, analysis.Diagnostic{Pos: r.At.pos, Message: hint.Add(r.Words, r.Advice)})
				case hint.Ours(pass, types.NewPackage(p.Path, "")):
					reports = append(reports, analysis.Diagnostic{Pos: pair.Value.Pos(), Message: hint.Add(r.Words, r.Advice, "auth.Session at "+r.At.Place)})
				}
			}
		}
	}

	return reports
}

// serving reports what the application's guards and providers can't do for the calls of auth
// in the handlers of its routes.
func serving(pass *analysis.Pass, app *application.Application, packages []Package) (columns, verifications program.Reports) {
	report := func(to *program.Reports, site Site, what, words, advice string) {
		// The place is the path of the package and a file of it.
		own := path.Dir(site.Place)
		switch {
		case words == "":
		case own == pass.Pkg.Path():
			*to = append(*to, analysis.Diagnostic{Pos: site.pos, Message: hint.Add(words, advice)})
		case hint.Ours(pass, types.NewPackage(own, "")):
			*to = append(*to, analysis.Diagnostic{Pos: program.Main(pass.Pkg).Pos(), Message: hint.Add(words, advice, what+" at "+site.Place)})
		}
	}
	column := func(site Site, what, words, advice string) { report(&columns, site, what, words, advice) }
	all := guards{of: map[string][]Session{}}
	var calls []Call
	for _, p := range packages {
		all.unknown = all.unknown || p.AnySession
		for _, s := range p.Sessions {
			all.of[s.User] = append(all.of[s.User], s)
		}
		calls = append(calls, p.Calls...)
	}
	guard := all.sole(app.Middleware)
	if slices.ContainsFunc(packages, func(p Package) bool { return p.Unguarded }) {
		// The route of a call may have no guard.
		guard = nil
	}
	providers := map[string]application.Provider{}
	for _, p := range app.Providers {
		providers[p.User] = p
	}
	attempted := false
	for _, call := range calls {
		if call.Name == "Via" && (app.WebRuns[call.In] || !app.OthersRun[call.In]) {
			// A web route may have this guard in place of the stack's.
			guard = nil
		}
		attempted = attempted || (call.Name == "Attempt" || call.Name == "AttemptThrottled") && app.WebRuns[call.In]
	}
	if guard != nil && attempted && all.agree(guard.User) {
		if _, ok := providers[guard.User]; !ok {
			advice := ""
			if guard.Username == "" {
				advice = "set auth.Session's Username to the column of the login"
			}
			column(guard.At, "auth.Session", guard.Login, advice)
		}
	}
	verified := map[string]bool{}
	for _, call := range calls {
		if !app.Runs[call.In] {
			continue
		}
		p, provided := providers[call.User]
		switch call.Name {
		case "Logout":
			if guard == nil || !app.WebRuns[call.In] {
				continue
			}
			if p, ok := providers[guard.User]; !ok || p.Remember {
				column(call.At, "auth.Logout", guard.Key, all.advice(guard.User, ok, "UpdateRememberToken"))
			}
		case "ConfirmTwoFactor":
			if guard == nil || !app.WebRuns[call.In] {
				continue
			}
			if p, ok := providers[guard.User]; !ok || p.TwoFactor {
				column(call.At, "auth.ConfirmTwoFactor", guard.TwoFactor, guard.Advice)
			}
		case "Validate":
			// Validate looks a login up by the Username of the session's guard when the
			// request has one, and by email when it has none.
			named := slices.ContainsFunc(all.of[call.User], func(s Session) bool { return s.Username != "" })
			if !provided && !named && all.agree(call.User) {
				column(call.At, "auth.Validate", call.Words, "give laravel.Users a provider with its own FindForLogin")
			}
		case "SendResetLink", "SendResetLinkWith", "ValidateResetToken", "ResetPassword":
			if !provided || p.Reset {
				column(call.At, "auth."+call.Name, call.Words, all.advice(call.User, provided, "FindByEmail"))
			}
		case "VerifyEmail":
			if !verified[call.User] {
				verified[call.User] = true
				report(&verifications, Site{p.Place, p.Pos()}, "laravel.Users", p.Unverified, "")
			}
		}
	}

	return columns, verifications
}

// guards are the auth.Session values of a program, by their user types. They are unknown when
// there may be more, of any type.
type guards struct {
	of      map[string][]Session
	unknown bool
}

// sole gives the guard of the web stack that the function called middleware sets up, when no
// guard of the program is of another user type, or nil.
func (g guards) sole(middleware string) *Session {
	if g.unknown || middleware == "" || len(g.of) != 1 {
		return nil
	}
	for _, all := range g.of {
		for _, s := range all {
			if s.In == middleware {
				return &s
			}
		}
	}

	return nil
}

// agree reports whether each guard of user is known to have the same Username.
func (g guards) agree(user string) bool {
	all := g.of[user]

	return !g.unknown && !slices.ContainsFunc(all, func(s Session) bool { return !s.Read || s.Username != all[0].Username })
}

// advice is how to give user a provider with its own method, which leaves the logins as they
// are, or "" when that isn't known. The Username of a guard is the column of a login only
// without a provider (auth/guard.go:342-352).
func (g guards) advice(user string, provided bool, method string) string {
	all := g.of[user]
	advice := "give laravel.Users a provider with its own " + method
	switch {
	case provided:
		return "embed the provider that laravel.Users is given in a type with its own " + method
	case !g.agree(user) || len(all) > 0 && all[0].Login != "":
		return ""
	case len(all) > 0 && all[0].Username != "":
		return fmt.Sprintf("%s, and its ModelUsers the Username %q", advice, all[0].Username)
	}

	return advice
}
