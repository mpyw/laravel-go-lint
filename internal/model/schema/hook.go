package schema

import (
	"fmt"
	"go/token"
	"go/types"
)

// A hook is a method the framework runs around a write, with the
// parameters it takes, each as its package's path and its name, and its
// type as reflect writes it.
type hook struct {
	name   string
	params [][2]string
	want   string
}

// hooks are the framework's CreatingHook, UpdatingHook, and DeletingHook.
var hooks = []hook{
	{"Creating", [][2]string{{"context", "Context"}}, "func(context.Context) error"},
	{"Updating", [][2]string{{"context", "Context"}, {"go.laravel.com/db", "Values"}}, "func(context.Context, db.Values) error"},
	{"Deleting", [][2]string{{"context", "Context"}}, "func(context.Context) error"},
}

// checkHooks mirrors the framework's checkHooks, which panics when a
// pointer to t has a method named as a hook whose type isn't the hook's.
// It returns the hook's name and the framework's message, or "" and "" when
// every hook is right. It reports false when it can't tell the message: the
// framework checks the hooks in a map's order, so with two wrong it panics
// on either.
//
//declscope:shared // read.go checks hooks at the framework's step
func checkHooks(t types.Type) (name, problem string, spelled bool) {
	ptr := types.NewPointer(t)
	methods := types.NewMethodSet(ptr)
	var names, problems []string
	spelled = true
	for _, h := range hooks {
		sel := methods.Lookup(nil, h.name)
		if sel == nil {
			continue
		}
		sig := sel.Obj().(*types.Func).Signature()
		// reflect's MethodByName finds no method with type parameters.
		if sig.TypeParams().Len() > 0 || h.implementedBy(sig) {
			continue
		}
		// reflect gives a method of *t the receiver as its first
		// parameter.
		params := []*types.Var{types.NewParam(token.NoPos, nil, "", ptr)}
		for p := range sig.Params().Variables() {
			params = append(params, p)
		}
		method := types.NewSignatureType(nil, nil, nil, types.NewTuple(params...), sig.Results(), sig.Variadic())
		spelled = spelled && TypeSpellable(t) && TypeSpellable(method)
		names = append(names, h.name)
		problems = append(problems, fmt.Sprintf("%s's %s method is %s, but a hook is %s, so it would never run", TypeString(t), h.name, TypeString(method), h.want))
	}
	if len(problems) == 0 {
		return "", "", true
	}

	return names[0], problems[0], spelled && len(problems) == 1
}

// implementedBy reports whether a method of type sig implements the hook.
func (h hook) implementedBy(sig *types.Signature) bool {
	if sig.Variadic() || sig.Params().Len() != len(h.params) || sig.Results().Len() != 1 {
		return false
	}
	for i, want := range h.params {
		n, ok := types.Unalias(sig.Params().At(i).Type()).(*types.Named)
		if !ok || n.TypeArgs().Len() > 0 || n.Obj().Pkg() == nil || n.Obj().Pkg().Path() != want[0] || n.Obj().Name() != want[1] {
			return false
		}
	}

	return types.Identical(sig.Results().At(0).Type(), types.Universe.Lookup("error").Type())
}
