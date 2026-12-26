package usertype

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"maps"
	"slices"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/packages"

	"github.com/mpyw/laravel-go-lint/internal/framework"
)

// TestReadersAreTheFrameworks holds readers to the framework's source: the exported
// functions and methods of auth, web, and routing with a user type U that may be any
// are the readers, and three that are given a *U and read no guard.
func TestReadersAreTheFrameworks(t *testing.T) {
	routing := framework.Routing(t)
	var got []string
	for _, pkg := range []*packages.Package{framework.Auth(t), routing.Imports["go.laravel.com/web"], routing} {
		scope := pkg.Types.Scope()
		for _, name := range scope.Names() {
			switch obj := scope.Lookup(name).(type) {
			case *types.Func:
				got = append(got, ofAnyUser(obj)...)
			case *types.TypeName:
				if named, ok := obj.Type().(*types.Named); ok {
					got = append(got, ofAnyUser(slices.Collect(named.Methods())...)...)
				}
			}
		}
	}
	want := slices.Concat(slices.Collect(maps.Keys(readers)), []string{
		"go.laravel.com/auth.Allows", "go.laravel.com/auth.AuthorizeFor", "go.laravel.com/auth.Found",
	})
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("the framework takes any user type in\n%q\nbut readers and the others are\n%q", got, want)
	}
}

// ofAnyUser gives the names of those of fns that are exported and have a type
// parameter U, of their own or of their receiver, without a method in its constraint.
func ofAnyUser(fns ...*types.Func) (names []string) {
	for _, fn := range fns {
		sig := fn.Signature()
		for _, params := range []*types.TypeParamList{sig.TypeParams(), sig.RecvTypeParams()} {
			for param := range params.TypeParams() {
				if fn.Exported() && param.Obj().Name() == "U" && param.Constraint().Underlying().(*types.Interface).Empty() {
					names = append(names, fn.FullName())
				}
			}
		}
	}

	return names
}

// TestAuthenticatableIsTheFrameworks holds authenticatable to auth.Authenticatable.
func TestAuthenticatableIsTheFrameworks(t *testing.T) {
	want := framework.Auth(t).Types.Scope().Lookup("Authenticatable").Type().Underlying()
	if !types.Identical(authenticatable, want) {
		t.Errorf("the framework's Authenticatable is %s, but authenticatable is %s", want, authenticatable)
	}
}

// TestEveryGuardLogsInAnAuthenticatable holds the reason of each report to the
// framework: guard is the only type of auth that is a request's guard, and its user
// type is an Authenticatable.
func TestEveryGuardLogsInAnAuthenticatable(t *testing.T) {
	scope := framework.Auth(t).Types.Scope()
	guards := scope.Lookup("current").Type().Underlying().(*types.Interface)
	var found []string
	for _, name := range scope.Names() {
		named, ok := scope.Lookup(name).Type().(*types.Named)
		if !ok || types.IsInterface(named) || !types.Implements(types.NewPointer(named), guards) {
			continue
		}
		found = append(found, name)
		for param := range named.TypeParams().TypeParams() {
			if got := param.Constraint().String(); got != "go.laravel.com/auth.Authenticatable" {
				t.Errorf("a %s logs in any user that is a %s", name, got)
			}
		}
	}
	if !slices.Equal(found, []string{"guard"}) {
		t.Errorf("the guards of auth are %q, not guard alone", found)
	}
}

// A framework before v0.5.0 has readers without a type, on which userOf once panicked.
func TestUserOfAReaderWithoutAType(t *testing.T) {
	const src = `package p

type User struct{}

type Ability[U any] struct{}

func (Ability[U]) Can() {}

type Channels struct{}

func (*Channels) Private() {}

func use(a Ability[User], c *Channels) {
	a.Can()
	c.Private()
}
`
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "p.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{Uses: map[*ast.Ident]types.Object{}, Instances: map[*ast.Ident]types.Instance{}}
	if _, err := (&types.Config{}).Check("p", fset, []*ast.File{file}, info); err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for id, obj := range info.Uses {
		if fn, ok := obj.(*types.Func); ok {
			got[fn.Name()] = fmt.Sprint(userOf(info, id, fn))
		}
	}
	if want := map[string]string{"Can": "p.User", "Private": "<nil>"}; !maps.Equal(got, want) {
		t.Errorf("the users are %v, not %v", got, want)
	}
}

// TestATypeOfAnotherModuleIsNotMeant gives meant a type that lacks one method of an
// auth.Authenticatable alone. The user can give it to one of the module's, and to no other.
// No type that the fixtures can import is one.
func TestATypeOfAnotherModuleIsNotMeant(t *testing.T) {
	pass := &analysis.Pass{Pkg: types.NewPackage("example.com/app", "app")}
	for path, want := range map[string]string{
		"example.com/app/users": "it has no AuthPassword method: give it AuthPassword() string",
		"example.org/users":     "",
	} {
		pkg := types.NewPackage(path, "users")
		user := types.NewNamed(types.NewTypeName(token.NoPos, pkg, "User", nil), types.NewStruct(nil, nil), nil)
		for method := range authenticatable.Methods() {
			if method.Name() != "AuthPassword" {
				receiver := types.NewParam(token.NoPos, pkg, "", user)
				user.AddMethod(types.NewFunc(token.NoPos, pkg, method.Name(), types.NewSignatureType(receiver, nil, nil, nil, method.Signature().Results(), false)))
			}
		}
		if got := meant(pass, user, types.NewPointer(user), "AuthPassword", false); got != want {
			t.Errorf("meant says %q of a type of %s, not %q", got, path, want)
		}
	}
}
