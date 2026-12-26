// Package upload reports a file that a visitor uploads and that is stored under
// the name that the visitor sends, on a disk that every visitor writes to. The
// framework overwrites what is there (web/upload.go:90-93), so that one upload
// replaces another's. A function that is given the upload has a report only when
// each of its callers is in the package and none may have checked the name. Line numbers are those of go.laravel.com v0.5.0.
package upload

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"
)

const storage = "go.laravel.com/storage"

// storeAs writes an upload at a directory and a name that it is given.
const storeAs = "(*go.laravel.com/web.Upload).StoreAs"

// Run reports each such path, outside tests.
func Run(pass *analysis.Pass) {
	// Nothing below is worth its time in a package that never names StoreAs.
	if !storesAs(pass.TypesInfo) {
		return
	}
	values := starting(pass.TypesInfo, pass.Files)
	forms := pass.ResultOf[Forms].(*forms)
	callers := callersOf(pass, values)
	for _, file := range pass.Files {
		if strings.HasSuffix(pass.Fset.Position(file.Pos()).Filename, "_test.go") {
			continue
		}
		for _, decl := range file.Decls {
			f := callers.read(decl)
			f.forms = forms
			ast.Inspect(decl, func(n ast.Node) bool {
				if call, ok := n.(*ast.CallExpr); ok {
					f.check(pass, callers, decl, call)
				}

				return true
			})
		}
	}
}

// storesAs reports whether the package calls, or keeps, Upload.StoreAs.
func storesAs(info *types.Info) bool {
	for _, used := range info.Uses {
		if fn, ok := used.(*types.Func); ok && fn.Name() == "StoreAs" && fn.FullName() == storeAs {
			return true
		}
	}

	return false
}

// starting are the expressions that variables start with, for those that
// nothing sets again.
func starting(info *types.Info, files []*ast.File) map[*types.Var]ast.Expr {
	values, set := map[*types.Var]ast.Expr{}, map[ast.Expr]bool{}
	start := func(names []*ast.Ident, to []ast.Expr) {
		if len(names) != len(to) {
			return
		}
		for i, id := range names {
			if v, ok := info.Defs[id].(*types.Var); ok {
				values[v] = to[i]
			}
		}
	}
	for _, file := range files {
		ast.Inspect(file, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.AssignStmt:
				for i, e := range n.Lhs {
					if id, ok := e.(*ast.Ident); ok && info.Defs[id] != nil {
						if len(n.Lhs) == len(n.Rhs) {
							start([]*ast.Ident{id}, n.Rhs[i:i+1])
						}

						continue
					}
					set[ast.Unparen(e)] = true
				}
			case *ast.ValueSpec:
				start(n.Names, n.Values)
			case *ast.UnaryExpr:
				if n.Op == token.AND {
					set[ast.Unparen(n.X)] = true
				}
			}

			return true
		})
	}
	for e := range set {
		if id, ok := e.(*ast.Ident); ok {
			if v, ok := info.Uses[id].(*types.Var); ok {
				delete(values, v)
			}
		}
	}

	return values
}

// A function is what one declaration shows of the names of uploads.
type function struct {
	info *types.Info
	// values are those of the package's variables.
	values map[*types.Var]ast.Expr
	// forms are the rules that the package and its imports give uploads.
	forms *forms
	// looked is whether the code looks at what is on a disk, so that it may see
	// to two uploads of one name.
	looked bool
	// checked are the places where the code asks something of an upload's name,
	// or gives an upload to other code that may rename it.
	checked []token.Pos
}

// read looks through a declaration.
func read(info *types.Info, values map[*types.Var]ast.Expr, root ast.Node) *function {
	f := &function{info: info, values: values}
	var stack []ast.Node
	ast.Inspect(root, func(n ast.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]

			return true
		}
		switch n := n.(type) {
		case *ast.CallExpr:
			f.call(n)
		case *ast.SelectorExpr:
			f.method(n)
		}
		if e, ok := n.(ast.Expr); ok && !f.defines(e) && f.named(e, 0) && !f.harmless(e, stack) {
			f.checked = append(f.checked, e.Pos())
		}
		stack = append(stack, n)

		return true
	})

	return f
}

// defines reports whether e is the name of a variable where it gets its value.
func (f *function) defines(e ast.Expr) bool {
	id, ok := e.(*ast.Ident)

	return ok && f.info.Defs[id] != nil
}

// harmless reports whether the name of an upload that is read at e, below the
// nodes of stack, can't end up in a condition that the code here doesn't show:
// it is a part of a path, an argument of a call, which call sees to, a value of
// a new variable, whose reads are seen to in turn, or the result of the
// function. A record that holds it may be stored where a name is unique.
func (f *function) harmless(e ast.Expr, stack []ast.Node) bool {
	// The declaration is below every expression, and ends the walk.
	for i := len(stack) - 1; ; i-- {
		switch parent := stack[i].(type) {
		case *ast.ParenExpr:
		case *ast.BinaryExpr:
			// A name in a longer path is read where the path is.
			return parent.Op == token.ADD && f.named(parent, 0)
		case *ast.CallExpr:
			return true
		case *ast.ReturnStmt:
			// The code here may ask what a function in it returns.
			return !slices.ContainsFunc(stack[:i], func(n ast.Node) bool {
				_, literal := n.(*ast.FuncLit)

				return literal
			})
		case *ast.AssignStmt:
			return parent.Tok == token.DEFINE && len(parent.Lhs) == len(parent.Rhs) && f.follows(parent.Lhs[slices.Index(parent.Rhs, e)])
		case *ast.ValueSpec:
			return len(parent.Names) == len(parent.Values) && f.follows(parent.Names[slices.Index(parent.Values, e)])
		default:
			return false
		}
		e = stack[i].(ast.Expr)
	}
}

// follows reports whether e is a new variable that nothing sets again.
func (f *function) follows(e ast.Expr) bool {
	// A := has only names on its left.
	v, ok := f.info.Defs[e.(*ast.Ident)].(*types.Var)

	return ok && f.values[v] != nil
}

func laravelPackage(path string) bool {
	return path == "go.laravel.com" || strings.HasPrefix(path, "go.laravel.com/")
}

// call notes what a call may do about an upload's name: look for a file, or be
// given the name, or the upload, by a function that may ask something of it. The
// framework's functions may look the name up, in a table or on a disk, but don't
// change an upload. Those that only write text, and StoreAs, ask nothing.
func (f *function) call(call *ast.CallExpr) {
	fn, _ := typeutil.Callee(f.info, call).(*types.Func)
	if fn != nil && fn.Pkg() != nil {
		path := fn.Pkg().Path()
		if path == storage && (fn.Name() == "Exists" || fn.Name() == "Missing") {
			f.looked = true

			return
		}
		switch {
		case fn.FullName() == storeAs || path == "go.laravel.com/log":
			return
		case laravelPackage(path):
			if slices.ContainsFunc(call.Args, func(arg ast.Expr) bool { return f.named(arg, 0) }) {
				f.checked = append(f.checked, call.Pos())
			}

			return
		case path == "log" || path == "log/slog" || path == "fmt" && strings.Contains(fn.Name(), "rint") && !strings.HasPrefix(fn.Name(), "S"):
			return
		}
	}
	// A path that is put together is read where the path is.
	if f.named(call, 0) {
		return
	}
	for _, arg := range call.Args {
		if f.named(arg, 0) || holds(f.info.TypeOf(arg), false) {
			f.checked = append(f.checked, call.Pos())
		}
	}
}

// method notes a method, called or kept as a value, that may change an upload
// that its receiver holds.
func (f *function) method(selector *ast.SelectorExpr) {
	fn, ok := f.info.Uses[selector.Sel].(*types.Func)
	// The method of an error has no package.
	if !ok || fn.Pkg() == nil || fn.Signature().Recv() == nil || laravelPackage(fn.Pkg().Path()) {
		return
	}
	_, pointer := types.Unalias(fn.Signature().Recv().Type()).(*types.Pointer)
	if holds(f.info.TypeOf(selector.X), pointer) {
		f.checked = append(f.checked, selector.Pos())
	}
}

// holds reports whether a function that is given a value of t can change the
// name of an upload through it: the value leads to an upload through a pointer,
// a slice, or a map.
func holds(t types.Type, pointed bool) bool {
	return leads(t, pointed, map[bool]*typeutil.Map{false: {}, true: {}})
}

// leads is holds, but for the types that seen has, by whether they are pointed
// to. A type may lead back to itself, in many ways.
func leads(t types.Type, pointed bool, seen map[bool]*typeutil.Map) bool {
	if isUpload(t) {
		return pointed
	}
	if seen[pointed].Set(t, true) != nil {
		return false
	}
	switch t := t.Underlying().(type) {
	case *types.Pointer:
		return leads(t.Elem(), true, seen)
	case *types.Slice:
		return leads(t.Elem(), true, seen)
	case *types.Map:
		return leads(t.Elem(), pointed, seen)
	case *types.Array:
		return leads(t.Elem(), pointed, seen)
	case *types.Struct:
		for field := range t.Fields() {
			if leads(field.Type(), pointed, seen) {
				return true
			}
		}
	}

	return false
}

// joins reports whether a function puts the parts of a path together.
func joins(fn *types.Func) bool {
	return fn.Name() == "Join" && (fn.Pkg().Path() == "path" || fn.Pkg().Path() == "path/filepath")
}

func (f *function) variable(id *ast.Ident) *types.Var {
	v, _ := f.info.Uses[id].(*types.Var)

	return v
}

// isName reports whether e is the Name of an upload.
func (f *function) isName(e ast.Expr) bool {
	selector, ok := ast.Unparen(e).(*ast.SelectorExpr)
	if !ok {
		return false
	}
	selection := f.info.Selections[selector]
	if selection == nil || selection.Kind() != types.FieldVal || selection.Obj().Name() != "Name" {
		return false
	}
	t := f.info.TypeOf(selector.X)
	if p, ok := types.Unalias(t).Underlying().(*types.Pointer); ok {
		t = p.Elem()
	}

	return isUpload(t)
}

// isUpload reports whether t is the type of an upload. The walk of leads asks it of each
// type, so it doesn't write the type out.
func isUpload(t types.Type) bool {
	named, ok := types.Unalias(t).(*types.Named)

	return ok && named.Obj().Name() == "Upload" && named.Obj().Pkg().Path() == "go.laravel.com/web"
}

// deep is how many variables a name is followed through.
const deep = 10

// named reports whether e is the name of an upload, with nothing but constants
// around it: itself, by +, by path.Join, in a fmt.Sprintf, or in a variable.
func (f *function) named(e ast.Expr, depth int) bool {
	if depth > deep {
		return false
	}
	e = ast.Unparen(e)
	if f.isName(e) {
		return true
	}
	switch e := e.(type) {
	case *ast.Ident:
		v := f.variable(e)

		return v != nil && f.values[v] != nil && f.named(f.values[v], depth+1)
	case *ast.BinaryExpr:
		return e.Op == token.ADD && f.parts(depth, e.X, e.Y)
	case *ast.CallExpr:
		fn, _ := typeutil.Callee(f.info, e).(*types.Func)
		if fn == nil || fn.Pkg() == nil || e.Ellipsis.IsValid() || !joins(fn) && fn.FullName() != "fmt.Sprintf" {
			return false
		}

		return f.parts(depth, e.Args...)
	}

	return false
}

// parts reports whether some of the parts are an upload's name, and the others
// constants.
func (f *function) parts(depth int, parts ...ast.Expr) bool {
	found := false
	for _, part := range parts {
		switch {
		case f.info.Types[part].Value != nil:
		case f.named(part, depth+1):
			found = true
		default:
			return false
		}
	}

	return found
}

// shared reports whether e is a disk that the application has for everyone: one
// that its configuration names.
func (f *function) shared(e ast.Expr, depth int) bool {
	switch e := ast.Unparen(e).(type) {
	case *ast.Ident:
		v := f.variable(e)

		return depth <= deep && v != nil && f.values[v] != nil && f.shared(f.values[v], depth+1)
	case *ast.CallExpr:
		fn, _ := typeutil.Callee(f.info, e).(*types.Func)
		if fn == nil {
			return false
		}
		switch fn.FullName() {
		case storage + ".From":
			return true
		case storage + ".Use":
			return f.info.Types[e.Args[0]].Value != nil
		case "(*" + storage + ".Disk).Disk":
			selector, ok := ast.Unparen(e.Fun).(*ast.SelectorExpr)

			return ok && f.info.Types[e.Args[0]].Value != nil && f.shared(selector.X, depth+1)
		}
	}

	return false
}

// check reports call, in decl, when it stores an upload at an upload's name.
func (f *function) check(pass *analysis.Pass, callers *callers, decl ast.Decl, call *ast.CallExpr) {
	fn, _ := typeutil.Callee(f.info, call).(*types.Func)
	// The arguments may be one call of several results.
	if fn == nil || fn.FullName() != storeAs || f.looked || len(call.Args) != 4 {
		return
	}
	disk, directory, name := call.Args[1], call.Args[2], call.Args[3]
	if !f.named(name, 0) || !f.shared(disk, 0) || f.info.Types[directory].Value == nil {
		return
	}
	if f.asked(call.Pos()) || f.ruled(name) || callers.mayHave(decl, f.upload(name, 0), map[ast.Decl]bool{}) {
		return
	}
	pass.ReportRangef(name, "another upload with the same name overwrites this file, since the visitor chooses the name: call Upload.Store, which makes a random name, and keep the path that it returns")
}

// asked reports whether the code may have checked a name before at.
func (f *function) asked(at token.Pos) bool {
	return f.looked || slices.ContainsFunc(f.checked, func(checked token.Pos) bool { return checked < at })
}

// upload returns the upload whose name e is, as named reads it.
func (f *function) upload(e ast.Expr, depth int) ast.Expr {
	switch e := ast.Unparen(e).(type) {
	case *ast.SelectorExpr:
		return e.X
	case *ast.Ident:
		return f.upload(f.values[f.variable(e)], depth+1)
	case *ast.BinaryExpr:
		if f.named(e.X, depth+1) {
			return f.upload(e.X, depth+1)
		}

		return f.upload(e.Y, depth+1)
	default:
		call := e.(*ast.CallExpr)
		i := slices.IndexFunc(call.Args, func(arg ast.Expr) bool { return f.named(arg, depth+1) })

		return f.upload(call.Args[i], depth+1)
	}
}

// callers are what a package shows of who calls its functions.
type callers struct {
	info   *types.Info
	values map[*types.Var]ast.Expr
	main   bool
	// calls are the calls of each of the package's functions, and used the
	// identifiers that call them. Another use of one is as a value.
	calls map[*types.Func][]site
	used  map[*ast.Ident]bool
	// valued are the functions that may be called where nothing here shows.
	valued map[*types.Func]bool
	// local are the parameters of a function literal that a function keeps in a
	// variable.
	local map[*types.Var]bool
	// ranged is what each variable of a range takes its values of.
	ranged map[*types.Var]ast.Expr
	seen   map[ast.Decl]*function
}

// A site is a call, and the declaration that it is in.
type site struct {
	decl ast.Decl
	call *ast.CallExpr
}

func callersOf(pass *analysis.Pass, values map[*types.Var]ast.Expr) *callers {
	c := &callers{
		info: pass.TypesInfo, values: values, main: pass.Pkg.Name() == "main",
		calls: map[*types.Func][]site{}, used: map[*ast.Ident]bool{}, valued: map[*types.Func]bool{},
		local: map[*types.Var]bool{}, ranged: map[*types.Var]ast.Expr{}, seen: map[ast.Decl]*function{},
	}
	for _, file := range pass.Files {
		for _, decl := range file.Decls {
			c.walk(decl)
		}
	}
	for id, used := range pass.TypesInfo.Uses {
		if fn, ok := used.(*types.Func); ok && !c.used[id] {
			c.valued[fn.Origin()] = true
		}
	}

	return c
}

// walk notes the calls of a declaration, and where its variables come from.
func (c *callers) walk(decl ast.Decl) {
	_, declared := decl.(*ast.FuncDecl)
	keep := func(values []ast.Expr) {
		for _, value := range values {
			literal, ok := ast.Unparen(value).(*ast.FuncLit)
			if !declared || !ok {
				continue
			}
			for _, field := range literal.Type.Params.List {
				for _, name := range field.Names {
					// A blank parameter has a variable too.
					c.local[c.info.Defs[name].(*types.Var)] = true
				}
			}
		}
	}
	ast.Inspect(decl, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.AssignStmt:
			keep(n.Rhs)
		case *ast.ValueSpec:
			keep(n.Values)
		case *ast.RangeStmt:
			for _, e := range []ast.Expr{n.Key, n.Value} {
				if id, ok := e.(*ast.Ident); ok {
					if v, ok := c.info.Defs[id].(*types.Var); ok {
						c.ranged[v] = n.X
					}
				}
			}
		case *ast.CallExpr:
			fun := ast.Unparen(n.Fun)
			if index, ok := fun.(*ast.IndexExpr); ok {
				fun = index.X
			}
			if id, ok := fun.(*ast.Ident); ok {
				if fn, ok := c.info.Uses[id].(*types.Func); ok {
					c.used[id] = true
					c.calls[fn.Origin()] = append(c.calls[fn.Origin()], site{decl, n})
				}
			}
		}

		return true
	})
}

func (c *callers) read(decl ast.Decl) *function {
	if c.seen[decl] == nil {
		c.seen[decl] = read(c.info, c.values, decl)
	}

	return c.seen[decl]
}

// origins returns the variables that e may get an upload from: each one that it names,
// however it is wrapped, as in a call or a literal, or the one that such a variable got
// its value from.
func (c *callers) origins(e ast.Expr, depth int) (origins []*types.Var) {
	ast.Inspect(e, func(n ast.Node) bool {
		id, ok := n.(*ast.Ident)
		if !ok || depth > deep {
			return true
		}
		v, ok := c.info.Uses[id].(*types.Var)
		switch {
		case !ok || v.IsField():
		case c.values[v] != nil:
			origins = append(origins, c.origins(c.values[v], depth+1)...)
		case c.ranged[v] != nil:
			origins = append(origins, c.origins(c.ranged[v], depth+1)...)
		case carries(v.Type()) || types.IsInterface(v.Type()):
			origins = append(origins, v)
		}

		return true
	})

	return origins
}

// mayHave reports whether a caller of decl may have checked the name of an
// upload that decl is given. It is false where decl isn't given it.
func (c *callers) mayHave(decl ast.Decl, upload ast.Expr, seen map[ast.Decl]bool) bool {
	origins := c.origins(upload, 0)
	if slices.ContainsFunc(origins, func(v *types.Var) bool { return c.local[v] }) {
		return true
	}
	declared, ok := decl.(*ast.FuncDecl)
	if !ok || seen[decl] {
		return false
	}
	fn := c.info.Defs[declared.Name].(*types.Func)
	// The upload may come from any parameter that holds one, since a variable that is set
	// later, or through a pointer or a channel, doesn't show what it got.
	given := slices.Collect(fn.Signature().Params().Variables())
	if recv := fn.Signature().Recv(); recv != nil {
		given = append(given, recv)
	}
	if !slices.ContainsFunc(given, func(v *types.Var) bool { return carries(v.Type()) || slices.Contains(origins, v) }) {
		return false
	}
	seen[decl] = true
	// A method may be called through an interface, and another package may call
	// what is exported.
	if declared.Recv != nil || fn.Exported() && !c.main || c.valued[fn] {
		return true
	}

	return slices.ContainsFunc(c.calls[fn], func(s site) bool {
		if c.read(s.decl).asked(s.call.Pos()) {
			return true
		}

		return slices.ContainsFunc(s.call.Args, func(arg ast.Expr) bool {
			return carries(c.info.TypeOf(arg)) && c.mayHave(s.decl, arg, seen)
		})
	})
}

// carries reports whether an argument of t may be where a function gets an
// upload from. The framework's other values, such as a *web.Request, aren't.
func carries(t types.Type) bool {
	of := types.Unalias(t)
	if p, ok := of.(*types.Pointer); ok {
		of = types.Unalias(p.Elem())
	}
	if named, ok := of.(*types.Named); ok && !isUpload(named) && named.Obj().Pkg() != nil && laravelPackage(named.Obj().Pkg().Path()) {
		return false
	}

	return holds(t, false) || isUpload(of)
}
