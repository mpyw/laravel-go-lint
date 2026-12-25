// Package usertype reports the uses of the functions of go.laravel.com/auth, web,
// and routing that read the logged-in user as a type that no guard can log in.
package usertype

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/mpyw/laravel-go-lint/internal/hint"
	"github.com/mpyw/laravel-go-lint/internal/model/schema"
	"github.com/mpyw/laravel-go-lint/internal/queue/jobtype"
)

// A reader is a function that reads the logged-in user as its type argument U.
type reader struct {
	// panics says when a use of it with the type %s panics.
	panics string
	// fix says how a use of it gets another U, before loggedIn, and then what the code
	// has to check once it does. Whoever changes only the type may compare the ID of a
	// user with that of a team, and let in the user 7 for the team 7.
	fix, then string
}

// loggedIn is the type that a reader has to ask for. In a program that compiles, that is an
// auth.Authenticatable, and so never the type of a report. In one that is still being
// written, or that needs a change for a new version of the framework, it may be.
const loggedIn = " the type that auth.Session or auth.Via logs in"

// readers are the exported functions that read the logged-in user as a type that
// may be any. The others, such as auth.Login, take only an auth.Authenticatable, so
// the compiler refuses what this package reports. Each reads the user before it
// does anything else with it. TestReadersAreTheFrameworks reads the framework's
// source for them.
//
// No fix names auth.AuthorizeFor, which checks a subject that it is given, such as a team's
// plan. It never shows who the visitor is.
var readers = map[string]reader{
	"go.laravel.com/auth.User":                      {"auth.User[%s] panics on every call", "read the user as", ""},
	"(*go.laravel.com/web.Request).User":            {"Request.User[%s] panics on every call", "read the user as", ""},
	"go.laravel.com/auth.Authorize":                 {"auth.Authorize[%s] panics on every call", "pass an ability of", ", and check there what this user may do"},
	"go.laravel.com/auth.Can":                       {"auth.Can[%s] panics on every call", "pass an ability of", ", and check there what this user may do"},
	"(go.laravel.com/auth.Ability[U]).Allowed":      {"Allowed of an auth.Ability[%s] panics on every call", "use an ability of", ", and check there what this user may do"},
	"(go.laravel.com/auth.GuestAbility[U]).Allowed": {"Allowed of an auth.GuestAbility[%s] panics on every call", "use an ability of", ", and check there what this user may do"},
	"(*go.laravel.com/routing.Channels).Private":    {"Channels.Private[%s] panics on every subscription", "declare the callback's second parameter as a pointer to", ", and check there that this user may join"},
	"(*go.laravel.com/routing.Channels).Presence":   {"Channels.Presence[%s] panics on every subscription", "declare the callback's second parameter as a pointer to", ", and check there that this user may join"},
}

// authenticatable is auth.Authenticatable (auth/users.go:146), which a package that
// reads the user of a web.Request needn't import.
var authenticatable = func() *types.Interface {
	text := types.NewTuple(types.NewParam(token.NoPos, nil, "", types.Typ[types.String]))
	var methods []*types.Func
	for _, name := range []string{"AuthIdentifier", "AuthPassword", "AuthRememberToken"} {
		methods = append(methods, types.NewFunc(token.NoPos, nil, name, types.NewSignatureType(nil, nil, nil, nil, text, false)))
	}

	return types.NewInterfaceType(methods, nil).Complete()
}()

// Authenticatable reports whether t is an auth.Authenticatable, which each user that a
// guard logs in is.
func Authenticatable(t types.Type) bool { return types.Implements(t, authenticatable) }

// Run reports each use of a reader, called or not, with a type that isn't an
// auth.Authenticatable. The only guards are those of auth, for users of a type
// that is one (guard, auth/guard.go:354). Without a guard, the reader panics with
// one message (auth/auth.go:164, web/request.go:601), and with one, since it asks
// for another type than the guard's, with another (auth/auth.go:76,
// web/request.go:606), for a guest too. So a report says what is true of both.
func Run(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.Ident)(nil)}, func(n ast.Node) {
		id := n.(*ast.Ident)
		fn, ok := pass.TypesInfo.Uses[id].(*types.Func)
		if !ok {
			return
		}
		r, ok := readers[fn.Origin().FullName()]
		if !ok {
			return
		}
		user := userOf(pass.TypesInfo, id, fn)
		if user == nil || types.Implements(user, authenticatable) {
			return
		}
		// A type parameter has no words, so a generic function is silent.
		if words := r.words(pass, user); words != "" {
			pass.ReportRangef(id, "%s", words)
		}
	})
}

// userOf returns the type as which fn, a reader that id names, reads the user: its
// own first type argument, or that of the ability whose method it is. It is nil in a
// framework before v0.5.0, some of whose readers take no type.
func userOf(info *types.Info, id *ast.Ident, fn *types.Func) types.Type {
	if inst, ok := info.Instances[id]; ok {
		return inst.TypeArgs.At(0)
	}

	ability, ok := fn.Signature().Recv().Type().(*types.Named)
	if !ok || ability.TypeArgs().Len() == 0 {
		return nil
	}

	return ability.TypeArgs().At(0)
}

// words says why a use of r with user panics, and the fix.
func (r reader) words(pass *analysis.Pass, user types.Type) string {
	// A pointer has the methods with either receiver, but one to an interface or to
	// another pointer has none.
	holder := user
	switch user.Underlying().(type) {
	case *types.Interface, *types.Pointer:
	default:
		holder = types.NewPointer(user)
	}
	format := r.panics + ", since no guard can log in a user of that type: "
	method, wrong := types.MissingMethod(holder, authenticatable, true)
	if method == nil {
		return schema.TypeWords(format+"only *%s implements auth.Authenticatable, so give its auth methods value receivers", user, user)
	}
	format += r.fix + loggedIn + r.then
	// A pointer or an interface with the methods is still no user of a guard for a
	// struct, and then there is no report.
	if holder != user {
		if change := implement(pass, user, holder, method.Name(), wrong); change != "" {
			return schema.TypeWords(format+", or, if that is %s, "+change, user, user)
		}
	}

	return schema.TypeWords(format, user)
}

// implement says how user, whose pointer is holder, becomes an auth.Authenticatable, or ""
// when it isn't the user's to change. The method called name is the first that it lacks, or
// that is wrong, since it has another signature.
func implement(pass *analysis.Pass, user, holder types.Type, name string, wrong bool) string {
	source := name + "() string"
	lacks := 0
	for method := range authenticatable.Methods() {
		if jobtype.Method(holder, method.Name()) == nil {
			lacks++
		}
	}
	switch {
	// Method finds none with type parameters of its own.
	case wrong && jobtype.Method(holder, name) != nil:
		return jobtype.Fix(pass, user, name, source, "its "+name+" method", "declare %s as "+source)
	case !hint.Editable(pass, user):
		return ""
	case !wrong && lacks == 1:
		return "give it the method " + source
	}

	return "give it the methods of auth.Authenticatable"
}
