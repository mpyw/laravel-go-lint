// Package flagged reports the flags of go.laravel.com/feature whose values can't be
// stored as JSON, or read back. A flag keeps each value but the zero one as JSON
// (encode, feature/check.go:221), and resolves a feature again each time that the
// stored value doesn't decode (decode, :239). Line numbers are those of
// go.laravel.com v0.5.0.
package flagged

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/mpyw/laravel-go-lint/internal/json/stored"
)

const define = "go.laravel.com/feature.Define"

// Run reports each flag whose values the store can't hold.
func Run(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.Ident)(nil)}, func(n ast.Node) {
		id := n.(*ast.Ident)
		instance, ok := pass.TypesInfo.Instances[id]
		if !ok {
			return
		}
		fn, ok := pass.TypesInfo.Uses[id].(*types.Func)
		if !ok || fn.FullName() != define {
			return
		}
		t := instance.TypeArgs.At(1)
		stored.Report(pass, stored.Value{At: id, Type: t, As: t, Act: "activation of a feature with a non-zero %s", Back: "the store never gives back a non-zero %s", Held: "the store never gives back a non-zero %s"})
	})
}
