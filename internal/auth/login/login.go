// Package login finds, across packages, the users that a program logs in with code of its
// own, such as a guard that makes one of the claims of a token, and that may be without a
// password or a remember token.
package login

import (
	"go/ast"
	"go/types"
	"reflect"
	"slices"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/auth/credential"
	"github.com/mpyw/laravel-go-lint/internal/auth/origin"
	"github.com/mpyw/laravel-go-lint/internal/program"
	"github.com/mpyw/laravel-go-lint/internal/route/pathvalue"
	"github.com/mpyw/laravel-go-lint/internal/testfile"
	"github.com/mpyw/laravel-go-lint/internal/typename"
)

const authPath = "go.laravel.com/auth"

// givers are the functions that log a user in, by the place of the user, or of the function
// that gives it.
var givers = map[string]int{
	authPath + ".Via":                       0,
	"(" + authPath + ".RequestGuard[U]).Or": 0,
	authPath + ".WithUser":                  1,
}

// A Fact names the secrets that a user whom a package logs in, or one of those that it
// imports, may be without.
type Fact struct{ Lacks []string }

// AFact marks Fact as an analysis fact.
func (*Fact) AFact() {}

// Lacks are the names of the secrets that a logged-in user may be without, as
// origin.Secret names them.
type Lacks map[string]bool

// Analyzer finds the secrets that logged-in users may be without.
var Analyzer = &analysis.Analyzer{
	Name:       "laravellogins",
	Doc:        "find the users that auth.Via and auth.WithUser are given, and the secrets that they may be without",
	Requires:   []*analysis.Analyzer{inspect.Analyzer, credential.Analyzer},
	FactTypes:  []analysis.Fact{(*Fact)(nil)},
	ResultType: reflect.TypeFor[Lacks](),
	Run:        func(pass *analysis.Pass) (any, error) { return find(pass), nil },
}

func find(pass *analysis.Pass) Lacks {
	lacks := Lacks{}
	if program.Framework(pass.Pkg) {
		return lacks
	}
	for _, f := range program.Facts(pass) {
		for _, name := range f.Fact.(*Fact).Lacks {
			lacks[name] = true
		}
	}
	if pathvalue.Reaches(pass.Pkg) {
		read(pass, lacks)
	}
	if len(lacks) > 0 {
		var fact Fact
		for name := range lacks {
			fact.Lacks = append(fact.Lacks, name)
		}
		slices.Sort(fact.Lacks)
		pass.ExportPackageFact(&fact)
	}

	return lacks
}

// read adds the secrets that a user whom the package logs in may be without.
func read(pass *analysis.Pass, lacks Lacks) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	tests := testfile.Of(pass)
	for c := range in.Root().Preorder((*ast.CallExpr)(nil)) {
		call := c.Node().(*ast.CallExpr)
		fn := typeutil.StaticCallee(pass.TypesInfo, call)
		if fn == nil || tests.Has(call.Pos()) {
			continue
		}
		at, ok := givers[typename.Function(fn.Origin())]
		if !ok || at >= len(call.Args) {
			continue
		}
		var body *ast.BlockStmt
		for outer := range c.Enclosing((*ast.FuncDecl)(nil)) {
			body = outer.Node().(*ast.FuncDecl).Body
		}
		f := &origin.Function{Pass: pass, Facts: pass.ResultOf[credential.Analyzer].(*credential.Facts), Body: body}
		for _, name := range missing(f, call.Args[at]) {
			lacks[name] = true
		}
	}
}

// missing gives the names of the secrets that a user may be without: given itself, or what
// it returns when it is a function.
func missing(f *origin.Function, given ast.Expr) (names []string) {
	users := []ast.Expr{given}
	t := f.Pass.TypesInfo.TypeOf(given)
	if signature, ok := t.Underlying().(*types.Signature); ok {
		t = signature.Results().At(0).Type()
		users, f.Body = returned(f.Pass, given)
	}
	pointer, ok := t.Underlying().(*types.Pointer)
	if !ok {
		// A nil logs nobody in.
		return nil
	}
	if _, generic := types.Unalias(pointer.Elem()).(*types.TypeParam); generic {
		return []string{origin.Any}
	}
	f.Sent = users
	for _, s := range f.Row(pointer.Elem()) {
		if slices.ContainsFunc(users, func(user ast.Expr) bool {
			return !f.Pass.TypesInfo.Types[user].IsNil() && !slices.ContainsFunc(f.Secrets(user), func(has origin.Secret) bool { return has.Name() == s.Name() })
		}) {
			names = append(names, s.Name())
		}
	}

	return names
}

// returned gives the users that the function given returns, with its body. A function that
// isn't written in the package returns one that isn't known, a bad expression.
func returned(pass *analysis.Pass, given ast.Expr) (users []ast.Expr, body *ast.BlockStmt) {
	switch given := ast.Unparen(given).(type) {
	case *ast.FuncLit:
		body = given.Body
	case *ast.Ident:
		for _, file := range pass.Files {
			for _, decl := range file.Decls {
				if fn, ok := decl.(*ast.FuncDecl); ok && pass.TypesInfo.Defs[fn.Name] == pass.TypesInfo.Uses[given] {
					body = fn.Body
				}
			}
		}
	}
	if body == nil {
		return []ast.Expr{&ast.BadExpr{}}, nil
	}
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.ReturnStmt:
			if len(n.Results) == 0 {
				users = append(users, &ast.BadExpr{})
			} else {
				users = append(users, n.Results[0])
			}
		}

		return true
	})

	return users, body
}
