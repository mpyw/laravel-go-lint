// Package stored reports a value that the framework stores as JSON, and that can't be
// stored, can't be read back, or comes back without what a field of it held.
package stored

import (
	"cmp"
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/json/decode"
	"github.com/mpyw/laravel-go-lint/internal/json/encode"
	"github.com/mpyw/laravel-go-lint/internal/json/given"
	"github.com/mpyw/laravel-go-lint/internal/model/schema"
	"github.com/mpyw/laravel-go-lint/internal/typename"
	"github.com/mpyw/laravel-go-lint/internal/validation/entry"
)

// A Value is one that the framework stores.
type Value struct {
	At analysis.Range
	// Type is the type that a report names.
	Type types.Type
	// As is the type that the framework gives json.Marshal, which Pointed gives for
	// most values.
	As types.Type
	// Expr is the value, or nil when only its type is known.
	Expr ast.Expr
	// Act is what stores the value, to go after "every" or "this", with %s for the
	// type, such as "dispatch of %s".
	Act string
	// Fails is what the framework does then, or "" for "fails".
	Fails string
	// Back says that the value can't be read back, with %s for the type, or is "" when
	// the framework never reads it, or reads it into a type that isn't known.
	Back string
	// Held is Back for a type that is an interface with methods, when only the type is
	// known: a nil can be read back, and nothing else. It is "" where a nil may be all
	// that there is, as for the result of a step.
	Held string
	// In is where the program has the value again, such as Handle.
	In string
	// Kept is whether an unexported field may count, though it isn't stored.
	Kept bool
}

// Report reports the first of the mistakes in v: one of its type before one of the
// value in the call, and one that fails before a field that is lost.
func Report(pass *analysis.Pass, v Value) {
	var found given.Found
	// A slice of jobs is no job.
	if v.Expr != nil && types.Identical(pass.TypesInfo.TypeOf(v.Expr), v.Type) {
		found = given.Find(pass.TypesInfo, v.As, v.Expr, v.In)
	}
	say := func(format, why string) {
		if words := schema.TypeWords(format+", since ", v.Type); words != "" {
			pass.ReportRangef(v.At, "%s", words+why)
		}
	}
	fails, storage := cmp.Or(v.Fails, "fails"), encode.Storage{Keeps: given.Keeps, In: v.In}
	if v.Back == "" {
		storage.Keeps = given.Writes
	}
	if failure := encode.Find(v.As); failure != nil {
		say("every "+v.Act+" "+fails, failure.Words(pass, v.As, storage))
		return
	}
	if found.Encode != nil {
		say("this "+v.Act+" "+fails, found.Encode.Words(pass, v.As, storage))
		return
	}
	if v.Back == "" {
		return
	}
	failure := decode.Find(v.As)
	back := v.Back
	// Of a value that is written out, package given reads what the interface holds.
	if failure == nil && v.Held != "" && methodsOnly(v.As) {
		back, failure = v.Held, decode.Hidden("", "use a type that isn't an interface")
	}
	if failure == nil {
		failure = found.Decode
	}
	switch {
	case failure != nil:
		say(back, failure.Words())
	case found.Lost != nil && !v.Kept:
		say("this "+v.Act+" loses its field "+found.Lost.Path, found.Lost.Words)
	}
}

// methodsOnly reports whether t is an interface with methods. json.Unmarshal calls
// no method of one, since it may be nil.
func methodsOnly(t types.Type) bool {
	i, ok := t.Underlying().(*types.Interface)
	_, generic := types.Unalias(t).(*types.TypeParam)

	return ok && !generic && !i.Empty()
}

// Calls gives visit each call of a function or a method whose full name is in names,
// with the name and the arguments after the receiver. One whose arguments are all the
// results of another call isn't given.
func Calls(pass *analysis.Pass, names map[string]bool, visit func(call *ast.CallExpr, name string, args []ast.Expr)) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		call := n.(*ast.CallExpr)
		fn := typeutil.StaticCallee(pass.TypesInfo, call)
		if fn == nil {
			return
		}
		name := typename.Function(fn.Origin())
		if !names[name] {
			return
		}
		args := entry.Args(pass.TypesInfo, call)
		if sig := fn.Signature(); !sig.Variadic() && len(args) < sig.Params().Len() {
			return
		}
		visit(call, name, args)
	})
}

// Given reports the value that e gives a parameter of type any, which v has the words
// for. The type of what e is has to be known: nothing is reported of an interface.
func Given(pass *analysis.Pass, e ast.Expr, v Value) {
	t := pass.TypesInfo.TypeOf(e)
	v.At, v.Type, v.As, v.Expr = e, t, Pointed(t, e), e
	Report(pass, v)
}

// Pointed returns the type that e, of type t, is stored as. It is what a pointer points
// to when e shows that it isn't nil: json.Marshal encodes a nil pointer as null.
func Pointed(t types.Type, e ast.Expr) types.Type {
	pointer, ok := types.Unalias(t).(*types.Pointer)
	if !ok {
		return t
	}
	if address, ok := ast.Unparen(e).(*ast.UnaryExpr); !ok || address.Op != token.AND {
		return t
	}

	return pointer.Elem()
}
