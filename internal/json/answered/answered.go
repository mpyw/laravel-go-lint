// Package answered reports the values that go.laravel.com/web, go.laravel.com/inertia,
// and go.laravel.com/head write into a response as JSON, and that can't be written.
// Nothing reads them back, so only the encode counts. Each takes the options of models
// whose loaded relationships are null (internal/modelstate/json.go), which change no
// type that can be encoded. Line numbers are those of go.laravel.com v0.5.0.
package answered

import (
	"go/ast"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/mpyw/laravel-go-lint/internal/json/stored"
)

const (
	web     = "go.laravel.com/web"
	inertia = "go.laravel.com/inertia"
	head    = "go.laravel.com/head"
)

var takers = map[string]bool{
	// web/response.go:81, and Created calls it.
	web + ".JSON": true, web + ".Created": true,
	// web/stream.go:97.
	web + ".StreamJSON": true,
	// inertia/page.go:343, which panics.
	inertia + ".Flash": true,
}

// Run reports each value of a response that can't be encoded.
func Run(pass *analysis.Pass) {
	stored.Calls(pass, takers, func(call *ast.CallExpr, name string, args []ast.Expr) {
		switch name {
		case web + ".StreamJSON":
			sig := pass.TypesInfo.TypeOf(call.Fun).(*types.Signature)
			items(pass, call, sig.Params().At(0).Type())
		case inertia + ".Flash":
			stored.Given(pass, args[2], stored.Value{Act: "flash of %s", Fails: "panics"})
		default:
			stored.Given(pass, args[0], stored.Value{Act: "response with %s"})
		}
	})
	if !slices.ContainsFunc(pass.Pkg.Imports(), func(pkg *types.Package) bool { return pkg.Path() == web || pkg.Path() == head }) {
		return
	}
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.CompositeLit)(nil)}, func(n ast.Node) {
		literal(pass, n.(*ast.CompositeLit))
	})
}

// items reports the items of a stream, seq being the sequence of them. Each is
// encoded by itself.
func items(pass *analysis.Pass, at analysis.Range, seq types.Type) {
	named, ok := types.Unalias(seq).(*types.Named)
	if !ok || named.TypeArgs().Len() == 0 {
		return
	}
	item(pass, at, named.TypeArgs().At(0))
}

func item(pass *analysis.Pass, at analysis.Range, t types.Type) {
	stored.Report(pass, stored.Value{At: at, Type: t, As: t, Act: "stream of %s"})
}

// literal reports the items of a web.JSONStream, the Data of a web.Event, and the
// schemas of a list, which a head renders one by one (head/render.go:149, :417).
func literal(pass *analysis.Pass, lit *ast.CompositeLit) {
	t := pass.TypesInfo.TypeOf(lit)
	if pointer, ok := t.Underlying().(*types.Pointer); ok {
		t = pointer.Elem()
	}
	if list, ok := t.Underlying().(*types.Slice); ok {
		if schema, ok := types.Unalias(list.Elem()).(*types.Named); ok && is(schema, head, "Schema") {
			for _, element := range lit.Elts {
				if entry, ok := element.(*ast.KeyValueExpr); ok {
					element = entry.Value
				}
				stored.Given(pass, element, stored.Value{Act: "render of a head with the schema %s"})
			}
		}

		return
	}
	named, ok := types.Unalias(t).(*types.Named)
	if !ok {
		return
	}
	switch {
	case is(named, web, "JSONStream"):
		item(pass, lit, named.TypeArgs().At(0))
	case is(named, web, "Event"):
		data := value(pass, lit, "Data")
		// The framework writes a Partial as the view that it names (web/stream.go:386).
		if data == nil {
			return
		}
		if partial, ok := types.Unalias(pass.TypesInfo.TypeOf(data)).(*types.Named); ok && is(partial, web, "Partial") {
			return
		}
		stored.Given(pass, data, stored.Value{Act: "event with the data %s"})
	}
}

func is(t *types.Named, path, name string) bool {
	pkg := t.Obj().Pkg()

	return pkg != nil && pkg.Path() == path && t.Obj().Name() == name
}

// value is what lit gives the field called name of its struct, or nil.
func value(pass *analysis.Pass, lit *ast.CompositeLit, name string) ast.Expr {
	t := pass.TypesInfo.TypeOf(lit)
	if pointer, ok := t.Underlying().(*types.Pointer); ok {
		t = pointer.Elem()
	}
	s := t.Underlying().(*types.Struct)
	for i, element := range lit.Elts {
		if entry, ok := element.(*ast.KeyValueExpr); ok {
			if entry.Key.(*ast.Ident).Name == name {
				return entry.Value
			}
		} else if s.Field(i).Name() == name {
			return element
		}
	}

	return nil
}
