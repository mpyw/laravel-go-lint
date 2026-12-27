// Package unshown reports a response that is meant to show a new token of auth.CreateToken
// and never does. The text of the token is in a field of auth.NewAccessToken that JSON leaves
// out (auth/tokens.go:66-73, go.laravel.com v0.7.0), and the database has only its hash.
package unshown

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/ssa"

	"github.com/mpyw/laravel-go-lint/internal/lazyssa"
	"github.com/mpyw/laravel-go-lint/internal/testfile"
	"github.com/mpyw/laravel-go-lint/internal/typename"
)

const words = "%s never shows the text of the new token, since the JSON of auth.NewAccessToken leaves it out: send its PlainText()"

// senders are the functions that answer with the JSON of a value.
var senders = map[string]string{
	"go.laravel.com/web.JSON":    "web.JSON",
	"go.laravel.com/web.Created": "web.Created",
}

// Run reports each such response, when the function does nothing else with the token that may
// show its text. A test may show what is sent.
func Run(pass *analysis.Pass) {
	functions := lazyssa.Functions(pass, "go.laravel.com/auth", "CreateToken")
	if functions == nil {
		return
	}
	calls := map[token.Pos]*ast.CallExpr{}
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		calls[n.(*ast.CallExpr).Lparen] = n.(*ast.CallExpr)
	})
	tests := testfile.Of(pass)
	for _, fn := range functions {
		if tests.Has(fn.Pos()) {
			continue
		}
		for _, block := range fn.Blocks {
			for _, instr := range block.Instrs {
				extract, ok := instr.(*ssa.Extract)
				if !ok || extract.Index != 0 || called(extract.Tuple) != "go.laravel.com/auth.CreateToken" {
					continue
				}
				f := follower{seen: map[ssa.Value]bool{}}
				if !f.follow(extract) {
					continue
				}
				for _, call := range f.sent {
					pass.ReportRangef(calls[call.Pos()].Args[0], words, senders[called(call)])
				}
			}
		}
	}
}

// A follower finds the responses that send a new token.
type follower struct {
	seen map[ssa.Value]bool
	sent []*ssa.Call
}

// follow follows v, which holds the token, to those responses. It returns false when v gets to
// anything else, which may show the text of the token.
func (f *follower) follow(v ssa.Value) bool {
	if f.seen[v] {
		return true
	}
	f.seen[v] = true
	for _, use := range *v.Referrers() {
		switch use := use.(type) {
		case *ssa.BinOp, *ssa.FieldAddr:
			// It is compared with nil, or the record of the token is read.
		case *ssa.UnOp:
			if !f.follow(use) {
				return false
			}
		case *ssa.MakeInterface:
			if !f.follow(use) {
				return false
			}
		case *ssa.MapUpdate:
			if made, ok := use.Map.(*ssa.MakeMap); !ok || !f.follow(made) {
				return false
			}
		case *ssa.Call:
			if senders[called(use)] == "" {
				return false
			}
			f.sent = append(f.sent, use)
		default:
			return false
		}
	}

	return true
}

// called is the full name of the function of the framework that v is a call of, or "".
func called(v ssa.Value) string {
	call, ok := v.(*ssa.Call)
	if !ok {
		return ""
	}
	fn := call.Call.StaticCallee()
	if fn == nil {
		return ""
	}
	if fn.Origin() != nil {
		fn = fn.Origin()
	}
	object, ok := fn.Object().(*types.Func)
	if !ok {
		return ""
	}

	return typename.Function(object)
}
