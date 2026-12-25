// Package reads finds the parameters that a function reads of the request that it is given,
// itself or in a function that it calls, in this package or in one that it imports. It leaves
// out a parameter that the function can do without.
package reads

import (
	"cmp"
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"maps"
	"path/filepath"
	"slices"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/route/pathvalue"
	"github.com/mpyw/laravel-go-lint/internal/route/table"
	"github.com/mpyw/laravel-go-lint/internal/variable"
)

const laravel = "go.laravel.com"

// Request is the type of a handler's request.
const Request = "*" + laravel + "/web.Request"

// A Reader is a function that reads parameters of the request that it is given.
type Reader struct {
	Name string
	// Words are how a report names it, and Package is the name of its package.
	Words, Package string
	Literal        bool
	Reads          []Read
}

// A Read is a read of the parameter Name.
type Read struct {
	Name string
	// Func is the name of the function that reads it, such as FromRoute.
	Func string
	// Inferred is whether FromRoute gets the name from its model.
	Inferred bool
	// Place is where the read is, on any machine.
	Place string
	// Model is the name that FromRoute infers from the model, and ByID whether it finds
	// one by its ID.
	Model string
	ByID  bool
	// Carried is whether each call of the function makes the read, and gives its error to
	// the caller. Any other function may serve routes with and without the parameter.
	Carried bool
	// Below is whether the read is in a function that the handler calls.
	Below bool
}

// A Finder finds the readers of a package.
type Finder struct {
	pass *analysis.Pass
	// imported has the readers of the packages that it imports, by their names.
	imported map[string]Reader
	declared map[*types.Func]*ast.FuncDecl
	// named are the declared functions by their names.
	named map[string]*types.Func
	found map[string]Reader
}

// New returns a Finder for the functions that the package declares outside its tests.
func New(pass *analysis.Pass, imported []Reader) *Finder {
	f := &Finder{pass: pass, imported: map[string]Reader{}, declared: map[*types.Func]*ast.FuncDecl{}, named: map[string]*types.Func{}, found: map[string]Reader{}}
	for _, reader := range imported {
		f.imported[reader.Name] = reader
	}
	for _, file := range pass.Files {
		if pathvalue.InTest(pass, file) {
			continue
		}
		for _, decl := range file.Decls {
			if decl, ok := decl.(*ast.FuncDecl); ok {
				fn := pass.TypesInfo.Defs[decl.Name].(*types.Func)
				f.declared[fn], f.named[fn.FullName()] = decl, fn
			}
		}
	}

	return f
}

// Handler adds what a literal that is a handler reads, under a name.
func (f *Finder) Handler(literal *ast.FuncLit, name string) {
	reader := f.function(literal.Type, literal.Body)
	reader.Name, reader.Words, reader.Literal = name, "the handler", true
	f.found[name] = reader
}

// All returns the functions of the package that read a parameter, and the handlers that were
// added.
func (f *Finder) All() (readers []Reader) {
	// Of two functions that call each other, the first in this order has what both read.
	for _, name := range slices.Sorted(maps.Keys(f.named)) {
		f.reader(f.named[name])
	}
	for _, reader := range f.found {
		if len(reader.Reads) > 0 {
			readers = append(readers, reader)
		}
	}
	slices.SortFunc(readers, func(a, b Reader) int { return cmp.Compare(a.Name, b.Name) })

	return readers
}

// Place is where n is, on any machine.
func Place(pass *analysis.Pass, n ast.Node) string {
	at := pass.Fset.Position(n.Pos())

	return fmt.Sprintf("%s/%s:%d", pass.Pkg.Path(), filepath.Base(at.Filename), at.Line)
}

// requests reports whether a parameter of type t holds a request.
func requests(t types.Type) bool {
	name := types.TypeString(types.Unalias(t), nil)

	return name == Request || name == laravel+"/model.Request"
}

// reader returns what a function of this package, or of one that it imports, reads.
func (f *Finder) reader(fn *types.Func) Reader {
	name := fn.FullName()
	if found, ok := f.found[name]; ok {
		return found
	}
	decl := f.declared[fn]
	if decl == nil {
		return f.imported[name]
	}
	// A function that calls itself reads nothing more there.
	f.found[name] = Reader{}
	reader := Reader{}
	if decl.Body != nil {
		reader = f.function(decl.Type, decl.Body)
	}
	reader.Name, reader.Package = name, fn.Pkg().Name()
	reader.Words = fn.Pkg().Name() + "." + fn.Name()
	if recv := fn.Signature().Recv(); recv != nil {
		t := types.Unalias(recv.Type())
		if p, ok := t.(*types.Pointer); ok {
			t = types.Unalias(p.Elem())
		}
		reader.Words = "the " + fn.Name() + " method of " + fn.Pkg().Name() + "." + t.(*types.Named).Obj().Name()
	}
	f.found[name] = reader

	return reader
}

// A source is a call that reads parameters. It is certain when each call of the function
// around it makes it.
type source struct {
	call    *ast.CallExpr
	reads   []Read
	certain bool
}

// function reads the body of a function. It leaves out a parameter that the function can do
// without, as one that only some routes have.
func (f *Finder) function(fn *ast.FuncType, body *ast.BlockStmt) (reader Reader) {
	v := f.request(fn, body)
	if v == nil {
		return reader
	}
	w := &walk{Finder: f, request: v}
	w.block(body.List, true)
	optional := map[string]bool{}
	for i, s := range w.sources {
		plain := s.reads[0].Func == "PathValue"
		needed, carried := f.fails(body, s.call)
		if plain {
			needed, carried = !f.optional(body, s.call), false
		}
		for j := range s.reads {
			w.sources[i].reads[j].Carried = carried && s.certain
			optional[s.reads[j].Name] = optional[s.reads[j].Name] || !needed
		}
	}
	for _, s := range w.sources {
		for _, read := range s.reads {
			if !optional[read.Name] {
				reader.Reads = append(reader.Reads, read)
			}
		}
	}

	return reader
}

// request is the parameter that holds a function's request, or nil when it has no name, or
// may be changed.
func (f *Finder) request(fn *ast.FuncType, body *ast.BlockStmt) *types.Var {
	for _, field := range fn.Params.List {
		if len(field.Names) == 0 || !requests(f.pass.TypesInfo.TypeOf(field.Type)) {
			continue
		}
		v := f.pass.TypesInfo.Defs[field.Names[0]].(*types.Var)
		if variable.Changed(f.pass.TypesInfo, body, v) {
			return nil
		}

		return v
	}

	return nil
}

// A walk finds the sources of a function.
type walk struct {
	*Finder
	request *types.Var
	sources []source
}

// block walks statements. After one that may leave the function, none is certain, but for
// one that leaves it for an error, or for a response that refuses the request.
func (w *walk) block(list []ast.Stmt, certain bool) {
	for _, stmt := range list {
		w.node(stmt, certain)
		certain = certain && !w.leaves(stmt)
	}
}

// node walks n. What is in a branch or a loop isn't certain. In a literal, or in the right side
// of an operator, no error is carried.
func (w *walk) node(n ast.Node, certain bool) {
	ast.Inspect(n, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.BlockStmt:
			w.block(n.List, certain)
		case *ast.IfStmt:
			w.some(certain, n.Init, n.Cond)
			w.some(false, n.Body, n.Else)
		case *ast.ForStmt:
			w.some(certain, n.Init, n.Cond)
			w.some(false, n.Post, n.Body)
		case *ast.RangeStmt:
			w.some(certain, n.X)
			w.some(false, n.Body)
		case *ast.CaseClause:
			for _, e := range n.List {
				w.node(e, false)
			}
			w.block(n.Body, false)
		case *ast.CommClause:
			w.some(false, n.Comm)
			w.block(n.Body, false)
		case *ast.CallExpr:
			w.call(n, certain)

			return true
		default:
			return true
		}

		return false
	})
}

// some walks the nodes that are there.
func (w *walk) some(certain bool, nodes ...ast.Node) {
	for _, n := range nodes {
		if n != nil {
			w.node(n, certain)
		}
	}
}

// leaves reports whether a statement may leave the function, other than for an error or a
// response.
func (w *walk) leaves(stmt ast.Stmt) bool {
	if branch, ok := stmt.(*ast.IfStmt); ok && branch.Else == nil {
		if value := w.present(branch.Cond, token.NEQ); value != nil && fault(w.pass.TypesInfo.TypeOf(value)) {
			return false
		}
	}
	found := false
	ast.Inspect(stmt, func(n ast.Node) bool {
		switch n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.ReturnStmt, *ast.BranchStmt:
			found = true
		}

		return true
	})

	return found
}

// present is what cond compares with nil, or nil for any other condition.
func (f *Finder) present(cond ast.Expr, op token.Token) ast.Expr {
	compared, ok := ast.Unparen(cond).(*ast.BinaryExpr)
	if !ok || compared.Op != op || !f.pass.TypesInfo.Types[compared.Y].IsNil() {
		return nil
	}

	return compared.X
}

func isError(t types.Type) bool { return types.Identical(t, types.Universe.Lookup("error").Type()) }

// refused are the errors for which a body leaves.
func (f *Finder) refused(body *ast.BlockStmt) map[types.Object]bool {
	refused := map[types.Object]bool{}
	ast.Inspect(body, func(n ast.Node) bool {
		branch, ok := n.(*ast.IfStmt)
		if !ok || !slices.ContainsFunc(branch.Body.List, leaving) {
			return true
		}
		if id, ok := f.present(branch.Cond, token.NEQ).(*ast.Ident); ok && isError(f.pass.TypesInfo.TypeOf(id)) {
			refused[f.pass.TypesInfo.ObjectOf(id)] = true
		}

		return true
	})

	return refused
}

// call adds what a call reads: a parameter, or what the function that is given the request
// reads.
func (w *walk) call(call *ast.CallExpr, certain bool) {
	info := w.pass.TypesInfo
	is := func(e ast.Expr) bool {
		id, ok := ast.Unparen(e).(*ast.Ident)

		return ok && info.Uses[id] == w.request
	}
	if read, ok := pathvalue.Of(info, call); ok {
		if is(read.From) {
			found := Read{Name: read.Name, Func: read.Func, Inferred: read.Inferred, Place: Place(w.pass, call)}
			if read.Func == "FromRoute" {
				model := pathvalue.Model(info, call)
				key, _, _ := types.LookupFieldOrMethod(model, true, nil, "RouteKeyName")
				found.Model, found.ByID = pathvalue.ParameterOf(model), key == nil
			}
			w.sources = append(w.sources, source{call, []Read{found}, certain})
		}

		return
	}
	fn := typeutil.StaticCallee(info, call)
	if fn == nil {
		return
	}
	params := slices.Collect(fn.Origin().Signature().Params().Variables())
	at := slices.IndexFunc(params, func(v *types.Var) bool { return requests(v.Type()) })
	if at < 0 || len(call.Args) != len(params) || !is(call.Args[at]) {
		return
	}
	reads := slices.DeleteFunc(slices.Clone(w.reader(fn.Origin()).Reads), func(r Read) bool { return !r.Carried })
	for i := range reads {
		reads[i].Below = true
	}
	if len(reads) > 0 {
		w.sources = append(w.sources, source{call, reads, certain})
	}
}

// fails reports whether a function fails when a call that reads parameters gives an error, or
// a response that refuses the request: it returns what the call gives, or leaves right after
// it. Any other use of the error may be that of a function that can do without the
// parameter, as that of errors.As is. What it returns is carried when a caller gets the
// error, or a response, and not only what another function makes of it.
func (f *Finder) fails(body *ast.BlockStmt, call *ast.CallExpr) (fails, carried bool) {
	info := f.pass.TypesInfo
	is := func(e ast.Expr) bool { return ast.Unparen(e) == call }
	ast.Inspect(body, func(n ast.Node) bool {
		var list []ast.Stmt
		switch n := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.BlockStmt:
			list = n.List
		case *ast.CaseClause:
			list = n.Body
		case *ast.IfStmt:
			// The error of if v, err := call; err != nil.
			if err := given(info, n.Init, is); err != nil && refuses(info, n, err) {
				fails, carried = true, true
			}
		}
		for i, stmt := range list {
			if result, ok := stmt.(*ast.ReturnStmt); ok && len(result.Results) == 1 {
				outer, ok := ast.Unparen(result.Results[0]).(*ast.CallExpr)
				carried = carried || is(result.Results[0])
				fails = fails || carried || ok && slices.ContainsFunc(outer.Args, is)
			}
			err := given(info, stmt, is)
			if err == nil || i+1 == len(list) {
				continue
			}
			switch next := list[i+1].(type) {
			case *ast.IfStmt:
				if next.Init == nil && refuses(info, next, err) {
					fails, carried = true, true
				}
			case *ast.ReturnStmt:
				if len(next.Results) == 0 {
					continue
				}
				last := ast.Unparen(next.Results[len(next.Results)-1])
				outer, ok := last.(*ast.CallExpr)
				carried = named(info, last) == err
				fails = carried || ok && slices.ContainsFunc(outer.Args, func(e ast.Expr) bool { return named(info, e) == err })
			}
		}

		return true
	})

	return fails, carried
}

// named is the variable that e names, or nil.
func named(info *types.Info, e ast.Expr) types.Object {
	id, ok := ast.Unparen(e).(*ast.Ident)
	if !ok {
		return nil
	}

	return info.ObjectOf(id)
}

// given is the variable that a statement sets to the error, or the response, which is the last
// result of the call that is tells, or nil.
func given(info *types.Info, stmt ast.Stmt, is func(e ast.Expr) bool) types.Object {
	assign, ok := stmt.(*ast.AssignStmt)
	if !ok || len(assign.Rhs) != 1 || !is(assign.Rhs[0]) {
		return nil
	}
	v := named(info, assign.Lhs[len(assign.Lhs)-1])
	if v == nil || !fault(v.Type()) {
		return nil
	}

	return v
}

// fault reports whether a value of type t, when it isn't nil, says that a function failed: an
// error, or a response in place of the handler's.
func fault(t types.Type) bool {
	return types.Implements(t, types.Universe.Lookup("error").Type().Underlying().(*types.Interface)) || types.TypeString(t, nil) == "*"+laravel+"/web.Response"
}

// refuses reports whether a statement leaves with an error, or a response, whenever err isn't
// nil, and does nothing else.
func refuses(info *types.Info, branch *ast.IfStmt, err types.Object) bool {
	var absent func(e ast.Expr) bool
	absent = func(e ast.Expr) bool {
		compared, ok := ast.Unparen(e).(*ast.BinaryExpr)

		return ok && (compared.Op == token.LOR && (absent(compared.X) || absent(compared.Y)) ||
			compared.Op == token.NEQ && named(info, compared.X) == err && info.Types[compared.Y].IsNil())
	}
	if !absent(branch.Cond) || len(branch.Body.List) == 0 {
		return false
	}
	last, ok := branch.Body.List[len(branch.Body.List)-1].(*ast.ReturnStmt)
	if !ok || len(last.Results) == 0 {
		return false
	}
	for _, stmt := range branch.Body.List[:len(branch.Body.List)-1] {
		if _, ok := stmt.(*ast.ExprStmt); !ok {
			return false
		}
	}

	return fault(info.TypeOf(last.Results[len(last.Results)-1]))
}

// optional reports whether a function goes on when the text that a call of PathValue reads is
// empty: it compares a value from it with "" or 0, or goes on after the error of one.
func (f *Finder) optional(body *ast.BlockStmt, call *ast.CallExpr) bool {
	info := f.pass.TypesInfo
	from := map[types.Object]bool{}
	refused := f.refused(body)
	mentions := func(n ast.Node) bool {
		found := false
		ast.Inspect(n, func(n ast.Node) bool {
			id, ok := n.(*ast.Ident)
			found = found || n == call || ok && from[info.Uses[id]]

			return !found
		})

		return found
	}
	hold := func(names, values []ast.Expr) {
		for i, value := range values {
			if !mentions(value) {
				continue
			}
			// When the function leaves for the error, the other values are of a read
			// that found something.
			last, ok := ast.Unparen(names[len(names)-1]).(*ast.Ident)
			fails := ok && refused[info.ObjectOf(last)]
			for j, e := range names {
				if id, ok := ast.Unparen(e).(*ast.Ident); ok && id.Name != "_" && (len(values) == 1 || i == j) && (!fails || id == last) {
					from[info.ObjectOf(id)] = true
				}
			}
		}
	}
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.AssignStmt:
			hold(n.Lhs, n.Rhs)
		case *ast.ValueSpec:
			var names []ast.Expr
			for _, id := range n.Names {
				names = append(names, id)
			}
			hold(names, n.Values)
		}

		return true
	})
	nothing := func(e ast.Expr) bool {
		value := info.Types[e].Value

		return value != nil && (value.ExactString() == `""` || constant.Compare(constant.ToFloat(value), token.EQL, constant.MakeFloat64(0)))
	}
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.BinaryExpr:
			err := f.present(n, token.EQL)
			found = found || nothing(n.Y) && mentions(n.X) || nothing(n.X) && mentions(n.Y) || err != nil && isError(info.TypeOf(err)) && mentions(err)
		case *ast.IfStmt:
			err := f.present(n.Cond, token.NEQ)
			found = found || err != nil && isError(info.TypeOf(err)) && mentions(err) && !slices.ContainsFunc(n.Body.List, leaving)
		case *ast.CaseClause:
			// The value of the switch is most often the read.
			found = found || slices.ContainsFunc(n.List, nothing)
		case *ast.CallExpr:
			fn := table.Function(info, n.Fun)
			found = found || fn != nil && fn.FullName() == "cmp.Or" && slices.ContainsFunc(n.Args, func(e ast.Expr) bool { return mentions(e) })
		}

		return !found
	})

	return found
}

// leaving reports whether a statement goes on elsewhere, as the last one of a block may.
func leaving(stmt ast.Stmt) bool {
	switch stmt.(type) {
	case *ast.ReturnStmt, *ast.BranchStmt:
		return true
	}

	return false
}
