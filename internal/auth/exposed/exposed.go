// Package exposed checks the password hashes and remember tokens that a response sends.
package exposed

import (
	"go/ast"
	"go/types"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/auth/credential"
	"github.com/mpyw/laravel-go-lint/internal/auth/login"
	"github.com/mpyw/laravel-go-lint/internal/auth/origin"
	"github.com/mpyw/laravel-go-lint/internal/typename"
)

const (
	webPath     = "go.laravel.com/web"
	inertiaPath = "go.laravel.com/inertia"
)

// senders are the functions that send a value, by what sends it, and the place of the
// value.
var senders = map[string]struct {
	what string
	arg  int
}{
	webPath + ".JSON":           {"web.JSON", 0},
	webPath + ".Created":        {"web.Created", 0},
	inertiaPath + ".Share":      {"the page", 2},
	inertiaPath + ".RenderPage": {"the page", 0},
}

// Run reports each value that a response sends with a user's secret in it. The logged-in user
// may be without those of lacks.
func Run(pass *analysis.Pass, facts *credential.Facts, lacks login.Lacks) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	for n := range in.PreorderSeq((*ast.FuncDecl)(nil)) {
		body := n.(*ast.FuncDecl).Body
		if body == nil || strings.HasSuffix(pass.Fset.File(n.Pos()).Name(), "_test.go") {
			continue
		}
		whats, values := sent(pass, body)
		f := &origin.Function{Pass: pass, Facts: facts, Body: body, Sent: values, Lacks: lacks}
		for i, value := range values {
			report(pass, whats[i], value, f.Secrets(value))
		}
	}
}

// sent gives the values that the function sends, and what sends each.
func sent(pass *analysis.Pass, body *ast.BlockStmt) (whats []string, values []ast.Expr) {
	send := func(what string, value ast.Expr) {
		whats, values = append(whats, what), append(values, value)
	}
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.CallExpr:
			fn := typeutil.StaticCallee(pass.TypesInfo, n)
			if fn == nil {
				break
			}
			if sender, ok := senders[fn.Origin().FullName()]; ok && sender.arg < len(n.Args) {
				send(sender.what, n.Args[sender.arg])
			}
		case *ast.CompositeLit:
			if props(pass.TypesInfo.TypeOf(n)) {
				for _, element := range n.Elts {
					send("the page", element.(*ast.KeyValueExpr).Value)
				}
			}
		case *ast.AssignStmt:
			for i, lhs := range n.Lhs {
				index, ok := ast.Unparen(lhs).(*ast.IndexExpr)
				if ok && len(n.Lhs) == len(n.Rhs) && props(pass.TypesInfo.TypeOf(index.X)) {
					send("the page", n.Rhs[i])
				}
			}
		}

		return true
	})

	return whats, values
}

// props reports whether t is inertia.Props.
func props(t types.Type) bool {
	return typename.Is(t, inertiaPath+".Props")
}

// report names each secret once. It doesn't name the tag json:"-", which would drop the
// password from the input of a program that reads a request into the same type.
func report(pass *analysis.Pass, what string, value ast.Expr, secrets []origin.Secret) {
	var reported []*types.Var
	for _, s := range secrets {
		field := s.Field()
		if slices.Contains(reported, field) {
			continue
		}
		reported = append(reported, field)
		owner := types.TypeString(s.Owner, (*types.Package).Name)
		pass.Reportf(value.Pos(), "%s sends %s in %s.%s, since JSON keeps every exported field: send a struct with only the fields that the page needs", what, s.Words, owner, field.Name())
	}
}
