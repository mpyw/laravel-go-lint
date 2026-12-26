// Package setup finds, across packages, the guards and the user providers that a program
// sets up, the values of auth.Session and of laravel.Users, and the calls of auth that reach
// them. It reports, in package main, what they can't do.
//
// Which provider a user type has is known only from the whole program. Every UserProvider is
// made by laravel.Users, so a type that no laravel.Users of the program names has auth's
// ModelUsers. A laravel.Users of a type parameter leaves that unknown for every type.
package setup

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/types"
	"maps"
	"reflect"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/mpyw/laravel-go-lint/internal/hint"
	"github.com/mpyw/laravel-go-lint/internal/model/calls"
	"github.com/mpyw/laravel-go-lint/internal/model/check"
	"github.com/mpyw/laravel-go-lint/internal/model/schema"
	"github.com/mpyw/laravel-go-lint/internal/model/tables"
	"github.com/mpyw/laravel-go-lint/internal/program"
	"github.com/mpyw/laravel-go-lint/internal/queue/jobtype"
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
	Path      string
	Providers []Provider
	Sessions  []Session
	Calls     []Call
	// AnyProvided is set by a laravel.Users of a type that isn't known, and AnySession
	// by an auth.Session of one.
	AnyProvided, AnySession bool
}

// A Provider is one laravel.Users of the users of type User.
type Provider struct {
	User string
	// Registered is set when the call is written in the Users of the options.
	Registered bool
	// Reset and Remember are set when auth.ModelUsers has the FindByEmail and the
	// UpdateRememberToken that run for the provider.
	Reset, Remember bool
	// Unverified is what auth.VerifyEmail returns, when the provider can't store a
	// verification.
	Unverified string
	At         Site
}

// A Session is one use of the type auth.Session[User].
type Session struct {
	User string
	// Read is set when the use is a value written out, whose Username is Username.
	Read     bool
	Username string
	// Login is the panic of the lookup of a login by ModelUsers.FindForLogin, and Key
	// that of UpdateRememberToken.
	Login, Key string
	At         Site
}

// A Call is a call of a function of auth, such as ResetPassword. User is its type
// argument, or "" for a function without one, and Words the panic of its lookup by email.
type Call struct {
	Name, User, Words string
	At                Site
}

// A Site is a place of a package.
type Site struct {
	Place string
	at    ast.Node
}

// Reports are the reports on a package, by the analyzer that makes them.
type Reports struct {
	// Columns are the panics of auth.ModelUsers for a column that the user model lacks,
	// and Verifications the errors of auth.VerifyEmail.
	Columns, Verifications program.Reports
}

// Analyzer records what each package sets up, and gives the Reports of package main.
var Analyzer = &analysis.Analyzer{
	Name:       "laravelauthsetups",
	Doc:        "find the auth.Session and laravel.Users values of a program, and the calls of auth that reach them",
	Requires:   []*analysis.Analyzer{inspect.Analyzer, tables.Analyzer},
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
	if own := read(pass); !reflect.DeepEqual(own, Package{Path: own.Path}) {
		packages[own.Path] = own
	}
	if len(packages) == 0 {
		return Reports{}
	}
	fact := &Fact{slices.SortedFunc(maps.Values(packages), func(a, b Package) int { return strings.Compare(a.Path, b.Path) })}
	pass.ExportPackageFact(fact)
	if program.Main(pass.Pkg) == nil {
		return Reports{}
	}

	return report(pass, fact.Packages)
}

// read reads what the package sets up.
func read(pass *analysis.Pass) Package {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	reader := schema.NewReader(pass.ResultOf[tables.Analyzer].(tables.Tables).Lookup)
	p := Package{Path: pass.Pkg.Path()}
	registered := map[ast.Node]bool{}
	for _, list := range Lists(pass, in) {
		for _, elt := range list.Elts {
			registered[Element(elt)] = true
		}
	}
	for cur := range in.Root().Preorder((*ast.Ident)(nil)) {
		id := cur.Node().(*ast.Ident)
		object := pass.TypesInfo.Uses[id]
		if object == nil || object.Pkg() == nil || strings.HasSuffix(pass.Fset.File(id.Pos()).Name(), "_test.go") {
			continue
		}
		var user types.Type
		if inst, ok := pass.TypesInfo.Instances[id]; ok {
			user = inst.TypeArgs.At(0)
		}
		at := Site{program.Place(pass, id.Pos()), id}
		switch object := object.(type) {
		case *types.TypeName:
			if object.Pkg().Path() != authPath || object.Name() != "Session" || user == nil {
				continue
			}
			if generic(user) {
				p.AnySession = true
				continue
			}
			p.Sessions = append(p.Sessions, session(pass, reader, cur, user, at))
		case *types.Func:
			switch object.Origin().FullName() {
			case framework + ".Users":
				if generic(user) {
					p.AnyProvided = true
					continue
				}
				p.Providers = append(p.Providers, provider(pass, registered, cur, user, at))
			case authPath + ".Attempt", authPath + ".AttemptThrottled", authPath + ".Logout":
				p.Calls = append(p.Calls, Call{Name: object.Name(), At: at})
			case authPath + ".Validate", authPath + ".VerifyEmail", authPath + ".SendResetLink", authPath + ".SendResetLinkWith", authPath + ".ValidateResetToken", authPath + ".ResetPassword":
				// A generic function that calls one says nothing of the type.
				if !generic(user) {
					p.Calls = append(p.Calls, Call{object.Name(), key(user), columnWords(reader, user, "email"), at})
				}
			}
		}
	}

	return p
}

// key names a user type, whatever alias of it is written.
func key(user types.Type) string {
	if pointer, ok := types.Unalias(user).(*types.Pointer); ok {
		return "*" + key(pointer.Elem())
	}

	return types.TypeString(types.Unalias(user), nil)
}

// generic reports whether t names a type parameter.
func generic(t types.Type) bool {
	switch t := types.Unalias(t).(type) {
	case *types.TypeParam:
		return true
	case *types.Pointer:
		return generic(t.Elem())
	case *types.Named:
		for arg := range t.TypeArgs().Types() {
			if generic(arg) {
				return true
			}
		}
	}

	return false
}

// columnWords is the panic of a query of user's table by column, or "" when the column is
// there, or when the framework panics for another reason first.
func columnWords(reader *schema.Reader, user types.Type, column string) string {
	if !calls.Usable(user) {
		return ""
	}
	m := reader.Read(user)
	if m == nil || !m.Usable() || m.JoinRow || m.HasColumn(column) || m.HasEmbed(column) {
		return ""
	}

	return fmt.Sprintf("%s has no column %q: its columns are %s", m.Name, column, strings.Join(m.Columns, ", "))
}

// session reads the use of auth.Session[user] that the identifier at cur names.
func session(pass *analysis.Pass, reader *schema.Reader, cur inspector.Cursor, user types.Type, at Site) Session {
	s := Session{User: key(user), Key: columnWords(reader, user, "id"), At: at}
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
	if username != nil {
		value := pass.TypesInfo.Types[username].Value
		if value == nil {
			return s
		}
		s.Username = constant.StringVal(value)
	}
	s.Read = true
	s.At.at = lit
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

		return ok && isNamed(list.Elem(), framework+"/web", "Middleware")
	}

	return false
}

func isNamed(t types.Type, path, name string) bool {
	named, ok := types.Unalias(t).(*types.Named)

	return ok && named.Obj().Pkg() != nil && named.Obj().Pkg().Path() == path && named.Obj().Name() == name
}

// provider reads the use of laravel.Users[user] that the identifier at cur names.
func provider(pass *analysis.Pass, registered map[ast.Node]bool, cur inspector.Cursor, user types.Type, at Site) Provider {
	p := Provider{User: key(user), At: at}
	for {
		if call, ok := cur.Node().(*ast.CallExpr); ok {
			t := pass.TypesInfo.TypeOf(call.Args[0])
			p.At.at = call.Args[0]
			p.Registered = registered[call]
			// What a value of an interface holds isn't known.
			if !types.IsInterface(t) {
				p.Reset = ofModelUsers(t, "FindByEmail")
				p.Remember = ofModelUsers(t, "UpdateRememberToken")
				p.Unverified = unverified(t, user)
			}

			return p
		}
		switch cur.Parent().Node().(type) {
		case *ast.SelectorExpr, *ast.IndexExpr, *ast.ParenExpr:
			cur = cur.Parent()
		case *ast.CallExpr:
			call := cur.Parent().Node().(*ast.CallExpr)
			if call.Fun != cur.Node() {
				return p
			}
			cur = cur.Parent()
		default:
			return p
		}
	}
}

// Lists gives the lists of providers that a package writes as the Users of the options.
func Lists(pass *analysis.Pass, in *inspector.Inspector) (lists []*ast.CompositeLit) {
	add := func(key, value ast.Expr) {
		id, ok := key.(*ast.Ident)
		if !ok || program.Option(pass.TypesInfo, id) != "Users" {
			return
		}
		lit, ok := ast.Unparen(value).(*ast.CompositeLit)
		if !ok {
			return
		}
		if list, ok := pass.TypesInfo.TypeOf(lit).Underlying().(*types.Slice); ok && isNamed(list.Elem(), framework, "UserProvider") {
			lists = append(lists, lit)
		}
	}
	for n := range in.PreorderSeq((*ast.KeyValueExpr)(nil), (*ast.AssignStmt)(nil)) {
		switch n := n.(type) {
		case *ast.KeyValueExpr:
			add(n.Key, n.Value)
		case *ast.AssignStmt:
			for i, lhs := range n.Lhs {
				if sel, ok := ast.Unparen(lhs).(*ast.SelectorExpr); ok && len(n.Lhs) == len(n.Rhs) {
					add(sel.Sel, n.Rhs[i])
				}
			}
		}
	}

	return lists
}

// Element gives the value of an element of a list, without its index.
func Element(elt ast.Expr) ast.Expr {
	if kv, ok := elt.(*ast.KeyValueExpr); ok {
		elt = kv.Value
	}

	return ast.Unparen(elt)
}

// ofModelUsers reports whether the method called name of t is auth.ModelUsers'.
func ofModelUsers(t types.Type, name string) bool {
	method := jobtype.Method(t, name)
	if method == nil {
		return false
	}
	recv := method.Origin().Signature().Recv().Type()

	return isNamed(recv, authPath, "ModelUsers")
}

// unverified is the error that auth.VerifyEmail returns for the provider t of user, or ""
// when t is an auth.EmailVerifier of it (auth/verification.go:123).
func unverified(t, user types.Type) string {
	if method := jobtype.Method(t, "MarkEmailAsVerified"); method != nil {
		signature := method.Signature()
		if signature.Params().Len() == 2 && signature.Results().Len() == 1 && !signature.Variadic() &&
			isNamed(signature.Params().At(0).Type(), "context", "Context") &&
			types.Identical(signature.Params().At(1).Type(), types.NewPointer(user)) &&
			types.Identical(signature.Results().At(0).Type(), types.Universe.Lookup("error").Type()) {
			return ""
		}
	}

	return schema.TypeWords("VerifyEmail stores the verification with the application's Users, but %s has no MarkEmailAsVerified method: add one, or embed auth.ModelUsers", t)
}

// report gives the reports on the program of packages, whose main package pass checks.
func report(pass *analysis.Pass, packages []Package) (reports Reports) {
	providers := map[string][]Provider{}
	sessions := map[string][]Session{}
	called := map[string][]Call{}
	anyProvided, anySession := false, false
	own := map[string]string{}
	for _, p := range packages {
		anyProvided = anyProvided || p.AnyProvided
		anySession = anySession || p.AnySession
		for _, v := range p.Providers {
			providers[v.User] = append(providers[v.User], v)
			own[v.At.Place] = p.Path
		}
		for _, v := range p.Sessions {
			sessions[v.User] = append(sessions[v.User], v)
			own[v.At.Place] = p.Path
		}
		for _, v := range p.Calls {
			called[v.Name] = append(called[v.Name], v)
			own[v.At.Place] = p.Path
		}
	}
	main := program.Main(pass.Pkg)
	at := func(into *program.Reports, site Site, what, words, advice string) {
		switch {
		case words == "":
		case own[site.Place] == pass.Pkg.Path():
			*into = append(*into, analysis.Diagnostic{Pos: site.at.Pos(), Message: hint.Add(words, advice)})
		case hint.Ours(pass, types.NewPackage(own[site.Place], "")):
			*into = append(*into, analysis.Diagnostic{Pos: main.Pos(), Message: hint.Add(words, advice, what+" at "+site.Place)})
		}
	}
	if anyProvided {
		return reports
	}
	attempts := len(called["Attempt"]) > 0 || len(called["AttemptThrottled"]) > 0
	for _, user := range slices.Sorted(maps.Keys(sessions)) {
		all := sessions[user]
		// sole says that each guard of the session is of this type, so that a function
		// without a type, such as auth.Attempt, reaches it.
		sole := !anySession && len(sessions) == 1
		read, same := true, true
		for _, s := range all {
			read = read && s.Read
			same = same && s.Username == all[0].Username
		}
		if sole && attempts && read && same && len(providers[user]) == 0 {
			for _, s := range all {
				advice := ""
				if s.Username == "" {
					advice = "set auth.Session's Username to the column of the login"
				}
				at(&reports.Columns, s.At, "auth.Session", s.Login, advice)
			}
		}
		if sole && !slices.ContainsFunc(providers[user], func(p Provider) bool { return !p.Remember }) {
			for _, call := range called["Logout"] {
				at(&reports.Columns, call.At, "auth.Logout", all[0].Key, "give laravel.Users a provider with its own UpdateRememberToken")
			}
		}
	}
	// The calls that name their type are read in the program that installs a session guard
	// of it. Another program of the module may import the package of such a call, and not
	// the one that registers the providers.
	for _, call := range called["Validate"] {
		// Validate looks a login up by the Username of the session's guard when the
		// request has one, and by email when it has none.
		email := !slices.ContainsFunc(sessions[call.User], func(s Session) bool { return !s.Read || s.Username != "" })
		if email && !anySession && len(sessions[call.User]) > 0 && len(providers[call.User]) == 0 {
			at(&reports.Columns, call.At, "auth.Validate", call.Words, "give laravel.Users a provider with its own FindForLogin")
		}
	}
	for _, name := range []string{"SendResetLink", "SendResetLinkWith", "ValidateResetToken", "ResetPassword"} {
		for _, call := range called[name] {
			if len(sessions[call.User]) > 0 && !slices.ContainsFunc(providers[call.User], func(p Provider) bool { return !p.Reset }) {
				at(&reports.Columns, call.At, "auth."+name, call.Words, "give laravel.Users a provider with its own FindByEmail")
			}
		}
	}
	verified := map[string]bool{}
	for _, call := range called["VerifyEmail"] {
		all := providers[call.User]
		if verified[call.User] || !slices.ContainsFunc(all, func(p Provider) bool { return p.Registered }) ||
			slices.ContainsFunc(all, func(p Provider) bool { return p.Unverified == "" }) {
			continue
		}
		verified[call.User] = true
		for _, p := range all {
			if p.Registered {
				at(&reports.Verifications, p.At, "laravel.Users", p.Unverified, "")
			}
		}
	}

	return reports
}
