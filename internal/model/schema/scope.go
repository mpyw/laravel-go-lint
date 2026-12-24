package schema

import (
	"go/ast"
	"go/types"
)

// ScopeModel mirrors the framework's scopeOf: a method of *t called name, from
// a *model.Builder to the same *model.Builder. found reports whether there may
// be such a method, and m is the schema of its Builder's model, or nil when the
// analysis can't read it.
func (r *Reader) ScopeModel(t types.Type, name string) (m *Model, found bool) {
	// reflect's MethodByName finds only exported methods.
	if !ast.IsExported(name) {
		return nil, false
	}
	obj, _, _ := types.LookupFieldOrMethod(types.NewPointer(t), false, nil, name)
	fn, ok := obj.(*types.Func)
	// reflect has no generic methods, so MethodByName doesn't find one.
	if !ok || fn.Signature().TypeParams().Len() > 0 {
		return nil, false
	}
	sig := fn.Signature()
	if sig.Params().Len() != 1 || sig.Results().Len() != 1 || sig.Variadic() {
		return nil, false
	}
	in := sig.Params().At(0).Type()
	if !types.Identical(in, sig.Results().At(0).Type()) {
		return nil, false
	}
	// The parameter may be written as an alias of the pointer.
	p, ok := in.Underlying().(*types.Pointer)
	if !ok {
		return nil, false
	}
	builder, ok := types.Unalias(p.Elem()).(*types.Named)
	if !ok || builder.Obj().Pkg() == nil || builder.Obj().Pkg().Path() != "go.laravel.com/model" || builder.Obj().Name() != "Builder" || builder.TypeArgs().Len() != 1 {
		// A struct that embeds a Builder has its methods too.
		st, ok := p.Elem().Underlying().(*types.Struct)
		return nil, ok && scopeEmbeds(st)
	}

	return r.Read(builder.TypeArgs().At(0)), true
}

func scopeEmbeds(st *types.Struct) bool {
	for f := range st.Fields() {
		if f.Embedded() {
			return true
		}
	}

	return false
}
