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
	"fmt"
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

// Whole spells t with its type arguments and all that it is made of, so that two types have
// one text when they are identical, also in two packages. A type that is declared in a
// function has only its name.
func Whole(t types.Type) string {
	switch t := types.Unalias(t).(type) {
	case *types.Named:
		text := Of(t)
		for arg := range t.TypeArgs().Types() {
			text += "," + Whole(arg)
		}

		return "(" + text + ")"
	case *types.Pointer:
		return "*" + Whole(t.Elem())
	case *types.Slice:
		return "[]" + Whole(t.Elem())
	case *types.Array:
		return fmt.Sprintf("[%d]%s", t.Len(), Whole(t.Elem()))
	case *types.Map:
		return "map[" + Whole(t.Key()) + "]" + Whole(t.Elem())
	case *types.Chan:
		return fmt.Sprintf("chan%d(%s)", t.Dir(), Whole(t.Elem()))
	case *types.Signature:
		return fmt.Sprintf("func%s%s%t", Whole(t.Params()), Whole(t.Results()), t.Variadic())
	case *types.Tuple:
		text := ""
		for v := range t.Variables() {
			text += Whole(v.Type()) + ","
		}

		return "(" + text + ")"
	case *types.Struct:
		text := ""
		for i := range t.NumFields() {
			field := t.Field(i)
			text += fmt.Sprintf("%s %t %s %q,", field.Id(), field.Embedded(), Whole(field.Type()), t.Tag(i))
		}

		return "struct{" + text + "}"
	case *types.Interface:
		text := ""
		for method := range t.Methods() {
			text += method.Id() + Whole(method.Type()) + ","
		}

		return "interface{" + text + "}"
	case *types.Basic:
		// byte is another name of uint8, and rune of int32.
		return types.Typ[t.Kind()].Name()
	default:
		return types.TypeString(t, nil)
	}
}

// WithArticle returns name, that of a type as a report writes it, after "a" or "an". A u is
// said as in uint, but for one of un, as in unsafe. No type stands for nil.
func WithArticle(name string) string {
	if name == "<nil>" {
		return "nil"
	}
	if strings.ContainsAny(name[:1], "aeioAEIO") || strings.HasPrefix(name, "un") && !strings.HasPrefix(name, "uni") {
		return "an " + name
	}

	return "a " + name
}

// Function is the full name of fn, as its FullName gives it, when a package of the framework
// declares it, and "" otherwise. FullName builds a text each time, so a check that looks each
// call of a program up among the framework's functions asks Function instead.
func Function(fn *types.Func) string {
	const framework = "go.laravel.com"
	if fn.Pkg() == nil {
		return ""
	}
	if rest, ok := strings.CutPrefix(fn.Pkg().Path(), framework); !ok || rest != "" && rest[0] != '/' {
		return ""
	}

	return fn.FullName()
}
