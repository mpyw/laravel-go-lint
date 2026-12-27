package unregistered

import (
	"go/ast"
	"go/constant"
	"go/types"
	"slices"
	"strings"
	"testing"

	"github.com/mpyw/laravel-go-lint/internal/framework"
	"github.com/mpyw/laravel-go-lint/internal/program/vetted"
)

// TestTheProvidersAreTheFrameworks holds builtin to the providers that package social has,
// and logins to its functions that take a provider.
func TestTheProvidersAreTheFrameworks(t *testing.T) {
	package_ := framework.Root(t).Imports["go.laravel.com/auth/social"]
	var names []string
	for _, file := range package_.Syntax {
		ast.Inspect(file, func(n ast.Node) bool {
			spec, ok := n.(*ast.ValueSpec)
			if !ok || spec.Names[0].Name != "builtins" {
				return true
			}
			for _, element := range spec.Values[0].(*ast.CompositeLit).Elts {
				names = append(names, constant.StringVal(package_.TypesInfo.Types[element.(*ast.KeyValueExpr).Key].Value))
			}

			return false
		})
	}
	slices.Sort(names)
	if !slices.Equal(names, builtin) {
		t.Errorf("the framework has %q, not %q", names, builtin)
	}
	scope := package_.Types.Scope()
	provider := scope.Lookup("Provider").Type()
	var functions []string
	for _, name := range scope.Names() {
		object := scope.Lookup(name)
		if f, ok := object.(*types.Func); ok && object.Exported() && f.Signature().Params().Len() > 1 && f.Signature().Params().At(1).Type() == provider &&
			types.TypeString(f.Signature().Params().At(0).Type(), nil) == "*go.laravel.com/web.Request" {
			functions = append(functions, social+"."+name)
		}
	}
	for _, name := range functions {
		if _, ok := logins[name]; !ok {
			t.Errorf("%s takes a provider and isn't read", name)
		}
	}
	if len(functions) != len(logins) {
		t.Errorf("the framework takes a provider in %q", functions)
	}
}

// go vet gives a package the facts of its direct imports alone, and reads those from export
// data. Package plug seems to reach no framework, and still has to pass on the provider that
// package sso adds.
func TestTheProvidersOfIndirectImports(t *testing.T) {
	sources := map[string]string{
		"auth/social/plugged": `package main

import (
	"go.laravel.com"
	"go.laravel.com/config"

	"example.com/app/auth/social/logins"
	_ "example.com/app/auth/social/plug"
)

func main() {
	laravel.Run(laravel.Options{Packages: plugged, Middleware: func(*laravel.Middleware, *config.Config) {}, Routes: laravel.Routes{Web: logins.Routes}})
}

var plugged []laravel.Package
`,
		"auth/social/sso": `package sso

import (
	"go.laravel.com"
	"go.laravel.com/auth/social"
)

var names = []func(*laravel.Registrar){func(app *laravel.Registrar) {
	app.SocialProvider("bitbucket", social.OAuth2{User: social.UserInfo("https://bitbucket.org/userinfo")})
}}

func init() { names = nil }
`,
		"auth/social/plug": `package plug

import _ "example.com/app/auth/social/sso"
`,
	}
	got := vetted.Messages(t, Analyzer, "example.com/app", sources)["auth/social/plugged"]
	if len(got) == 0 || slices.ContainsFunc(got, func(words string) bool { return strings.Contains(words, "bitbucket") }) {
		t.Errorf("the reports are %q, not those of the providers that package sso doesn't add", got)
	}
}

func TestFact(*testing.T) { new(Fact).AFact() }
