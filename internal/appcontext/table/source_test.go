//declscope:namespace table
package table

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"maps"
	"slices"
	"strings"

	"golang.org/x/tools/go/packages"
	"golang.org/x/tools/go/types/typeutil"
)

// A source is the framework's source, read as far as it takes to tell what a
// function does with a context that has nothing of the framework's in it. It
// runs none of it: it walks the statements in order, keeps what it knows of
// each variable, and follows each call that is given something it knows.
type source struct {
	decls map[*types.Func]*ast.FuncDecl
	infos map[*types.Package]*types.Info
	// active are the functions being walked, so that a recursive one ends.
	active map[*types.Func]bool
}

func newSource(pkgs []*packages.Package) *source {
	s := &source{map[*types.Func]*ast.FuncDecl{}, map[*types.Package]*types.Info{}, map[*types.Func]bool{}}
	for _, pkg := range pkgs {
		s.infos[pkg.Types] = pkg.TypesInfo
		for _, f := range pkg.Syntax {
			for _, decl := range f.Decls {
				if fd, ok := decl.(*ast.FuncDecl); ok && fd.Body != nil {
					s.decls[pkg.TypesInfo.Defs[fd.Name].(*types.Func)] = fd
				}
			}
		}
	}

	return s
}

// A kind is what the source knows of a value.
type kind int

const (
	unknown kind = iota
	null         // nil
	yes          // true
	no           // false
	text         // a string that is known
	bare         // a context without any value of the framework's
	derived      // one that the framework added a value to, but no application
	built        // a struct, or a pointer to one, made on the way
)

// A value is what the source knows of a value: its kind, the text of a string,
// and the fields of a struct. A field that isn't there is zero.
type value struct {
	kind   kind
	text   string
	fields map[string]value
}

// A result is what a way through the code ends with: a panic, by its words, or
// the values that the function returns. One that hasn't ended goes on.
type result struct {
	panics  string
	returns []value
	ended   bool
}

// A walk is one call of a function: what is known of its variables, and the
// panics that may come on the way but needn't.
type walk struct {
	s     *source
	info  *types.Info
	vars  map[types.Object]value
	maybe map[string]bool
	// left says that the function may have returned already, so that what
	// comes after only may happen.
	left bool
	// loose are the variables that other code may change at any time: a
	// function literal assigns them, or something has their address.
	loose map[types.Object]bool
}

// call walks fn, given a receiver and arguments. It returns the values that fn
// returns, or the words of the panic that every way through fn ends with. The
// panics that only some ways end with are added to maybe.
func (s *source) call(fn *types.Func, recv value, args []value, maybe map[string]bool) result {
	fn = fn.Origin()
	fd := s.decls[fn]
	if fd == nil || s.active[fn] {
		return result{}
	}
	s.active[fn] = true
	defer delete(s.active, fn)
	w := &walk{s: s, info: s.infos[fn.Pkg()], vars: map[types.Object]value{}, maybe: maybe, loose: map[types.Object]bool{}}
	if recovers(fd.Body) {
		return result{}
	}
	w.loosen(fd.Body)
	sig := fn.Signature()
	if sig.Recv() != nil {
		w.know(sig.Recv(), recv)
	}
	for i := range min(sig.Params().Len(), len(args)) {
		if !sig.Variadic() || i < sig.Params().Len()-1 {
			w.know(sig.Params().At(i), args[i])
		}
	}

	r := w.block(fd.Body.List)
	if !w.left {
		return r
	}
	if ofContext(r.panics) {
		maybe[r.panics] = true
	}

	return result{}
}

// loosen fills loose from a function's body.
func (w *walk) loosen(body ast.Node) {
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			for _, v := range w.assigned(n.Body) {
				w.loose[v] = true
			}
		case *ast.UnaryExpr:
			if id, ok := ast.Unparen(n.X).(*ast.Ident); ok && n.Op == token.AND {
				w.loose[w.info.ObjectOf(id)] = true
			}
		}

		return true
	})
}

// assigned are the variables that code assigns, or a part of which it assigns.
func (w *walk) assigned(code ast.Node) (vars []types.Object) {
	add := func(e ast.Expr) {
		if v := w.variable(e); v != nil {
			vars = append(vars, v)
		}
	}
	ast.Inspect(code, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.AssignStmt:
			for _, e := range n.Lhs {
				add(e)
			}
		case *ast.RangeStmt:
			add(n.Key)
			add(n.Value)
		case *ast.IncDecStmt:
			add(n.X)
		}

		return true
	})

	return vars
}

// variable is the one that e is, or is a part of, or nil.
func (w *walk) variable(e ast.Expr) types.Object {
	for {
		switch x := e.(type) {
		case *ast.Ident:
			return w.info.ObjectOf(x)
		case *ast.ParenExpr:
			e = x.X
		case *ast.SelectorExpr:
			e = x.X
		case *ast.IndexExpr:
			e = x.X
		case *ast.StarExpr:
			e = x.X
		default:
			return nil
		}
	}
}

// forget drops what is known of every struct made on the way, once code may have
// changed one of them. Two variables may point to the same.
func (w *walk) forget() {
	maps.DeleteFunc(w.vars, func(_ types.Object, v value) bool { return v.kind == built })
}

// know notes what v is.
func (w *walk) know(v types.Object, is value) {
	if w.loose[v] {
		is = value{}
	}
	w.vars[v] = is
}

func recovers(body ast.Node) bool {
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok {
			id, ok := call.Fun.(*ast.Ident)
			found = found || ok && id.Name == "recover"
		}

		return !found
	})

	return found
}

func (w *walk) block(stmts []ast.Stmt) result {
	for _, stmt := range stmts {
		if r := w.stmt(stmt); r.ended {
			return r
		}
	}

	return result{}
}

var over = result{ended: true}

func (w *walk) stmt(stmt ast.Stmt) result {
	switch stmt := stmt.(type) {
	case *ast.BlockStmt:
		return w.block(stmt.List)
	case *ast.ExprStmt:
		_, r := w.expr(stmt.X)
		return r
	case *ast.AssignStmt:
		return w.assign(stmt.Lhs, stmt.Rhs)
	case *ast.DeclStmt:
		for _, spec := range stmt.Decl.(*ast.GenDecl).Specs {
			vs, ok := spec.(*ast.ValueSpec)
			if !ok {
				continue
			}
			lhs := make([]ast.Expr, len(vs.Names))
			for i, id := range vs.Names {
				lhs[i] = id
				w.set(id, zero(w.info.TypeOf(id)))
			}
			if len(vs.Values) > 0 {
				if r := w.assign(lhs, vs.Values); r.ended {
					return r
				}
			}
		}
		return result{}
	case *ast.ReturnStmt:
		values, r := w.exprs(stmt.Results)
		if r.ended {
			return r
		}
		return result{returns: values, ended: true}
	case *ast.IfStmt:
		return w.branch(stmt)
	case *ast.DeferStmt:
		// A panic doesn't leave a function that defers one which recovers.
		if fn := typeutil.StaticCallee(w.info, stmt.Call); fn != nil && w.s.decls[fn.Origin()] != nil && recovers(w.s.decls[fn.Origin()].Body) {
			w.left = true
		}
		return result{}
	case *ast.GoStmt, *ast.EmptyStmt, *ast.IncDecStmt, *ast.SendStmt:
		return result{}
	case *ast.LabeledStmt:
		return w.stmt(stmt.Stmt)
	case *ast.BranchStmt:
		return over
	case *ast.RangeStmt:
		if _, r := w.expr(stmt.X); r.ended {
			return r
		}
	case *ast.ForStmt:
		if r := w.first(stmt.Init, stmt.Cond); r.ended {
			return r
		}
	case *ast.SwitchStmt:
		if r := w.first(stmt.Init, stmt.Tag); r.ended {
			return r
		}
	case *ast.TypeSwitchStmt:
		if r := w.first(stmt.Init, nil); r.ended {
			return r
		}
		if r := w.stmt(stmt.Assign); r.ended {
			return r
		}
	}

	return w.parts(stmt)
}

// first walks what a loop or a switch always runs before its parts.
func (w *walk) first(init ast.Stmt, e ast.Expr) result {
	if init != nil {
		if r := w.stmt(init); r.ended || e == nil {
			return r
		}
	}
	if e == nil {
		return result{}
	}
	_, r := w.expr(e)

	return r
}

// branch walks an if statement: the one way that is taken, when that is known,
// or both.
func (w *walk) branch(stmt *ast.IfStmt) result {
	if stmt.Init != nil {
		if r := w.stmt(stmt.Init); r.ended {
			return r
		}
	}
	cond, r := w.expr(stmt.Cond)
	if r.ended {
		return r
	}
	var otherwise []ast.Stmt
	if stmt.Else != nil {
		otherwise = []ast.Stmt{stmt.Else}
	}
	switch cond.kind {
	case yes:
		return w.block(stmt.Body.List)
	case no:
		return w.block(otherwise)
	}

	return w.either(stmt.Body.List, otherwise)
}

// either walks several ways that the code may take. A panic for another mistake
// isn't a way out: it comes first only until that mistake is fixed.
func (w *walk) either(ways ...[]ast.Stmt) result {
	before := w.vars
	var after []map[types.Object]value
	words := map[string]bool{}
	for _, way := range ways {
		w.vars = maps.Clone(before)
		r := w.block(way)
		switch {
		case r.panics != "" && !ofContext(r.panics):
		case r.panics != "":
			words[r.panics] = true
		case r.ended:
			w.left = true
		default:
			after = append(after, w.vars)
		}
	}
	if len(after) == 0 && len(words) == 1 {
		return result{panics: slices.Collect(maps.Keys(words))[0], ended: true}
	}
	maps.Copy(w.maybe, words)
	w.vars = map[types.Object]value{}
	if len(after) == 0 {
		return over
	}
	for v, known := range after[0] {
		if !slices.ContainsFunc(after, func(vars map[types.Object]value) bool { return !same(vars[v], known) }) {
			w.vars[v] = known
		}
	}

	return result{}
}

func same(a, b value) bool {
	return a.kind == b.kind && a.text == b.text && maps.EqualFunc(a.fields, b.fields, same)
}

// ofContext reports whether a panic says that ctx lacks something.
func ofContext(words string) bool {
	return strings.Contains(words, "context") || strings.Contains(words, "ctx")
}

// parts walks a loop, a switch, or a select, which may run any part of its body,
// or none, and in a loop more than once. So nothing is known of what it assigns.
func (w *walk) parts(stmt ast.Stmt) result {
	for _, v := range w.assigned(stmt) {
		delete(w.vars, v)
	}
	ways := [][]ast.Stmt{nil}
	ast.Inspect(stmt, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.ForStmt:
			ways = append(ways, n.Body.List)
			return false
		case *ast.RangeStmt:
			ways = append(ways, n.Body.List)
			return false
		case *ast.CaseClause:
			ways = append(ways, n.Body)
			return false
		case *ast.CommClause:
			ways = append(ways, n.Body)
			return false
		}

		return true
	})

	return w.either(ways...)
}

func (w *walk) assign(lhs, rhs []ast.Expr) result {
	values, r := w.exprs(rhs)
	if r.ended {
		return r
	}
	for i, e := range lhs {
		var v value
		if i < len(values) {
			v = values[i]
		}
		w.set(e, v)
	}

	return result{}
}

// set notes what is assigned to e. An assignment to a part of a variable, such
// as a field, leaves the variable unknown.
func (w *walk) set(e ast.Expr, is value) {
	v := w.variable(e)
	if v == nil {
		return
	}
	if _, whole := ast.Unparen(e).(*ast.Ident); !whole {
		w.forget()
		is = value{}
	}
	w.know(v, is)
}

// exprs evaluates each of several expressions, or the one that gives several
// values.
func (w *walk) exprs(exprs []ast.Expr) ([]value, result) {
	if len(exprs) == 1 {
		switch e := ast.Unparen(exprs[0]).(type) {
		case *ast.CallExpr:
			values, r := w.callExpr(e)
			if len(values) == 0 {
				values = []value{{}}
			}
			return values, r
		case *ast.TypeAssertExpr:
			v, r := w.expr(e.X)
			switch v.kind {
			case null:
				// One that fails gives the zero value. A type switch has no type.
				if e.Type == nil {
					return []value{{}}, r
				}
				return []value{zero(w.info.TypeOf(e.Type)), {kind: no}}, r
			case bare, derived:
				return []value{v}, r
			}
			return []value{{}}, r
		}
	}
	var out []value
	for _, e := range exprs {
		v, r := w.expr(e)
		if r.ended {
			return nil, r
		}
		out = append(out, v)
	}

	return out, result{}
}

func (w *walk) expr(e ast.Expr) (value, result) {
	if tv := w.info.Types[e]; tv.Value != nil {
		switch tv.Value.Kind() {
		case constant.String:
			return value{kind: text, text: constant.StringVal(tv.Value)}, result{}
		case constant.Bool:
			return truth(constant.BoolVal(tv.Value)), result{}
		}
		return value{}, result{}
	} else if tv.IsNil() {
		return value{kind: null}, result{}
	}
	switch e := e.(type) {
	case *ast.ParenExpr:
		return w.expr(e.X)
	case *ast.Ident:
		return w.vars[w.info.ObjectOf(e)], result{}
	case *ast.CallExpr:
		values, r := w.callExpr(e)
		if len(values) == 0 {
			return value{}, r
		}
		return values[0], r
	case *ast.SelectorExpr:
		return w.field(e)
	case *ast.StarExpr:
		return w.expr(e.X)
	case *ast.UnaryExpr:
		v, r := w.expr(e.X)
		switch {
		case e.Op == token.NOT && (v.kind == yes || v.kind == no):
			return truth(v.kind == no), r
		case e.Op == token.AND && v.kind == built:
			return v, r
		}
		return value{}, r
	case *ast.BinaryExpr:
		return w.binary(e)
	case *ast.CompositeLit:
		return w.composite(e)
	case *ast.TypeAssertExpr, *ast.IndexExpr, *ast.SliceExpr, *ast.KeyValueExpr:
		// Each may hold calls. What it gives isn't known.
		var r result
		ast.Inspect(e, func(n ast.Node) bool {
			if call, ok := n.(*ast.CallExpr); ok && !r.ended {
				_, r = w.callExpr(call)
				return false
			}
			_, lit := n.(*ast.FuncLit)
			return !lit
		})
		return value{}, r
	}

	return value{}, result{}
}

func truth(b bool) value {
	if b {
		return value{kind: yes}
	}

	return value{kind: no}
}

func (w *walk) field(e *ast.SelectorExpr) (value, result) {
	sel := w.info.Selections[e]
	if sel == nil {
		return value{}, result{}
	}
	v, r := w.expr(e.X)
	if v.kind != built || sel.Kind() != types.FieldVal || len(sel.Index()) != 1 {
		return value{}, r
	}
	if f, ok := v.fields[e.Sel.Name]; ok {
		return f, r
	}

	return zero(sel.Type()), r
}

func zero(t types.Type) value {
	if _, ok := t.(*types.TypeParam); ok {
		return value{}
	}
	switch t := t.Underlying().(type) {
	case *types.Pointer, *types.Interface, *types.Signature, *types.Map, *types.Slice, *types.Chan:
		return value{kind: null}
	case *types.Struct:
		return value{kind: built}
	case *types.Basic:
		switch {
		case t.Info()&types.IsBoolean != 0:
			return value{kind: no}
		case t.Info()&types.IsString != 0:
			return value{kind: text}
		}
	}

	return value{}
}

func (w *walk) composite(e *ast.CompositeLit) (value, result) {
	t, isStruct := w.info.TypeOf(e).Underlying().(*types.Struct)
	v := value{kind: built, fields: map[string]value{}}
	for i, elt := range e.Elts {
		name := ""
		if kv, ok := elt.(*ast.KeyValueExpr); ok {
			if id, ok := kv.Key.(*ast.Ident); ok {
				name = id.Name
			}
			elt = kv.Value
		} else if isStruct {
			name = t.Field(i).Name()
		}
		f, r := w.expr(elt)
		if r.ended {
			return value{}, r
		}
		v.fields[name] = f
	}
	if !isStruct {
		return value{}, result{}
	}

	return v, result{}
}

func (w *walk) binary(e *ast.BinaryExpr) (value, result) {
	x, r := w.expr(e.X)
	if r.ended {
		return value{}, r
	}
	if e.Op == token.LAND && x.kind == no || e.Op == token.LOR && x.kind == yes {
		return x, result{}
	}
	if (e.Op == token.LAND || e.Op == token.LOR) && x.kind == unknown {
		// The other side may not run, so a panic of it only may come.
		_, r := w.expr(e.Y)
		if r.panics != "" {
			w.maybe[r.panics] = true
		}
		return value{}, result{}
	}
	y, r := w.expr(e.Y)
	if r.ended {
		return value{}, r
	}
	switch e.Op {
	case token.LAND, token.LOR:
		return y, result{}
	case token.ADD:
		if x.kind == text && y.kind == text {
			return value{kind: text, text: x.text + y.text}, result{}
		}
	case token.EQL, token.NEQ:
		if x.kind == null {
			x, y = y, x
		}
		if y.kind == null && x.kind != unknown {
			return truth((x.kind == null) == (e.Op == token.EQL)), result{}
		}
	}

	return value{}, result{}
}

func (w *walk) callExpr(e *ast.CallExpr) ([]value, result) {
	var recv value
	fun := ast.Unparen(e.Fun)
	switch ix := fun.(type) {
	case *ast.IndexExpr:
		fun = ix.X
	case *ast.IndexListExpr:
		fun = ix.X
	}
	if sel, ok := fun.(*ast.SelectorExpr); ok && w.info.Selections[sel] != nil {
		v, r := w.expr(sel.X)
		if r.ended {
			return nil, r
		}
		recv = v
	}
	args, r := w.exprs(e.Args)
	if r.ended {
		return nil, r
	}
	// The call may change what it is given, whether its source is known or not.
	if recv.kind == built || slices.ContainsFunc(args, func(v value) bool { return v.kind == built }) {
		defer w.forget()
	}
	if tv := w.info.Types[e.Fun]; tv.IsType() {
		return args, result{}
	} else if tv.IsBuiltin() {
		return w.builtin(e, args)
	}
	fn, _ := typeutil.Callee(w.info, e).(*types.Func)
	if fn == nil {
		return nil, result{}
	}
	if recv.kind == bare || recv.kind == derived {
		return []value{w.lookup(fn, recv, e)}, result{}
	}
	if fn.Pkg() != nil && fn.Pkg().Path() == "context" && len(args) > 0 && (args[0].kind == bare || args[0].kind == derived) {
		// Only WithValue adds a value.
		if fn.Name() == "WithValue" {
			return []value{{kind: derived}}, result{}
		}
		return args[:1], result{}
	}
	knows := func(v value) bool { return v.kind == bare || v.kind == derived || v.kind == built || v.kind == text }
	if !knows(recv) && !slices.ContainsFunc(args, knows) && len(args) > 0 {
		return nil, result{}
	}
	got := w.s.call(fn, recv, args, w.maybe)
	if got.panics != "" {
		return nil, got
	}

	return got.returns, result{}
}

// lookup is what a method of a context without the application gives. No
// context but internal/scope's has a value of its keys for one, and a bare one
// has no value of any key of the framework's.
func (w *walk) lookup(fn *types.Func, ctx value, e *ast.CallExpr) value {
	if fn.Name() != "Value" {
		return value{}
	}
	if ctx.kind == bare {
		return value{kind: null}
	}
	if key := types.TypeString(w.info.TypeOf(e.Args[0]), nil); key == "go.laravel.com/internal/scope.key" || key == "go.laravel.com/internal/scope.unitKey" {
		return value{kind: null}
	}

	return value{}
}

func (w *walk) builtin(e *ast.CallExpr, args []value) ([]value, result) {
	switch types.ExprString(e.Fun) {
	case "new":
		if _, ok := w.info.TypeOf(e.Args[0]).Underlying().(*types.Struct); ok {
			return []value{{kind: built}}, result{}
		}
	case "panic":
		words := args[0].text
		if args[0].kind != text {
			// ofContext reads what the words are made of instead.
			words = "a panic with " + types.ExprString(e.Args[0])
		}
		return nil, result{panics: words, ended: true}
	}

	return nil, result{}
}
