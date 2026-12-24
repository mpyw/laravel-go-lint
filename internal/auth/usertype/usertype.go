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

	"github.com/mpyw/laravel-go-lint/internal/model/schema"
)

// A reader is a function that reads the logged-in user as its type argument U.
type reader struct {
	// panics says when a use of it with the type %s panics.
	panics string
	// other is the function that does the same for a subject that isn't the
	// logged-in user, or "".
	other string
}

// readers are the exported functions that read the logged-in user as a type that
// may be any. The others, such as auth.Login, take only an auth.Authenticatable, so
// the compiler refuses what this package reports. Each reads the user before it
// does anything else with it. TestReadersAreTheFrameworks reads the framework's
// source for them.
var readers = map[string]reader{
	"go.laravel.com/auth.User":                      {"auth.User[%s] panics on every call", ""},
	"(*go.laravel.com/web.Request).User":            {"Request.User[%s] panics on every call", ""},
	"go.laravel.com/auth.Authorize":                 {"auth.Authorize[%s] panics on every call", "auth.AuthorizeFor"},
	"go.laravel.com/auth.Can":                       {"auth.Can[%s] panics on every call", "auth.Allows"},
	"(go.laravel.com/auth.Ability[U]).Allowed":      {"Allowed of an auth.Ability[%s] panics on every call", "auth.Allows"},
	"(go.laravel.com/auth.GuestAbility[U]).Allowed": {"Allowed of an auth.GuestAbility[%s] panics on every call", "auth.Allows"},
	"(*go.laravel.com/routing.Channels).Private":    {"Channels.Private[%s] panics on every subscription", ""},
	"(*go.laravel.com/routing.Channels).Presence":   {"Channels.Presence[%s] panics on every subscription", ""},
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
		if types.Implements(user, authenticatable) {
			return
		}
		// A type parameter has no words, so a generic function is silent.
		if words := r.words(user); words != "" {
			pass.ReportRangef(id, "%s", words)
		}
	})
}

// userOf returns the type as which fn, a reader that id names, reads the user: its
// own first type argument, or that of the ability whose method it is.
func userOf(info *types.Info, id *ast.Ident, fn *types.Func) types.Type {
	if inst, ok := info.Instances[id]; ok {
		return inst.TypeArgs.At(0)
	}

	return fn.Signature().Recv().Type().(*types.Named).TypeArgs().At(0)
}

// words says why a use of r with user panics, and the fix where one is certain.
func (r reader) words(user types.Type) string {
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
	problem := "missing method "
	if wrong {
		problem = "wrong type for method "
	}
	format += "it doesn't implement auth.Authenticatable (" + problem + method.Name() + ")"
	if r.other != "" {
		format += "; for a subject that isn't the logged-in user, call " + r.other
	}

	return schema.TypeWords(format, user)
}
