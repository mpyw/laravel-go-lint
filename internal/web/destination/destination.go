// Package destination reports the values that a call of web.Request can't bind
// input to, such as a struct in r.BindInto(form), whose pointer it needs. The
// framework panics on one before it reads anything else.
package destination

import (
	"go/ast"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/mpyw/laravel-go-lint/internal/hint"
	"github.com/mpyw/laravel-go-lint/internal/model/schema"
	"github.com/mpyw/laravel-go-lint/internal/validation/entry"
)

const request = "(*go.laravel.com/web.Request)."

// The framework's words, with the type that its %T prints: those of BindInto
// (web/bind.go:53), and of structTarget (web/validate.go:143), which every call
// that validates makes first.
const (
	pointerFormat = "Bind and Validate need a non-nil pointer, not %s"
	structFormat  = "%s needs a non-nil pointer to a struct, not %s"
)

// Run reports each destination that the framework panics on. That of a function
// with a type argument, such as Validate, is a pointer to a new value of it.
func Run(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		g, ok := entry.Of(pass.TypesInfo, n.(*ast.CallExpr))
		if !ok {
			return
		}
		name, ok := strings.CutPrefix(g.Function, request)
		if !ok {
			return
		}
		t, null := pass.TypesInfo.TypeOf(g.Form), false
		if g.Pointer {
			null = isNil(pass.TypesInfo, g.Form)
		} else {
			t = types.NewPointer(t)
		}
		if words := refused(name, t, null); words != "" {
			pass.ReportRangef(g.Form, "%s", hint.Add(words, fix(name, t, g.Pointer, null)))
		}
	})
}

// fix is the hint for a destination of type t, which the method called name needs to be a
// pointer to a struct. given is whether the call gives the destination, and doesn't leave
// it to the method to make it. The words show what to change for a struct without a pointer
// and for a nil.
func fix(name string, t types.Type, given, null bool) string {
	if p, ok := t.Underlying().(*types.Pointer); ok {
		t = p.Elem()
	}
	switch u := t.Underlying().(type) {
	case *types.Struct:
		return ""
	case *types.Pointer:
		if _, ok := u.Elem().Underlying().(*types.Struct); !ok {
			return ""
		}
		if given {
			return schema.TypeWords("give it a *%s that isn't nil, not a pointer to one", u.Elem())
		}

		return schema.TypeWords("write "+name+"[%s], which makes the pointer itself", u.Elem())
	}
	if null || !strings.HasPrefix(name, "Query") {
		return ""
	}

	return "declare a struct with a field for each name in the query"
}

// isNil reports whether e is nil, or a conversion of it, as (*Form)(nil).
func isNil(info *types.Info, e ast.Expr) bool {
	call, ok := ast.Unparen(e).(*ast.CallExpr)
	if ok && info.Types[call.Fun].IsType() {
		e = call.Args[0]
	}

	return info.Types[e].IsNil()
}

// refused gives the words of the panic that the method called name raises on a
// destination of type t, which is nil when null is set. It gives "" when the
// framework takes it, or when that isn't known: t is an interface or a type
// parameter, or the words name a type that isn't known.
func refused(name string, t types.Type, null bool) string {
	binds := strings.HasPrefix(name, "Bind")
	// A type parameter's underlying type is its constraint, an interface.
	switch u := t.Underlying().(type) {
	case *types.Interface:
		return ""
	case *types.Pointer:
		if _, ok := u.Elem().Underlying().(*types.Struct); !null && (ok || binds) {
			return ""
		}
	}
	if binds {
		return schema.TypeWords(pointerFormat, t)
	}
	op := "Validate"
	if strings.HasPrefix(name, "Query") {
		op = "Query"
	}

	return schema.TypeWords(structFormat, op, t)
}
