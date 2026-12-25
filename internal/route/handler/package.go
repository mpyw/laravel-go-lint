package handler

import (
	"cmp"
	"fmt"
	"go/ast"
	"go/types"
	"path/filepath"
	"slices"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/route/pathvalue"
	"github.com/mpyw/laravel-go-lint/internal/route/registration"
	"github.com/mpyw/laravel-go-lint/internal/route/table"
)

// A reading reads one package.
type reading struct {
	pass *analysis.Pass
	// imported has the readers of the packages that it imports.
	imported map[string]Reader
	declared map[*types.Func]*ast.FuncDecl
	// slots has the slot of each parameter of a function.
	slots map[*types.Var]string
	// known are the names of functions where their use is known.
	known map[*ast.Ident]bool
	found map[string]Reader
}

// read returns what the package says, and where its Given and then its Passed are.
func (r *reading) read() (p Package, places []ast.Expr) {
	p.Path = r.pass.Pkg.Path()
	in := r.pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	give := func(e ast.Expr, path string, unknown bool) {
		if name := r.name(e); name != "" {
			r.know(e)
			p.Given = append(p.Given, Mount{To: slot(name, 0), Path: path, Unknown: unknown})
			places = append(places, e)
		}
	}
	in.Preorder([]ast.Node{(*ast.FuncDecl)(nil), (*ast.FuncLit)(nil), (*ast.CompositeLit)(nil), (*ast.CallExpr)(nil)}, func(n ast.Node) {
		if pathvalue.InTest(r.pass, n) {
			return
		}
		switch n := n.(type) {
		case *ast.FuncDecl:
			fn := r.pass.TypesInfo.Defs[n.Name].(*types.Func)
			r.declared[fn] = n
			r.parameters(n.Type, fn.FullName())
		case *ast.FuncLit:
			r.parameters(n.Type, r.name(n))
		case *ast.CompositeLit:
			if types.TypeString(types.Unalias(r.pass.TypesInfo.TypeOf(n)), nil) == laravel+".Routes" {
				r.routes(n, give)
			}
		case *ast.CallExpr:
			fn := typeutil.StaticCallee(r.pass.TypesInfo, n)
			if fn == nil || len(n.Args) != 1 {
				return
			}
			switch fn.FullName() {
			case registrar + "Web", registrar + "Bare":
				give(n.Args[0], "", false)
			case registrar + "API":
				// The application sets the prefix.
				give(n.Args[0], "", true)
			}
		}
	})
	places = append(places, r.registered(&p)...)
	in.Preorder([]ast.Node{(*ast.Ident)(nil)}, func(n ast.Node) {
		id := n.(*ast.Ident)
		if fn, ok := r.pass.TypesInfo.Uses[id].(*types.Func); ok && !r.known[id] && !pathvalue.InTest(r.pass, id) && (handles(fn) || routes(fn)) {
			p.Loose = append(p.Loose, fn.Origin().FullName())
		}
	})
	slices.Sort(p.Loose)
	p.Loose = slices.Compact(p.Loose)
	for fn := range r.declared {
		r.reader(fn)
	}
	for _, reader := range r.found {
		if len(reader.Reads) > 0 {
			p.Readers = append(p.Readers, reader)
		}
	}
	slices.SortFunc(p.Readers, func(a, b Reader) int { return cmp.Compare(a.Name, b.Name) })

	return p, places
}

// An application gives its router to the functions that a laravel.Routes holds, and to those
// that a package gives to the methods of its *laravel.Registrar.
const registrar = "(*go.laravel.com.Registrar)."

// routes reads a laravel.Routes. The routes of API have a prefix (router.go:29-35).
func (r *reading) routes(literal *ast.CompositeLit, give func(e ast.Expr, path string, unknown bool)) {
	fields := map[string]ast.Expr{}
	for _, e := range literal.Elts {
		if pair, ok := e.(*ast.KeyValueExpr); ok {
			fields[pair.Key.(*ast.Ident).Name] = pair.Value
		}
	}
	for _, name := range []string{"Web", "Bare"} {
		if e := fields[name]; e != nil {
			give(e, "", false)
		}
	}
	if e := fields["API"]; e != nil {
		prefix, ok := "", true
		if e := fields["APIPrefix"]; e != nil {
			prefix, ok = registration.Text(r.pass.TypesInfo, e)
		}
		give(e, cmp.Or(prefix, "/api"), !ok)
	}
}

// registered reads the routes of the package, and the functions that it gives a router, and
// returns where it names those.
func (r *reading) registered(p *Package) (passed []ast.Expr) {
	all := table.Of(r.pass)
	mount := func(to string, at table.Place) Mount {
		m := Mount{To: to, Domain: at.Domain, Path: at.Path}
		if !at.Whole {
			m.From = r.slots[at.Router]
			m.Unknown = m.From == ""
		}

		return m
	}
	for _, m := range all.Passed {
		if !pathvalue.InTest(r.pass, m.Name) {
			r.know(m.Name)
			p.Passed = append(p.Passed, mount(slot(m.Function.FullName(), m.Index), m.Place))
			passed = append(passed, m.Name)
		}
	}
	for _, s := range all.Served {
		name := r.name(s.Handler)
		if name == "" || pathvalue.InTest(r.pass, s.Handler) {
			continue
		}
		r.know(s.Handler)
		if literal, ok := ast.Unparen(s.Handler).(*ast.FuncLit); ok {
			reader := r.function(literal.Type, literal.Body)
			reader.Name, reader.Words, reader.Literal = name, "the handler", true
			r.found[name] = reader
		}
		p.Routes = append(p.Routes, Route{Mount: mount(name, s.Place), Methods: s.Methods, Package: p.Path, Place: r.place(s.Handler), at: s.Handler})
	}

	return passed
}

// parameters sets the slots of a function's parameters.
func (r *reading) parameters(fn *ast.FuncType, name string) {
	i := 0
	for _, field := range fn.Params.List {
		for _, id := range field.Names {
			r.slots[r.pass.TypesInfo.Defs[id].(*types.Var)] = slot(name, i)
			i++
		}
	}
}

// place is where n is, on any machine.
func (r *reading) place(n ast.Node) string {
	at := r.pass.Fset.Position(n.Pos())

	return fmt.Sprintf("%s/%s:%d", r.pass.Pkg.Path(), filepath.Base(at.Filename), at.Line)
}

// name is the name of the function e, also of a literal, or "" when e isn't one.
func (r *reading) name(e ast.Expr) string {
	if literal, ok := ast.Unparen(e).(*ast.FuncLit); ok {
		return fmt.Sprintf("%s:%d", r.place(literal), r.pass.Fset.Position(literal.Pos()).Column)
	}
	fn := table.Function(r.pass.TypesInfo, e)
	if fn == nil {
		return ""
	}

	return fn.FullName()
}

// know marks the use of the function e as known.
func (r *reading) know(e ast.Expr) {
	if id := table.Named(e); id != nil {
		r.known[id] = true
	}
}

// handles reports whether a function has the shape of a web.Handler.
func handles(fn *types.Func) bool {
	in, out := fn.Signature().Params(), fn.Signature().Results()

	return in.Len() == 1 && out.Len() == 1 && types.TypeString(in.At(0).Type(), nil) == request && types.TypeString(out.At(0).Type(), nil) == "*"+laravel+"/web.Response"
}

// routes reports whether a function takes a router.
func routes(fn *types.Func) bool {
	for v := range fn.Signature().Params().Variables() {
		if types.TypeString(types.Unalias(v.Type()), nil) == "*"+laravel+"/routing.Router" {
			return true
		}
	}

	return false
}
