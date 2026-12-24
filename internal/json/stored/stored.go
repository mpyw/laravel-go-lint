// Package stored reports a value that the framework stores as JSON, and that can't be
// stored, can't be read back, or comes back without what a field of it held.
package stored

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/mpyw/laravel-go-lint/internal/json/decode"
	"github.com/mpyw/laravel-go-lint/internal/json/encode"
	"github.com/mpyw/laravel-go-lint/internal/json/given"
	"github.com/mpyw/laravel-go-lint/internal/model/schema"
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
	// Back says that the value can't be read back, with %s for the type, or is "" when
	// the framework never reads it.
	Back string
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
	if failure := encode.Find(v.As); failure != nil {
		say("every "+v.Act+" fails", failure.Words(pass, v.As, encode.Storage{Keeps: given.Keeps, In: v.In}))
		return
	}
	if found.Encode != nil {
		say("this "+v.Act+" fails", found.Encode.Words(pass, v.As, encode.Storage{Keeps: given.Keeps, In: v.In}))
		return
	}
	if v.Back == "" {
		return
	}
	failure := decode.Find(v.As)
	if failure == nil {
		failure = found.Decode
	}
	switch {
	case failure != nil:
		say(v.Back, failure.Words())
	case found.Lost != nil && !v.Kept:
		say("this "+v.Act+" loses a value", found.Lost.Words())
	}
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
