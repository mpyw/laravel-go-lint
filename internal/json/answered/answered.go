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
	"golang.org/x/tools/go/types/typeutil"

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
	for cur := range in.Root().Preorder((*ast.CompositeLit)(nil)) {
		literal(pass, cur)
	}
}

// items reports the items of a stream, seq being the sequence of them. Each is
// encoded by itself.
func items(pass *analysis.Pass, at analysis.Range, seq types.Type) {
	// It is an iter.Seq2, whose first argument is the item's type.
	item(pass, at, types.Unalias(seq).(*types.Named).TypeArgs().At(0))
}

func item(pass *analysis.Pass, at analysis.Range, t types.Type) {
	stored.Report(pass, stored.Value{At: at, Type: t, As: t, Act: "stream of %s"})
}

// literal reports the items of a web.JSONStream, the Data of a web.Event that is sent as it
// is written, and the schemas of a head.Head, which are rendered one by one
// (head/render.go:149, :417).
func literal(pass *analysis.Pass, cur inspector.Cursor) {
	lit := cur.Node().(*ast.CompositeLit)
	t := pass.TypesInfo.TypeOf(lit)
	if pointer, ok := t.Underlying().(*types.Pointer); ok {
		t = pointer.Elem()
	}
	named, ok := types.Unalias(t).(*types.Named)
	if !ok {
		return
	}
	switch {
	case is(named, web, "JSONStream"):
		item(pass, lit, named.TypeArgs().At(0))
	case is(named, web, "Event") && sent(pass, cur):
		data := value(pass, lit, "Data")
		// The framework writes a Partial as the view that it names (web/stream.go:386).
		if data == nil {
			return
		}
		if partial, ok := types.Unalias(pass.TypesInfo.TypeOf(data)).(*types.Named); ok && is(partial, web, "Partial") {
			return
		}
		stored.Given(pass, data, stored.Value{Act: "event with the data %s"})
	case is(named, head, "Head"):
		list, ok := ast.Unparen(value(pass, lit, "Schemas")).(*ast.CompositeLit)
		if !ok {
			return
		}
		for _, element := range list.Elts {
			if entry, ok := element.(*ast.KeyValueExpr); ok {
				element = entry.Value
			}
			stored.Given(pass, element, stored.Value{Act: "render of a head with the schema %s"})
		}
	}
}

// senders are the functions that send each event that they are given, or that their
// argument makes.
var senders = []string{web + ".Events", web + ".StreamEvents"}

// sent reports whether the event at cur is certain to be sent as it is written. It is given
// to the yield or the send of a function that is written in the call of a sender or in a
// web.EventStream, or it is itself in one of the two, also in a slices.Values. Other code
// may take the event, and send another one in its place.
func sent(pass *analysis.Pass, cur inspector.Cursor) bool {
	for {
		cur = cur.Parent()
		switch parent := cur.Node().(type) {
		case *ast.ParenExpr, *ast.UnaryExpr, *ast.KeyValueExpr:
		case *ast.CompositeLit:
			t := pass.TypesInfo.TypeOf(parent)
			if named, ok := types.Unalias(t).(*types.Named); ok && is(named, web, "EventStream") {
				return true
			}
			if _, ok := t.Underlying().(*types.Slice); !ok {
				return false
			}
		case *ast.CallExpr:
			if fn := typeutil.StaticCallee(pass.TypesInfo, parent); fn != nil {
				if slices.Contains(senders, fn.FullName()) {
					return true
				}
				if fn.Origin().FullName() != "slices.Values" {
					return false
				}

				continue
			}
			if cur = maker(pass, cur); !cur.Valid() {
				return false
			}
		default:
			return false
		}
	}
}

// maker returns the function literal whose parameter the call at cur calls, such as yield,
// or no Cursor.
func maker(pass *analysis.Pass, cur inspector.Cursor) inspector.Cursor {
	id, ok := ast.Unparen(cur.Node().(*ast.CallExpr).Fun).(*ast.Ident)
	if !ok {
		return inspector.Cursor{}
	}
	for fn := range cur.Enclosing((*ast.FuncLit)(nil)) {
		for _, field := range fn.Node().(*ast.FuncLit).Type.Params.List {
			for _, name := range field.Names {
				if v := pass.TypesInfo.Defs[name]; v != nil && v == pass.TypesInfo.Uses[id] {
					return fn
				}
			}
		}
	}

	return inspector.Cursor{}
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
