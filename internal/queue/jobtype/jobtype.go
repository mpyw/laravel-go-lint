// Package jobtype reads the methods of a job's type as go.laravel.com/queue
// does, and those of a workflow's as go.laravel.com/workflow does: with reflect,
// from the method set of the exact type that it is given. A value has no method
// with a pointer receiver there. The assertion of an event or a command to an
// interface with one method reads the same method set, so their checks use this
// package too.
package jobtype

import (
	"fmt"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/mpyw/laravel-go-lint/internal/hint"
)

// Handle and HandleSignature are the name and the Signature of the method that
// makes a type a job (queue/job.go:319). A workflow's Handle has another signature
// (IsWorkflow). Failed and FailedSignature are those of an optional method that both
// may have.
const (
	Handle          = "Handle"
	HandleSignature = "(context.Context) error"
	Failed          = "Failed"
	FailedSignature = "(context.Context, error) error"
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

// Declarer returns the type that declares method: that of its receiver, without the
// pointer. It is another type than the one that has the method when that embeds it.
func Declarer(method *types.Func) types.Type {
	t := types.Unalias(method.Signature().Recv().Type())
	if pointer, ok := t.(*types.Pointer); ok {
		return types.Unalias(pointer.Elem())
	}

	return t
}

// Fix says how to change the method called name of t, or of its pointer: change, whose %s
// is what changes. That is it, or, when t only embeds the type that declares the method,
// that type's method. When the user can't edit that type, or when it is an interface, which
// other types implement, t can declare the method itself, as source. Without a source, or
// when t isn't the user's either, there is no fix, and Fix returns "".
func Fix(pass *analysis.Pass, t types.Type, name, source, it, change string) string {
	if pointer, ok := types.Unalias(t).(*types.Pointer); ok {
		t = pointer.Elem()
	}
	spell := func(t types.Type) string { return types.TypeString(t, (*types.Package).Name) }
	declarer := Declarer(Method(Addressed(t), name))
	switch {
	case sameName(declarer, t) && hint.Editable(pass, t):
	case hint.Editable(pass, declarer) && !types.IsInterface(declarer):
		it = "the " + name + " method of " + spell(declarer)
	case hint.Editable(pass, t) && source != "":
		return "declare " + source + " on " + spell(t)
	default:
		return ""
	}

	return fmt.Sprintf(change, it)
}

// sameName reports whether the declaration of t is that of declarer. A generic type and the
// receiver of its method have type parameters of their own, and aren't identical.
func sameName(declarer, t types.Type) bool {
	named, ok := declarer.(*types.Named)
	other, also := types.Unalias(t).(*types.Named)

	return ok && also && named.Obj() == other.Obj()
}

// Redeclare is the Fix of an optional method called name of t, whose signature isn't the one
// that the framework takes. One that the package calls has a purpose of its own (Called), so
// another name is a fix too.
func Redeclare(pass *analysis.Pass, t types.Type, name, signature string) string {
	source := Source(name, signature)
	change := "declare %s as " + source
	if Called(pass, Method(t, name).Origin()) {
		change = "rename %s, or declare it as " + source
	}

	return Fix(pass, t, name, source, "it", change)
}

// parameters names the parameters of the framework's signatures, as its messages do.
var parameters = strings.NewReplacer(
	"*go.laravel.com/workflow.Run", "run *workflow.Run",
	"*go.laravel.com/queue.Batch", "batch *queue.Batch",
	"context.Context", "ctx context.Context",
	", error)", ", err error)",
	"go.laravel.com/", "",
)

// Source is a method called name as an application declares it, without its receiver.
// The signature is one that the framework takes, as Signature writes it.
func Source(name, signature string) string { return name + parameters.Replace(signature) }

// Or joins two fixes, either of which may be "", for none.
func Or(fix, other string) string {
	if fix == "" || other == "" {
		return fix + other
	}

	return fix + ", or " + other
}

// Because ends a report in our words with its fix, after a colon, or with the cause when
// there is no fix.
func Because(cause, fix string) string {
	if fix == "" {
		return cause
	}

	return cause + ": " + fix
}

// Signature returns the signature of the Method called name, or "" when t has
// none. It writes only the types, each with its package's
// path, as in (context.Context) error, so that two signatures are the same text
// when the framework takes them as the same. A last parameter ...string isn't
// []string there.
func Signature(t types.Type, name string) string {
	method := Method(t, name)
	if method == nil {
		return ""
	}
	sig := method.Signature()
	params := list(sig.Params())
	if sig.Variadic() {
		last := Spell(sig.Params().At(sig.Params().Len() - 1).Type())
		params = strings.TrimSuffix(params, last) + "..." + strings.TrimPrefix(last, "[]")
	}

	return "(" + params + ") " + list(sig.Results())
}

// PointerSignature returns the Signature of a method that a pointer to t has and
// t itself lacks, since its receiver is a pointer, or "" when there is none.
func PointerSignature(t types.Type, name string) string {
	if Signature(t, name) != "" {
		return ""
	}

	return Signature(types.NewPointer(t), name)
}

// Addressed returns a type with every method of t: t itself when it is a pointer, or
// the pointer to it.
func Addressed(t types.Type) types.Type {
	if _, ok := types.Unalias(t).(*types.Pointer); ok {
		return t
	}

	return types.NewPointer(t)
}

// Called reports whether the package uses method itself, or the same method of an
// interface, through which it may call this one. A method that it calls has a purpose of
// its own, whatever the framework does with it. A test that calls it says nothing of
// what it is for.
func Called(pass *analysis.Pass, method *types.Func) bool {
	for id, obj := range pass.TypesInfo.Uses {
		used, ok := obj.(*types.Func)
		if ok && (used.Origin() == method || stands(used, method)) && !strings.HasSuffix(pass.Fset.Position(id.Pos()).Filename, "_test.go") {
			return true
		}
	}

	return false
}

// stands reports whether fn is a method of an interface that a type with method has.
func stands(fn, method *types.Func) bool {
	recv := fn.Signature().Recv()

	return recv != nil && types.IsInterface(recv.Type()) && fn.Name() == method.Name() && types.Identical(fn.Signature(), method.Signature())
}

// IsJob reports whether the framework can run a value of t: whether t has the
// method Handle(ctx context.Context) error.
func IsJob(t types.Type) bool {
	return Signature(t, Handle) == HandleSignature
}

// IsWorkflow reports whether t has the Handle method of a workflow:
// Handle(run *workflow.Run) error, or one that returns a value before the error
// (workflow/workflow.go:239).
func IsWorkflow(t types.Type) bool {
	method := Method(t, Handle)
	if method == nil {
		return false
	}
	sig := method.Signature()
	last := sig.Results().Len() - 1

	return list(sig.Params()) == "*go.laravel.com/workflow.Run" && (last == 0 || last == 1) && Spell(sig.Results().At(last).Type()) == "error"
}

// Text writes t for a report, with the name of its package. A generic type has only
// the names of its type parameters, as in commands.Prune[T].
func Text(t types.Type) string {
	if named, ok := t.(*types.Named); ok && named.TypeArgs() == nil && named.TypeParams().Len() > 0 {
		var args []types.Type
		for param := range named.TypeParams().TypeParams() {
			args = append(args, param)
		}
		// Without validation, it returns no error.
		t, _ = types.Instantiate(nil, named, args, false)
	}

	return types.TypeString(t, (*types.Package).Name)
}

// Name returns the name of t with its package's path, as in
// *example.com/app/jobs.SendMail, or "" for any type but one that a package declares
// outside a function and without type parameters, and a pointer to one.
func Name(t types.Type) string {
	star := ""
	if pointer, ok := types.Unalias(t).(*types.Pointer); ok {
		star, t = "*", pointer.Elem()
	}
	named, ok := types.Unalias(t).(*types.Named)
	if !ok || named.TypeArgs().Len() > 0 || named.Obj().Parent() != named.Obj().Pkg().Scope() {
		return ""
	}

	return star + Spell(named)
}

func list(vars *types.Tuple) string {
	var out []string
	for v := range vars.Variables() {
		out = append(out, Spell(v.Type()))
	}

	return strings.Join(out, ", ")
}

// Spell writes a type that the queue asks for, such as *go.laravel.com/queue.Batch.
// An alias is the type that it stands for, and an interface without methods is any.
// A type of another shape, such as a map, is "?".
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
	case *types.Interface:
		if t.Empty() {
			return "any"
		}
	}

	return "?"
}
