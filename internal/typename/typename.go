// Package typename compares a type with the one that a name spells, for any area. The
// name is as in a message of the framework, with the path of the package, such as
// *go.laravel.com/web.Request.
//
// A program may give a type another name, as type Request = web.Request does. types.TypeString
// prints that name, also behind a pointer, where types.Unalias doesn't reach it. So a check
// that compares what it prints takes a *Request for another type than a *web.Request. The
// functions here follow every alias, and TestNoTypeIsComparedAsText holds the analyzers to
// them.
package typename

import (
	"go/types"
	"strings"
)

// Is reports whether t is the type that name spells: a type with a name, or a basic one,
// behind any number of * and []. An interface without methods is any. The name has no type
// arguments, and t may have any. Is makes no text, so it may be asked of each expression.
func Is(t types.Type, name string) bool {
	switch t := types.Unalias(t).(type) {
	case *types.Named:
		of := t.Obj()
		if of.Pkg() == nil {
			return of.Name() == name
		}
		path, found := strings.CutSuffix(name, of.Name())

		return found && len(path) == len(of.Pkg().Path())+1 && strings.HasPrefix(path, of.Pkg().Path()) && path[len(path)-1] == '.'
	case *types.Pointer:
		elem, found := strings.CutPrefix(name, "*")

		return found && Is(t.Elem(), elem)
	case *types.Slice:
		elem, found := strings.CutPrefix(name, "[]")

		return found && Is(t.Elem(), elem)
	case *types.Basic:
		return t.Name() == name
	case *types.Interface:
		return t.Empty() && name == "any"
	}

	return false
}

// Of spells t as Is reads it, without type arguments. A type that Is doesn't know, such as a
// map, is "?".
func Of(t types.Type) string {
	switch t := types.Unalias(t).(type) {
	case *types.Named:
		if t.Obj().Pkg() == nil {
			return t.Obj().Name()
		}

		return t.Obj().Pkg().Path() + "." + t.Obj().Name()
	case *types.Pointer:
		return "*" + Of(t.Elem())
	case *types.Slice:
		return "[]" + Of(t.Elem())
	case *types.Basic:
		return t.Name()
	case *types.Interface:
		if t.Empty() {
			return "any"
		}
	}

	return "?"
}
