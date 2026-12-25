package handler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"slices"

	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/route/pathvalue"
	"github.com/mpyw/laravel-go-lint/internal/route/table"
	"github.com/mpyw/laravel-go-lint/internal/variable"
)

const request = "*" + laravel + "/web.Request"

// requests reports whether a parameter of type t holds a request.
func requests(t types.Type) bool {
	name := types.TypeString(types.Unalias(t), nil)

	return name == request || name == laravel+"/model.Request"
}

// reader returns what a function of this package, or of one that it imports, reads.
func (r *reading) reader(fn *types.Func) Reader {
	name := fn.FullName()
	if found, ok := r.found[name]; ok {
		return found
	}
	decl := r.declared[fn]
	if decl == nil {
		return r.imported[name]
	}
	// A function that calls itself reads nothing more there.
	r.found[name] = Reader{}
	reader := Reader{}
	if decl.Body != nil {
		reader = r.function(decl.Type, decl.Body)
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
	r.found[name] = reader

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
func (r *reading) function(fn *ast.FuncType, body *ast.BlockStmt) (reader Reader) {
	v := r.request(fn, body)
	if v == nil {
		return reader
	}
	w := &walk{reading: r, request: v}
	w.block(body.List, true)
	optional := map[string]bool{}
	reader.Certain = true
	for _, s := range w.sources {
		reader.Certain = reader.Certain && s.certain
		if r.optional(body, s.call) {
			reader.Certain = false
			for _, read := range s.reads {
				optional[read.Name] = true
			}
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
func (r *reading) request(fn *ast.FuncType, body *ast.BlockStmt) *types.Var {
	for _, field := range fn.Params.List {
		if len(field.Names) == 0 || !requests(r.pass.TypesInfo.TypeOf(field.Type)) {
			continue
		}
		v := r.pass.TypesInfo.Defs[field.Names[0]].(*types.Var)
		if variable.Changed(r.pass.TypesInfo, body, v) {
			return nil
		}

		return v
	}

	return nil
}

// A walk finds the sources of a function.
type walk struct {
	*reading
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

// node walks n. What is in a branch, a loop, or a literal isn't certain.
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
		case *ast.FuncLit:
			w.node(n.Body, false)
		case *ast.BinaryExpr:
			w.some(certain, n.X)
			w.some(certain && n.Op != token.LAND && n.Op != token.LOR, n.Y)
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
		if value := w.present(branch.Cond, token.NEQ); value != nil && (isError(w.pass.TypesInfo.TypeOf(value)) || types.TypeString(w.pass.TypesInfo.TypeOf(value), nil) == "*"+laravel+"/web.Response") {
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
func (r *reading) present(cond ast.Expr, op token.Token) ast.Expr {
	compared, ok := ast.Unparen(cond).(*ast.BinaryExpr)
	if !ok || compared.Op != op || !r.pass.TypesInfo.Types[compared.Y].IsNil() {
		return nil
	}

	return compared.X
}

func isError(t types.Type) bool { return types.Identical(t, types.Universe.Lookup("error").Type()) }

// refused are the errors for which a body leaves.
func (r *reading) refused(body *ast.BlockStmt) map[types.Object]bool {
	refused := map[types.Object]bool{}
	ast.Inspect(body, func(n ast.Node) bool {
		branch, ok := n.(*ast.IfStmt)
		if !ok || !slices.ContainsFunc(branch.Body.List, leaving) {
			return true
		}
		if id, ok := r.present(branch.Cond, token.NEQ).(*ast.Ident); ok && isError(r.pass.TypesInfo.TypeOf(id)) {
			refused[r.pass.TypesInfo.ObjectOf(id)] = true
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
			found := Read{Name: read.Name, Func: read.Func, Place: w.place(call)}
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
	reader := w.reader(fn.Origin())
	if !reader.Certain || len(reader.Reads) == 0 {
		return
	}
	reads := slices.Clone(reader.Reads)
	for i := range reads {
		reads[i].Below = true
	}
	w.sources = append(w.sources, source{call, reads, certain})
}

// optional reports whether a function goes on when what a call reads is empty: it compares
// a value from it with "" or 0, or goes on after its error.
func (r *reading) optional(body *ast.BlockStmt, call *ast.CallExpr) bool {
	info := r.pass.TypesInfo
	from := map[types.Object]bool{}
	refused := r.refused(body)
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
			err := r.present(n, token.EQL)
			found = found || nothing(n.Y) && mentions(n.X) || nothing(n.X) && mentions(n.Y) || err != nil && isError(info.TypeOf(err)) && mentions(err)
		case *ast.IfStmt:
			err := r.present(n.Cond, token.NEQ)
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
