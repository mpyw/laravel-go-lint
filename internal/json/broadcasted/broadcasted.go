// Package broadcasted reports the payloads and the Inertia props of broadcast events
// that can't be written as JSON (prepare, broadcast/broadcast.go:482, :539). The
// payload is the event itself, or what its BroadcastWith returns (:378). Line numbers
// are those of go.laravel.com v0.5.0.
package broadcasted

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/mpyw/laravel-go-lint/internal/event/given"
	"github.com/mpyw/laravel-go-lint/internal/json/stored"
	"github.com/mpyw/laravel-go-lint/internal/queue/jobtype"
)

const (
	on    = "BroadcastOn"
	with  = "BroadcastWith"
	props = "BroadcastProps"

	channels = "() []go.laravel.com/broadcast.Channel"
	shape    = "() any"
)

// Run reports each payload of a broadcast that can't be encoded.
func Run(pass *analysis.Pass) {
	for _, event := range given.Events(pass) {
		// An event without BroadcastOn isn't broadcast, and one with BroadcastWith isn't
		// the payload.
		if jobtype.Signature(event.Type, on) != channels || jobtype.Signature(event.Type, with) == shape {
			continue
		}
		stored.Given(pass, event.At, stored.Value{Act: "broadcast of %s"})
	}
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.FuncDecl)(nil)}, func(n ast.Node) {
		method(pass, n.(*ast.FuncDecl))
	})
}

// method reports what a BroadcastWith or a BroadcastProps of a broadcast event
// returns.
func method(pass *analysis.Pass, decl *ast.FuncDecl) {
	name := decl.Name.Name
	if decl.Recv == nil || decl.Body == nil || name != with && name != props {
		return
	}
	sig := pass.TypesInfo.Defs[decl.Name].Type().(*types.Signature)
	recv := sig.Recv().Type()
	if !broadcast(recv) || jobtype.Signature(recv, name) != shape {
		return
	}
	ast.Inspect(decl.Body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.ReturnStmt:
			// A bare return gives what the result holds by then.
			for _, result := range n.Results {
				stored.Given(pass, result, stored.Value{Act: "broadcast of %s"})
			}
		}

		return true
	})
}

// broadcast reports whether the framework broadcasts each value that has the methods
// of recv. A method with a pointer receiver is none of a value's, so a type whose
// value is broadcast without it has no report: package event says that it isn't
// called.
func broadcast(recv types.Type) bool {
	if _, ok := types.Unalias(recv).(*types.Pointer); ok {
		return jobtype.Signature(recv, on) == channels && jobtype.Signature(types.Unalias(recv).(*types.Pointer).Elem(), on) != channels
	}

	return jobtype.Signature(types.NewPointer(recv), on) == channels
}
