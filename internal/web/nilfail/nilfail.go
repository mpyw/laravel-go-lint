// Package nilfail reports the calls of web.Fail that are certain to be given
// a nil error. The response is then a 500, and its error says that Fail was
// given nil (web/error.go:88-93, go.laravel.com v0.6.0), whatever the handler
// meant to answer.
package nilfail

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/ssa"

	"github.com/mpyw/laravel-go-lint/internal/hint"
	"github.com/mpyw/laravel-go-lint/internal/lazyssa"
)

// words is the framework's, without its package's prefix.
const words = "Fail needs an error, but it was given nil"

// Run reports each call of web.Fail whose argument is nil: nil itself, or a
// value that the code has just found to be nil.
func Run(pass *analysis.Pass) {
	calls := map[token.Pos]*ast.CallExpr{}
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		call := n.(*ast.CallExpr)
		calls[call.Lparen] = call
	})
	for _, fn := range lazyssa.Functions(pass, "go.laravel.com/web", "Fail") {
		for _, block := range fn.Blocks {
			for _, instr := range block.Instrs {
				check(pass, calls, instr)
			}
		}
	}
}

// check reports instr when it is such a call.
func check(pass *analysis.Pass, calls map[token.Pos]*ast.CallExpr, instr ssa.Instruction) {
	// A call that go or defer makes drops its response.
	call, ok := instr.(*ssa.Call)
	if !ok {
		return
	}
	callee := call.Common().StaticCallee()
	if callee == nil {
		return
	}
	if fn, ok := callee.Object().(*types.Func); !ok || fn.FullName() != "go.laravel.com/web.Fail" {
		return
	}
	// A test may give it nil to see what it answers.
	if strings.HasSuffix(pass.Fset.Position(instr.Pos()).Filename, "_test.go") {
		return
	}
	arg := call.Common().Args[0]
	if !certain(instr.Block(), arg) {
		return
	}
	at := calls[instr.Pos()]
	name := ""
	if id, ok := ast.Unparen(at.Args[0]).(*ast.Ident); ok && id.Name != "nil" {
		name = id.Name + " is nil here"
	}
	pass.ReportRangef(at, "%s", hint.Add(words, name))
}

// certain reports whether v is nil on every way to block: a nil of its own, or one that a
// comparison with nil has found. It isn't when another comparison there has found it not to
// be nil, since no run then gets to block.
func certain(block *ssa.BasicBlock, v ssa.Value) bool {
	found := isNil(v)
	for ; block.Idom() != nil; block = block.Idom() {
		above := block.Idom()
		branch, ok := above.Instrs[len(above.Instrs)-1].(*ssa.If)
		// A block with one way in, from a branch, is one of its two sides.
		if !ok || len(block.Preds) != 1 {
			continue
		}
		compare, ok := branch.Cond.(*ssa.BinOp)
		if !ok || !comparesWithNil(compare, v) {
			continue
		}
		if (compare.Op == token.EQL) != (block == above.Succs[0]) {
			return false
		}
		found = true
	}

	return found
}

// comparesWithNil reports whether compare has v on one side and nil on the other.
func comparesWithNil(compare *ssa.BinOp, v ssa.Value) bool {
	return isNil(compare.X) && same(compare.Y, v) || isNil(compare.Y) && same(compare.X, v)
}

// same reports whether two values are one, or both nil, each use of which is a value of its own.
func same(a, b ssa.Value) bool {
	return a == b || isNil(a) && isNil(b)
}

func isNil(v ssa.Value) bool {
	constant, ok := v.(*ssa.Const)

	return ok && constant.IsNil()
}
