package lacking

import (
	"go/ast"
	"go/constant"
	"go/types"
	"maps"
	"slices"
	"strings"
	"testing"

	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/framework"
	"github.com/mpyw/laravel-go-lint/internal/program/vetted"
)

// TestTheFunctionsAreTheFrameworks holds sessions to the functions of auth that ask for a
// session before anything else, with the name that each gives in its error, and tokens to those
// that read the settings of the tokens.
func TestTheFunctionsAreTheFrameworks(t *testing.T) {
	package_ := framework.Auth(t)
	// bodies are those of the exported functions and of the methods that aren't exported, which
	// have the methods of the guard among them.
	bodies := map[string]*ast.BlockStmt{}
	for _, file := range package_.Syntax {
		for _, decl := range file.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok && (fn.Recv == nil) == fn.Name.IsExported() {
				bodies[fn.Name.Name] = fn.Body
			}
		}
	}
	calls := func(node ast.Node, visit func(name string, call *ast.CallExpr)) {
		ast.Inspect(node, func(n ast.Node) bool {
			if call, ok := n.(*ast.CallExpr); ok {
				if fn, ok := typeutil.Callee(package_.TypesInfo, call).(*types.Func); ok && fn.Pkg() == package_.Types {
					visit(fn.Name(), call)
				}
			}

			return true
		})
	}
	// asks gives the name in the error of a function that asks for a session first.
	var asks func(name string) string
	asks = func(name string) (operation string) {
		body := bodies[name]
		if body == nil || len(body.List) == 0 {
			return ""
		}
		calls(body.List[0], func(called string, call *ast.CallExpr) {
			if called == "requireSession" {
				operation = constant.StringVal(package_.TypesInfo.Types[call.Args[0]].Value)
			}
		})
		if len(body.List) > 2 || operation != "" {
			return operation
		}
		calls(body, func(called string, _ *ast.CallExpr) {
			if operation == "" && called != name && called != "currentOf" && called != "guardOf" {
				operation = asks(called)
			}
		})

		return operation
	}
	found := map[string]string{}
	var owned []string
	for _, name := range package_.Types.Scope().Names() {
		fn, ok := package_.Types.Scope().Lookup(name).(*types.Func)
		if !ok || !fn.Exported() {
			continue
		}
		if operation := asks(name); operation != "" {
			found[name] = operation
		}
		calls(bodies[name].List[0], func(called string, _ *ast.CallExpr) {
			if called == "tokenPrefix" {
				owned = append(owned, name)
			}
		})
	}
	if !maps.Equal(found, sessions) {
		t.Errorf("the framework asks for a session in %v, not %v", found, sessions)
	}
	if slices.Sort(owned); !slices.Equal(owned, tokens) {
		t.Errorf("the framework needs tokens in %q, not %q", owned, tokens)
	}
}

// go vet gives a package the facts of its direct imports alone, and reads those from export
// data. Package below seems to reach no framework, and still has to pass on that package
// setting turns the tokens on.
func TestTheSettingOfAnIndirectImport(t *testing.T) {
	program := func(name, imports string) string {
		return `package main

import (
	"go.laravel.com"

	"example.com/app/auth/lacking/unguarded"
` + imports + `)

func main() { laravel.Run(unguarded.Options()) }

// ` + name + `
`
	}
	got := vetted.Messages(t, Analyzer, "example.com/app", map[string]string{
		"auth/lacking/without": program("without", ""),
		"auth/lacking/with":    program("with", "\t_ \"example.com/app/auth/lacking/below\"\n"),
		"auth/lacking/setting": `package setting

import "go.laravel.com"

func On(m *laravel.Middleware) { m.Tokens = true }
`,
		"auth/lacking/below": `package below

import _ "example.com/app/auth/lacking/setting"
`,
	})
	if words := got["auth/lacking/without"]; len(words) != 5 || !slices.ContainsFunc(words, func(w string) bool { return strings.HasPrefix(w, disabled) }) {
		t.Errorf("the reports without the setting are %q", words)
	}
	if words := got["auth/lacking/with"]; len(words) != 0 {
		t.Errorf("the reports with the setting are %q", words)
	}
}

func TestFact(*testing.T) { new(Fact).AFact() }
