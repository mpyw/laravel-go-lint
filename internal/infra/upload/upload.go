// Package upload reports a file that a visitor uploads and that is stored under
// the name that the visitor sends, on a disk that every visitor writes to. The
// framework overwrites what is there (web/upload.go:90-93), so that one upload
// replaces another's. It reports only an upload that a function reads from its
// request itself: a caller that gives one may have checked its name. Line numbers
// are those of go.laravel.com v0.5.0.
package upload

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/typename"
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
	for _, file := range pass.Files {
		if strings.HasSuffix(pass.Fset.Position(file.Pos()).Filename, "_test.go") {
			continue
		}
		for _, decl := range file.Decls {
			f := read(pass.TypesInfo, values, decl)
			f.forms = forms
			ast.PreorderStack(decl, nil, func(n ast.Node, stack []ast.Node) bool {
				if call, ok := n.(*ast.CallExpr); ok {
					f.check(pass, call, stack)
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

// starting are the expressions that variables get their values from, for those
// that nothing sets again: a call for each of its results, a list for the value of
// a range over it, and the call of a request that fills a form.
func starting(info *types.Info, files []*ast.File) map[*types.Var]ast.Expr {
	values, set := map[*types.Var]ast.Expr{}, map[ast.Expr]bool{}
	start := func(id *ast.Ident, i int, to []ast.Expr) {
		if v, ok := info.Defs[id].(*types.Var); ok && len(to) > 0 {
			values[v] = to[min(i, len(to)-1)]
		}
	}
	for _, file := range files {
		ast.Inspect(file, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.AssignStmt:
				for i, e := range n.Lhs {
					if id, ok := e.(*ast.Ident); ok && info.Defs[id] != nil {
						start(id, i, n.Rhs)

						continue
					}
					set[ast.Unparen(e)] = true
				}
			case *ast.RangeStmt:
				if id, ok := n.Value.(*ast.Ident); ok {
					start(id, 0, []ast.Expr{n.X})
				}
				if n.Tok == token.ASSIGN {
					set[n.Key], set[n.Value] = true, true
				}
			case *ast.ValueSpec:
				for i, id := range n.Names {
					start(id, i, n.Values)
				}
			case *ast.UnaryExpr:
				// What is done with a pointer to an upload is seen to in read.
				if n.Op == token.AND && !holds(info.TypeOf(n.X), true) {
					set[ast.Unparen(n.X)] = true
				}
			case *ast.CallExpr:
				if !requested(info, n) {
					return true
				}
				for _, arg := range n.Args {
					if address, ok := ast.Unparen(arg).(*ast.UnaryExpr); ok {
						id, _ := ast.Unparen(address.X).(*ast.Ident)
						if v, ok := info.Uses[id].(*types.Var); ok && values[v] == nil {
							values[v] = n
						}
					}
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

// requested reports whether call is of a method of a request, such as Bind.
func requested(info *types.Info, call *ast.CallExpr) bool {
	fn := typeutil.StaticCallee(info, call)

	return fn != nil && strings.HasPrefix(fn.FullName(), "(*go.laravel.com/web.Request).")
}

// A function is what one declaration shows of the names of uploads.
type function struct {
	info *types.Info
	// values are those of the package's variables.
	values map[*types.Var]ast.Expr
	// forms are the rules that the package and its imports give uploads.
	forms *forms
	// looked is whether the code looks at what is on a disk, so that it may see
	// to two uploads of one name, or sets an upload, which may be any then.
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
		case *ast.AssignStmt:
			f.set(n.Lhs...)
		case *ast.RangeStmt:
			f.set(n.Key, n.Value)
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

// set notes an upload, or what holds one, that gets another value.
func (f *function) set(to ...ast.Expr) {
	for _, e := range to {
		if t := f.info.TypeOf(e); t != nil && !f.defines(e) && holds(t, true) {
			f.looked = true
		}
	}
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

// check reports call, below the nodes of stack, when it stores an upload at an
// upload's name.
func (f *function) check(pass *analysis.Pass, call *ast.CallExpr, stack []ast.Node) {
	fn, _ := typeutil.Callee(f.info, call).(*types.Func)
	// The arguments may be one call of several results.
	if fn == nil || fn.FullName() != storeAs || f.looked || f.forms.unsure || len(call.Args) != 4 {
		return
	}
	disk, directory, name := call.Args[1], call.Args[2], call.Args[3]
	if !f.named(name, 0) || !f.shared(disk, 0) || f.info.Types[directory].Value == nil {
		return
	}
	inner := stack[0]
	for _, n := range stack {
		switch n := n.(type) {
		case *ast.FuncDecl:
			if given(f.info.Defs[n.Name].Type()) {
				return
			}
		case *ast.FuncLit:
			if given(f.info.TypeOf(n)) {
				return
			}
			inner = n
		}
	}
	for _, upload := range f.uploads(name) {
		from := f.unasked(upload)
		if from == nil {
			return
		}
		// A literal may run after a check that is below it.
		until := call.Pos()
		if from.Pos() < inner.Pos() || inner.End() <= from.Pos() {
			until = stack[0].End()
		}
		if slices.ContainsFunc(f.checked, func(checked token.Pos) bool { return checked < until }) {
			return
		}
	}
	pass.ReportRangef(name, "another upload with the same name overwrites this file, since the visitor chooses the name: call Upload.Store, which makes a random name, and keep the path that it returns")
}

// uploads returns the uploads whose names are in e, as named reads it.
func (f *function) uploads(e ast.Expr) (found []ast.Expr) {
	ast.Inspect(e, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.Ident:
			if value := f.values[f.variable(n)]; value != nil {
				found = append(found, f.uploads(value)...)
			}
		case *ast.SelectorExpr:
			if f.isName(n) {
				found = append(found, n.X)

				return false
			}
		}

		return true
	})

	return found
}

// given reports whether a function of type t has a receiver or a parameter that
// may give it an upload.
func given(t types.Type) bool {
	signature := t.(*types.Signature)
	seen := &typeutil.Map{}

	return signature.Recv() != nil && gives(signature.Recv().Type(), seen) || gives(signature.Params(), seen)
}

// gives reports whether code may get an upload from a value of t, in any way. The
// request that a handler gets, and a context, are no such values. The types that
// seen has are asked already.
func gives(t types.Type, seen *typeutil.Map) bool {
	if isUpload(t) {
		return true
	}
	if typename.Is(t, "*go.laravel.com/web.Request") || typename.Is(t, "context.Context") || seen.Set(t, true) != nil {
		return false
	}
	switch t := t.Underlying().(type) {
	case *types.Interface:
		return true
	case *types.Map:
		return gives(t.Key(), seen) || gives(t.Elem(), seen)
	case interface{ Elem() types.Type }:
		return gives(t.Elem(), seen)
	case *types.Signature:
		// An iterator gives its values to its parameter.
		return gives(t.Params(), seen) || gives(t.Results(), seen)
	case *types.Tuple:
		return slices.ContainsFunc(slices.Collect(t.Variables()), func(v *types.Var) bool { return gives(v.Type(), seen) })
	case *types.Struct:
		return slices.ContainsFunc(slices.Collect(t.Fields()), func(v *types.Var) bool { return gives(v.Type(), seen) })
	}

	return false
}
