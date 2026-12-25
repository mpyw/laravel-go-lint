// Package username reports a Username of auth.Session that nothing looks up. Session uses
// it for the lookup only of the auth.ModelUsers that it makes itself, when laravel.Users
// gives none. So with a provider that embeds auth.ModelUsers without a Username of its
// own, a login is looked up by email.
package username

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strconv"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/model/schema"
	"github.com/mpyw/laravel-go-lint/internal/model/tables"
)

const (
	rootPath = "go.laravel.com"
	authPath = "go.laravel.com/auth"
)

// Run reports each Username of an auth.Session[U] that is another column of U than email,
// when the package gives laravel.Users a provider for U that looks up email.
func Run(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	var providers typeutil.Map
	var sessions []*ast.CompositeLit
	applications := 0
	in.Preorder([]ast.Node{(*ast.CallExpr)(nil), (*ast.CompositeLit)(nil)}, func(n ast.Node) {
		if strings.HasSuffix(pass.Fset.Position(n.Pos()).Filename, "_test.go") {
			return
		}
		switch n := n.(type) {
		case *ast.CallExpr:
			fn := typeutil.StaticCallee(pass.TypesInfo, n)
			if fn == nil || fn.Pkg() == nil || fn.Pkg().Path() != rootPath || fn.Name() != "Users" || len(n.Args) != 1 {
				return
			}
			// laravel.Users(users) is a provider of the U that users implements.
			user := pass.TypesInfo.Instances[instantiated(n.Fun)].TypeArgs.At(0)
			given, _ := providers.At(user).([]ast.Expr)
			providers.Set(user, append(given, n.Args[0]))
		case *ast.CompositeLit:
			switch t := pass.TypesInfo.TypeOf(n); {
			case isNamed(t, rootPath, "Options"):
				applications++
			case isNamed(t, authPath, "Session"):
				sessions = append(sessions, n)
			}
		}
	})
	// With several applications, a Session may not be of the one that has the provider.
	if applications > 1 {
		return
	}
	reader := schema.NewReader(pass.ResultOf[tables.Analyzer].(tables.Tables).Lookup)
	for _, session := range sessions {
		value, username := usernameOf(pass.TypesInfo, session)
		if username == "" || username == "email" {
			continue
		}
		user := types.Unalias(pass.TypesInfo.TypeOf(session)).(*types.Named).TypeArgs().At(0)
		given, _ := providers.At(user).([]ast.Expr)
		if len(given) != 1 {
			continue
		}
		provider := looksUpEmail(pass.TypesInfo, given[0])
		if provider == nil {
			continue
		}
		model := reader.Read(user)
		if model == nil || !model.Usable() || !model.HasColumn(username) || !model.HasColumn("email") {
			continue
		}
		name := func(t types.Type) string {
			return types.TypeString(t, func(p *types.Package) string { return p.Name() })
		}
		whose := "since laravel.Users gives it a " + name(provider) + " whose auth.ModelUsers has no Username"
		if isNamed(provider, authPath, "ModelUsers") {
			whose = "since laravel.Users gives it an auth.ModelUsers without a Username"
		}
		pass.Reportf(value.Pos(), "%s is looked up by email, not %s, %s: set Username: %s on that ModelUsers", "a login of "+name(user), username, whose, strconv.Quote(username))
	}
}

// instantiated returns the identifier of the generic function that fun calls, which holds
// the types that it is instantiated with.
func instantiated(fun ast.Expr) *ast.Ident {
	switch fun := ast.Unparen(fun).(type) {
	case *ast.IndexExpr:
		return instantiated(fun.X)
	case *ast.SelectorExpr:
		return fun.Sel
	default:
		return fun.(*ast.Ident)
	}
}

// usernameOf returns the Username of a literal of auth.Session, and its constant text.
func usernameOf(info *types.Info, session *ast.CompositeLit) (ast.Expr, string) {
	for _, element := range session.Elts {
		pair, ok := element.(*ast.KeyValueExpr)
		if !ok {
			return nil, ""
		}
		if pair.Key.(*ast.Ident).Name != "Username" {
			continue
		}
		if value := info.Types[pair.Value].Value; value != nil {
			return pair.Value, constant.StringVal(value)
		}
	}

	return nil, ""
}

// looksUpEmail returns the type of the provider when it is certain to look a login up by
// email: a literal of auth.ModelUsers, or of a struct whose FindForLogin is that of an
// auth.ModelUsers that it embeds, where the literal sets no Username.
func looksUpEmail(info *types.Info, provider ast.Expr) types.Type {
	value := ast.Unparen(provider)
	if address, ok := value.(*ast.UnaryExpr); ok && address.Op == token.AND {
		value = address.X
	}
	lit, ok := value.(*ast.CompositeLit)
	if !ok {
		return nil
	}
	t := info.TypeOf(lit)
	if isNamed(t, authPath, "ModelUsers") {
		if len(lit.Elts) == 0 {
			return t
		}

		return nil
	}
	object, _, _ := types.LookupFieldOrMethod(t, true, nil, "FindForLogin")
	method, ok := object.(*types.Func)
	if !ok || !isNamed(method.Type().(*types.Signature).Recv().Type(), authPath, "ModelUsers") {
		return nil
	}
	for _, element := range lit.Elts {
		pair, ok := element.(*ast.KeyValueExpr)
		if !ok {
			return nil
		}
		// A field that is embedded may hold the Username, but for a ModelUsers that
		// sets nothing.
		field := info.Uses[pair.Key.(*ast.Ident)].(*types.Var)
		if field.Name() == "Username" && field.Pkg().Path() == authPath {
			// A field that an embedded ModelUsers promotes.
			return nil
		}
		if !field.Embedded() {
			continue
		}
		set, ok := ast.Unparen(pair.Value).(*ast.CompositeLit)
		if !ok || len(set.Elts) != 0 || !isNamed(field.Type(), authPath, "ModelUsers") {
			return nil
		}
	}

	return t
}

// isNamed reports whether t is the type name of the package at path, or an instance of it.
func isNamed(t types.Type, path, name string) bool {
	named, ok := types.Unalias(t).(*types.Named)

	return ok && named.Obj().Name() == name && named.Obj().Pkg() != nil && named.Obj().Pkg().Path() == path
}
