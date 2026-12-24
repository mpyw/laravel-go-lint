// Package jobtype reads the methods of a job's type as go.laravel.com/queue
// does: with reflect, from the method set of the exact type that it is given. A
// value has no method with a pointer receiver there.
package jobtype

import (
	"go/types"
	"strings"
)

// Handle and HandleSignature are the name and the Signature of the method that
// makes a type a job (queue/job.go:319).
const (
	Handle          = "Handle"
	HandleSignature = "(context.Context) error"
)

// Method returns the method called name in the method set of t, or nil when t has
// none.
func Method(t types.Type, name string) *types.Func {
	selection := types.NewMethodSet(t).Lookup(nil, name)
	if selection == nil {
		return nil
	}
	method := selection.Obj().(*types.Func)
	// Reflect lists no method with type parameters of its own.
	if method.Signature().TypeParams().Len() > 0 {
		return nil
	}

	return method
}

// Signature returns the signature of the Method called name, or "" when t has
// none. It writes only the types, each with its package's
// path, as in (context.Context) error, so that two signatures are the same text
// when the framework takes them as the same.
func Signature(t types.Type, name string) string {
	method := Method(t, name)
	if method == nil {
		return ""
	}
	sig := method.Signature()

	return "(" + list(sig.Params()) + ") " + list(sig.Results())
}

// PointerSignature returns the Signature of a method that a pointer to t has and
// t itself lacks, since its receiver is a pointer, or "" when there is none.
func PointerSignature(t types.Type, name string) string {
	if Signature(t, name) != "" {
		return ""
	}

	return Signature(types.NewPointer(t), name)
}

// IsJob reports whether the framework can run a value of t: whether t has the
// method Handle(ctx context.Context) error.
func IsJob(t types.Type) bool {
	return Signature(t, Handle) == HandleSignature
}

func list(vars *types.Tuple) string {
	var out []string
	for v := range vars.Variables() {
		out = append(out, Spell(v.Type()))
	}

	return strings.Join(out, ", ")
}

// Spell writes a type that the queue asks for, such as *go.laravel.com/queue.Batch.
// An alias is the type that it stands for. A type of another shape, such as a
// map, is "?".
func Spell(t types.Type) string {
	switch t := types.Unalias(t).(type) {
	case *types.Named:
		if t.Obj().Pkg() == nil {
			return t.Obj().Name()
		}

		return t.Obj().Pkg().Path() + "." + t.Obj().Name()
	case *types.Pointer:
		return "*" + Spell(t.Elem())
	case *types.Slice:
		return "[]" + Spell(t.Elem())
	case *types.Basic:
		return t.Name()
	}

	return "?"
}
