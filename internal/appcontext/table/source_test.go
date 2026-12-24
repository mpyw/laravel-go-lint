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
	// kept are the values of the fields that stored names.
	kept map[*types.Var]value
	// active are the functions being walked, so that a recursive one ends.
	active map[*types.Func]bool
}

func newSource(pkgs []*packages.Package) *source {
	s := &source{map[*types.Func]*ast.FuncDecl{}, map[*types.Package]*types.Info{}, map[*types.Var]value{}, map[*types.Func]bool{}}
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
	// function literal assigns them, or something has their address. slack are
	// the fields of which that is true.
	loose map[types.Object]bool
	slack map[string]bool
	// spoiled are the fields of structs that the walk may have changed, which
	// its caller may hold too. all says that it may be any.
	spoiled map[string]bool
	all     bool
	// gave are the values of each return.
	gave [][]value
}

// call walks fn, given a receiver and arguments. It returns the values that fn
// returns, or the words of the panic that every way through fn ends with. The
// panics that only some ways end with are added to maybe.
func (s *source) call(fn *types.Func, recv value, args []value, maybe map[string]bool) result {
	r, _ := s.walked(fn, recv, args, maybe)

	return r
}

// walked is call, and the walk of fn, which is nil when nothing is known of what
// fn does.
func (s *source) walked(fn *types.Func, recv value, args []value, maybe map[string]bool) (result, *walk) {
	fn = fn.Origin()
	fd := s.decls[fn]
	if fd == nil || s.active[fn] {
		return result{}, nil
	}
	s.active[fn] = true
	defer delete(s.active, fn)
	w := &walk{s: s, info: s.infos[fn.Pkg()], vars: map[types.Object]value{}, maybe: maybe, loose: map[types.Object]bool{}, slack: map[string]bool{}, spoiled: map[string]bool{}}
	if recovers(fd.Body) {
		return result{}, nil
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
	if r.panics != "" && !w.left {
		return r, w
	}
	if ofContext(r.panics) {
		maybe[r.panics] = true
	}

	return result{returns: w.agreed()}, w
}

// agreed is what is known of the values that the function returns, whichever
// return it comes to.
func (w *walk) agreed() []value {
	if len(w.gave) == 0 {
		return nil
	}
	out := slices.Clone(w.gave[0])
	for _, values := range w.gave[1:] {
		if len(values) != len(out) {
			return nil
		}
		for i, v := range values {
			out[i] = meet(out[i], v)
		}
	}

	return out
}

// loosen fills loose and slack from a function's body. A struct whose address is
// only returned is no other code's until then.
func (w *walk) loosen(body ast.Node) {
	returned := map[ast.Expr]bool{}
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			for _, e := range assigned(n.Body) {
				w.slacken(e)
			}
		case *ast.ReturnStmt:
			for _, e := range n.Results {
				returned[e] = true
			}
		case *ast.UnaryExpr:
			if n.Op == token.AND && !returned[n] {
				w.slacken(n.X)
			}
		}

		return true
	})
	for name := range w.slack {
		w.spoil(name)
	}
}

func (w *walk) slacken(e ast.Expr) {
	if id, ok := ast.Unparen(e).(*ast.Ident); ok {
		w.loose[w.info.ObjectOf(id)] = true
	}
	for _, name := range selected(e) {
		w.slack[name] = true
	}
}

// assigned are the expressions that code assigns.
func assigned(code ast.Node) (all []ast.Expr) {
	ast.Inspect(code, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.AssignStmt:
			all = append(all, n.Lhs...)
		case *ast.RangeStmt:
			all = append(all, n.Key, n.Value)
		case *ast.IncDecStmt:
			all = append(all, n.X)
		}

		return true
	})

	return all
}

// selected are the names of the fields on the way to e, the last first.
func selected(e ast.Expr) (names []string) {
	for {
		switch x := e.(type) {
		case *ast.ParenExpr:
			e = x.X
		case *ast.SelectorExpr:
			names = append(names, x.Sel.Name)
			e = x.X
		case *ast.IndexExpr:
			e = x.X
		case *ast.StarExpr:
			e = x.X
		default:
			return names
		}
	}
}

// forget drops what is known of every struct made on the way, once code may have
// changed any of them.
func (w *walk) forget() {
	w.all = true
	maps.DeleteFunc(w.vars, func(_ types.Object, v value) bool { return v.reaches() })
}

// spoil drops what is known of a field in every struct, once code may have
// changed it in one. Two variables may point to the same.
func (w *walk) spoil(name string) {
	w.spoiled[name] = true
	for v, is := range w.vars {
		w.vars[v] = is.without(name)
	}
}

// know notes what v is.
func (w *walk) know(v types.Object, is value) {
	if w.loose[v] {
		is = value{}
	}
	for name := range w.slack {
		is = is.without(name)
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
		r := w.assign(stmt.Lhs, stmt.Rhs)
		if stmt.Tok != token.ASSIGN && stmt.Tok != token.DEFINE {
			// It is made of what the variable was, as n += 1 is.
			w.set(stmt.Lhs[0], value{})
		}
		return r
	case *ast.IncDecStmt:
		w.set(stmt.X, value{})
		return result{}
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
		w.gave = append(w.gave, values)
		return over
	case *ast.IfStmt:
		return w.branch(stmt)
	case *ast.DeferStmt:
		// A panic doesn't leave a function that defers one which recovers.
		if fn := typeutil.StaticCallee(w.info, stmt.Call); fn != nil && w.s.decls[fn.Origin()] != nil && recovers(w.s.decls[fn.Origin()].Body) {
			w.left = true
		}
		// It runs after the return, which may give what it changes.
		w.forget()
		return result{}
	case *ast.GoStmt, *ast.EmptyStmt, *ast.SendStmt:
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
		if stmt.Tag == nil && !branches(stmt) {
			return w.choice(stmt.Body.List)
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

	r = w.either(stmt.Body.List, otherwise)
	if v := w.refused(stmt); v != nil && !r.ended {
		w.know(v, value{kind: positive})
	}

	return r
}

func branches(code ast.Node) bool {
	found := false
	ast.Inspect(code, func(n ast.Node) bool {
		_, ok := n.(*ast.BranchStmt)
		found = found || ok

		return !found
	})

	return found
}

// choice walks the clauses of a switch on nothing: those that may be the first
// whose condition is true.
func (w *walk) choice(clauses []ast.Stmt) result {
	var ways [][]ast.Stmt
	var otherwise []ast.Stmt
	for _, clause := range clauses {
		clause := clause.(*ast.CaseClause)
		if clause.List == nil {
			otherwise = clause.Body
			continue
		}
		cond := value{kind: no}
		for _, e := range clause.List {
			v, r := w.expr(e)
			if r.ended {
				return r
			}
			if cond.kind == no || v.kind == yes {
				cond = v
			}
		}
		if cond.kind != no {
			ways = append(ways, clause.Body)
		}
		if cond.kind == yes {
			return w.either(ways...)
		}
	}

	return w.either(append(ways, otherwise)...)
}

// refused is the variable that a statement of the form if x <= 0 { panic(...) }
// leaves only when it is positive, or nil.
func (w *walk) refused(stmt *ast.IfStmt) types.Object {
	cond, ok := stmt.Cond.(*ast.BinaryExpr)
	if !ok || cond.Op != token.LEQ || types.ExprString(cond.Y) != "0" || len(stmt.Body.List) != 1 {
		return nil
	}
	x, ok := cond.X.(*ast.Ident)
	if !ok {
		return nil
	}
	e, ok := stmt.Body.List[0].(*ast.ExprStmt)
	if !ok {
		return nil
	}
	if call, ok := e.X.(*ast.CallExpr); !ok || types.ExprString(call.Fun) != "panic" {
		return nil
	}

	return w.info.ObjectOf(x)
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
		for _, vars := range after[1:] {
			known = meet(known, vars[v])
		}
		w.vars[v] = known
	}

	return result{}
}

// ofContext reports whether a panic says that ctx lacks something.
func ofContext(words string) bool {
	return strings.Contains(words, "context") || strings.Contains(words, "ctx")
}

// parts walks a loop, a switch, or a select, which may run any part of its body,
// or none, and in a loop more than once. So nothing is known of what it assigns.
func (w *walk) parts(stmt ast.Stmt) result {
	for _, e := range assigned(stmt) {
		w.set(e, value{})
	}
	// A loop without a condition runs at least once.
	if loop, ok := stmt.(*ast.ForStmt); ok && loop.Cond == nil {
		return w.either(loop.Body.List)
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

	// What a call changes in one round is so in the next.
	spoiled, all := len(w.spoiled), w.all
	before := w.vars
	r := w.either(ways...)
	if len(w.spoiled) == spoiled && w.all == all {
		return r
	}
	w.vars = maps.Clone(before)
	for name := range w.spoiled {
		w.spoil(name)
	}
	if w.all {
		w.forget()
	}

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

// set notes what is assigned to e: a variable, or a field, whose struct another
// variable may point to unless it is the variable's own.
func (w *walk) set(e ast.Expr, is value) {
	switch e := e.(type) {
	case nil:
		return
	case *ast.Ident:
		if v := w.info.ObjectOf(e); v != nil {
			w.know(v, is)
		}
		return
	case *ast.SelectorExpr:
		id, ok := e.X.(*ast.Ident)
		if !ok || w.info.Selections[e] == nil {
			break
		}
		v := w.info.ObjectOf(id)
		if _, own := v.Type().Underlying().(*types.Struct); !own {
			w.spoil(e.Sel.Name)
		}
		known := w.vars[v]
		if known.kind != built {
			break
		}
		if len(w.info.Selections[e].Index()) == 1 {
			w.know(v, known.with(e.Sel.Name, is))
		} else {
			w.spoil(e.Sel.Name)
		}
		return
	}
	names := selected(e)
	for _, name := range names {
		w.spoil(name)
	}
	if id, ok := base(e).(*ast.Ident); ok && len(names) == 0 {
		delete(w.vars, w.info.ObjectOf(id))
	}
	// A struct that is copied isn't the one that other code holds.
	_, copied := w.info.TypeOf(e).Underlying().(*types.Struct)
	if _, whole := e.(*ast.StarExpr); whole || is.reaches() && !copied {
		w.forget()
	}
}

// base is what e is a part of.
func base(e ast.Expr) ast.Expr {
	for {
		switch x := e.(type) {
		case *ast.ParenExpr:
			e = x.X
		case *ast.SelectorExpr:
			e = x.X
		case *ast.IndexExpr:
			e = x.X
		case *ast.StarExpr:
			e = x.X
		default:
			return e
		}
	}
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
		case constant.Int:
			return value{kind: number, text: tv.Value.ExactString()}, result{}
		}
		return value{}, result{}
	} else if tv.IsNil() {
		return value{kind: null}, result{}
	}
	switch e := e.(type) {
	case *ast.ParenExpr:
		return w.expr(e.X)
	case *ast.Ident:
		if fn, ok := w.info.Uses[e].(*types.Func); ok {
			return value{kind: function, fn: fn}, result{}
		}
		return w.vars[w.info.ObjectOf(e)], result{}
	case *ast.FuncLit:
		holds := false
		ast.Inspect(e, func(n ast.Node) bool {
			id, ok := n.(*ast.Ident)
			holds = holds || ok && w.vars[w.info.Uses[id]].reaches()
			return !holds
		})
		return value{kind: closure, lit: e, in: w, holds: holds}, result{}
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
		if ix, ok := e.(*ast.IndexExpr); ok && w.info.Types[ix.Index].IsType() {
			return w.expr(ix.X)
		}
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

func (w *walk) field(e *ast.SelectorExpr) (value, result) {
	sel := w.info.Selections[e]
	if sel == nil {
		if fn, ok := w.info.Uses[e.Sel].(*types.Func); ok {
			return value{kind: function, fn: fn}, result{}
		}
		return value{}, result{}
	}
	v, r := w.expr(e.X)
	switch sel.Kind() {
	case types.MethodVal:
		return value{kind: function, fn: sel.Obj().(*types.Func), recv: &v}, r
	case types.MethodExpr:
		return value{}, r
	}
	if len(sel.Index()) != 1 {
		return value{}, r
	}
	if v.kind == built {
		return v.field(e.Sel.Name), r
	}

	return w.s.keeps(sel.Obj().(*types.Var).Origin()), r
}

func (w *walk) composite(e *ast.CompositeLit) (value, result) {
	t, isStruct := w.info.TypeOf(e).Underlying().(*types.Struct)
	v := value{kind: built, typ: w.info.TypeOf(e), fields: map[string]value{}}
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
	}

	return compared(e.Op.String(), x, y), result{}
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
	if sel, ok := fun.(*ast.SelectorExpr); ok && w.info.Selections[sel] != nil && w.info.Selections[sel].Kind() == types.MethodVal {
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
	if tv := w.info.Types[e.Fun]; tv.IsType() {
		return args, result{}
	} else if tv.IsBuiltin() {
		return w.builtin(e, args)
	}
	fn, _ := typeutil.Callee(w.info, e).(*types.Func)
	if fn == nil {
		// A variable or a field may hold a function that is known.
		held, r := w.expr(fun)
		if r.ended {
			return nil, r
		}
		if fn = held.fn; held.recv != nil {
			recv = *held.recv
		}
	}
	if fn == nil {
		if slices.ContainsFunc(args, value.reaches) {
			w.forget()
		}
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
	if fn.FullName() == "crypto/rand.Text" {
		return []value{{kind: some}}, result{}
	}
	if fn.Pkg() != nil && fn.Pkg().Path() == "slices" && slices.Contains([]string{"Clip", "Clone", "Concat"}, fn.Name()) {
		// Each gives nil for nothing but nil.
		if !slices.ContainsFunc(args, func(v value) bool { return v.kind != null }) {
			return []value{{kind: null}}, result{}
		}
		return nil, result{}
	}
	// A call that is given nothing known may still make a struct.
	if recv.kind == unknown && !slices.ContainsFunc(args, func(v value) bool { return v.kind != unknown }) && len(args) > 0 && !makes(fn) {
		return nil, result{}
	}
	got, in := w.s.walked(fn, recv, args, w.maybe)
	switch {
	case in == nil && (recv.reaches() || slices.ContainsFunc(args, value.reaches)), in != nil && in.all:
		w.forget()
	case in != nil:
		for name := range in.spoiled {
			w.spoil(name)
		}
	}
	if got.panics != "" {
		return nil, got
	}

	return got.returns, result{}
}

// makes reports whether fn gives one exported struct of the framework.
func makes(fn *types.Func) bool {
	results := fn.Signature().Results()

	return results.Len() == 1 && nameOf(results.At(0).Type()) != nil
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
			return []value{{kind: built, typ: w.info.TypeOf(e.Args[0])}}, result{}
		}
	case "len":
		if args[0].kind == null {
			return []value{{kind: number, text: "0"}}, result{}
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
