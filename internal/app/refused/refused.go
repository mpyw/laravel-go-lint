// Package refused checks the settings of laravel.Middleware that are written out and that
// laravel.New refuses: an entry of TrustedProxies that is no address or network, one of
// TrustedHeaders that is no forwarded header, and a TokenPrefix with a character that isn't
// allowed. Line numbers are those of go.laravel.com v0.7.0.
package refused

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"net/http"
	"net/netip"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/mpyw/laravel-go-lint/internal/app/removed"
	"github.com/mpyw/laravel-go-lint/internal/variable"
)

// A Setting is a text that the boot refuses, at At. Field is the setting as the code names it,
// such as m.TrustedProxies, and Words are the framework's.
type Setting struct {
	At           ast.Expr
	Field, Words string
}

// checks give, for each setting, the first text of its value that the framework refuses and
// the words of the error, or nil. The boot reads each setting, whatever is wrong with
// another.
var checks = []struct {
	field string
	first func(pass *analysis.Pass, value ast.Expr) (ast.Expr, string)
}{
	{"TrustedProxies", proxy},
	{"TrustedHeaders", header},
	{"TokenPrefix", prefix},
}

// forwarded are the headers that the framework knows (web/proxy.go:86-93).
var forwarded = []string{"Forwarded", "X-Forwarded-For", "X-Forwarded-Host", "X-Forwarded-Port", "X-Forwarded-Prefix", "X-Forwarded-Proto"}

// A mention is a selector of the function's parameter, with the nodes around it.
type mention struct {
	sel    *ast.SelectorExpr
	around []ast.Node
}

// Of gives the settings of an application's function that the boot refuses each time that the
// function gets to them. Only the last mention of a setting counts, since a later one may
// change it, and there is none when the function gives its parameter to other code.
func Of(pass *analysis.Pass, fn removed.Function) (found []Setting) {
	param := pass.TypesInfo.Defs[fn.Param]
	mentions := map[string][]mention{}
	// jumps is set when the function may leave a block before its end.
	known, jumps := true, false
	ast.PreorderStack(fn.Body, nil, func(n ast.Node, stack []ast.Node) bool {
		switch n := n.(type) {
		case *ast.ReturnStmt:
			jumps = jumps || !slices.ContainsFunc(stack, func(n ast.Node) bool { _, ok := n.(*ast.FuncLit); return ok })
		case *ast.BranchStmt:
			jumps = true
			known = known && n.Tok != token.GOTO
		case *ast.Ident:
			if pass.TypesInfo.Uses[n] != param {
				break
			}
			sel, ok := stack[len(stack)-1].(*ast.SelectorExpr)
			if !ok {
				known = false

				break
			}
			mentions[sel.Sel.Name] = append(mentions[sel.Sel.Name], mention{sel, slices.Clone(stack[:len(stack)-1])})
		}

		return true
	})
	if !known {
		return nil
	}
	for _, check := range checks {
		all := mentions[check.field]
		if len(all) == 0 || slices.ContainsFunc(all, mention.unordered) {
			continue
		}
		last := all[len(all)-1]
		value := last.value()
		if value == nil || last.constantly(pass) || check.field == "TokenPrefix" && (jumps || !tokens(pass, mentions["Tokens"], last)) {
			continue
		}
		if at, words := check.first(pass, value); at != nil {
			found = append(found, Setting{at, fn.Param.Name + "." + check.field, words})
		}
	}

	return found
}

// unordered reports whether m may run at another time than its place in the code tells: in
// a loop, in a function, or through a pointer that is taken there.
func (m mention) unordered() bool {
	address, ok := m.around[len(m.around)-1].(*ast.UnaryExpr)

	return removed.Repeats(m.around) || ok && address.Op == token.AND
}

// constantly reports whether m is in an if statement with a constant condition, whose code
// may never run.
func (m mention) constantly(pass *analysis.Pass) bool {
	return slices.ContainsFunc(m.around, func(n ast.Node) bool {
		branch, ok := n.(*ast.IfStmt)

		return ok && pass.TypesInfo.Types[branch.Cond].Value != nil
	})
}

// value is what m is assigned, or nil.
func (m mention) value() ast.Expr {
	assign, ok := m.around[len(m.around)-1].(*ast.AssignStmt)
	if !ok || assign.Tok != token.ASSIGN || len(assign.Lhs) != len(assign.Rhs) {
		return nil
	}
	i := slices.Index(assign.Lhs, ast.Expr(m.sel))
	if i < 0 {
		return nil
	}

	return assign.Rhs[i]
}

// tokens reports whether Tokens is certain to be true when the function has set the prefix:
// each mention of it sets it to true, and one of them is in a block around that of the prefix.
// Without it, the framework never reads the prefix (api_auth.go:14, :56).
func tokens(pass *analysis.Pass, all []mention, prefix mention) bool {
	certain := false
	for _, m := range all {
		value := m.value()
		if value == nil || m.unordered() {
			return false
		}
		if v := pass.TypesInfo.Types[value].Value; v == nil || !constant.BoolVal(v) {
			return false
		}
		certain = certain || slices.Contains(prefix.around, removed.Block(m.around))
	}

	return certain
}

// proxy reads a list as web.ParseProxies does (web/proxy.go:26-47), which reads nothing after
// a "*".
func proxy(pass *analysis.Pass, list ast.Expr) (ast.Expr, string) {
	for e, text := range entries(pass, list) {
		text = strings.TrimSpace(text)
		if text == "*" {
			return nil, ""
		}
		_, network := netip.ParsePrefix(text)
		if _, address := netip.ParseAddr(text); network != nil && address != nil {
			return e, fmt.Sprintf("%q isn't an IP address or network, such as 10.0.0.0/8", text)
		}
	}

	return nil, ""
}

// header reads a list as (web.Proxies).WithHeaders does (web/proxy.go:53-65).
func header(pass *analysis.Pass, list ast.Expr) (ast.Expr, string) {
	for e, text := range entries(pass, list) {
		if !slices.Contains(forwarded, http.CanonicalHeaderKey(strings.TrimSpace(text))) {
			return e, fmt.Sprintf("%q isn't a forwarded header: use %s", text, strings.Join(forwarded, ", "))
		}
	}

	return nil, ""
}

// prefix reads a text as the boot does (api_auth.go:59-63).
func prefix(pass *analysis.Pass, value ast.Expr) (ast.Expr, string) {
	text, _ := variable.Text(pass.TypesInfo, value)
	if !strings.ContainsFunc(text, func(c rune) bool {
		return (c < 'a' || c > 'z') && (c < 'A' || c > 'Z') && (c < '0' || c > '9') && !strings.ContainsRune("-._~+/", c)
	}) {
		return nil, ""
	}

	return value, "a token prefix may contain only ASCII letters, digits, and -._~+/"
}

// entries gives the texts of a list that is written out, up to the first that isn't constant,
// which the framework may refuse before the others. A list with indexes may have another
// order.
func entries(pass *analysis.Pass, list ast.Expr) func(yield func(ast.Expr, string) bool) {
	return func(yield func(ast.Expr, string) bool) {
		lit, ok := ast.Unparen(list).(*ast.CompositeLit)
		if !ok || slices.ContainsFunc(lit.Elts, func(e ast.Expr) bool { _, keyed := e.(*ast.KeyValueExpr); return keyed }) {
			return
		}
		for _, e := range lit.Elts {
			if text, ok := variable.Text(pass.TypesInfo, e); !ok || !yield(e, text) {
				return
			}
		}
	}
}
