// Package upload reports a file that a visitor uploads and that is stored under
// the name that the visitor sends, on a disk that every visitor writes to. The
// framework overwrites what is there (web/upload.go:90-93), so that one upload
// replaces another's. Line numbers are those of go.laravel.com v0.5.0.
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

const (
	uploadType = "go.laravel.com/web.Upload"
	storage    = "go.laravel.com/storage"
)

// A sink is a function that writes a file at a path: the place of the path in
// its arguments, and of the disk, or -1 for the receiver, and -2 for the
// default disk.
type sink struct{ path, disk int }

var sinks = map[string]sink{
	"(*go.laravel.com/web.Upload).StoreAs":       {3, 1},
	"(*go.laravel.com/storage.Disk).Put":         {1, -1},
	"(*go.laravel.com/storage.Disk).WriteStream": {1, -1},
	"go.laravel.com/storage.Put":                 {1, -2},
	"go.laravel.com/storage.WriteStream":         {1, -2},
}

// Run reports each such path, outside tests.
func Run(pass *analysis.Pass) {
	values := starting(pass.TypesInfo, pass.Files)
	for _, file := range pass.Files {
		if strings.HasSuffix(pass.Fset.Position(file.Pos()).Filename, "_test.go") {
			continue
		}
		for _, decl := range file.Decls {
			f := read(pass.TypesInfo, values, decl)
			ast.Inspect(decl, func(n ast.Node) bool {
				if call, ok := n.(*ast.CallExpr); ok {
					f.check(pass, call)
				}

				return true
			})
		}
	}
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
	// looked is whether the code looks at what is on a disk, or sets the name of
	// an upload, so that it may see to two uploads of one name.
	looked bool
	// checked are the places where the code asks something of an upload's name,
	// or gives an upload to other code that may rename it.
	checked []token.Pos
}

// read looks through a declaration.
func read(info *types.Info, values map[*types.Var]ast.Expr, root ast.Node) *function {
	f := &function{info: info, values: values}
	ast.Inspect(root, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.AssignStmt:
			f.looked = f.looked || slices.ContainsFunc(n.Lhs, f.isName)
		case *ast.IfStmt:
			f.asks(n.Init, n.Cond)
		case *ast.SwitchStmt:
			f.asks(n.Init, n.Tag)
		case *ast.CaseClause:
			for _, e := range n.List {
				f.asks(e)
			}
		case *ast.ForStmt:
			f.asks(n.Cond)
		case *ast.BinaryExpr:
			if n.Op != token.ADD {
				f.asks(n)
			}
		case *ast.IndexExpr:
			f.asks(n.Index)
		case *ast.CallExpr:
			f.call(n)
		}

		return true
	})

	return f
}

// asks notes the places where a node reads an upload's name.
func (f *function) asks(nodes ...ast.Node) {
	for _, node := range nodes {
		if node == nil {
			continue
		}
		ast.Inspect(node, func(n ast.Node) bool {
			if e, ok := n.(ast.Expr); ok && f.named(e, 0) {
				f.checked = append(f.checked, e.Pos())

				return false
			}

			return true
		})
	}
}

// call notes what a call may do about an upload's name: look for a file of the
// name, or be given the name, or the upload, by a function that isn't the
// framework's or one that only writes text.
func (f *function) call(call *ast.CallExpr) {
	fn, _ := typeutil.Callee(f.info, call).(*types.Func)
	if fn != nil && fn.Pkg() != nil {
		path := fn.Pkg().Path()
		if path == storage && (fn.Name() == "Exists" || fn.Name() == "Missing") {
			f.looked = true

			return
		}
		switch {
		case path == "go.laravel.com" || strings.HasPrefix(path, "go.laravel.com/"):
			return
		case path == "fmt" || path == "log" || path == "log/slog" || joins(fn):
			return
		}
	}
	given := call.Args
	if selector, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr); ok && f.info.Selections[selector] != nil {
		given = append([]ast.Expr{selector.X}, given...)
	}
	for _, arg := range given {
		if f.named(arg, 0) || holds(f.info.TypeOf(arg), false, 0) {
			f.checked = append(f.checked, call.Pos())
		}
	}
}

// holds reports whether a function that is given a value of t can change the
// name of an upload through it: the value leads to an upload through a pointer,
// a slice, or a map.
func holds(t types.Type, pointed bool, depth int) bool {
	if types.TypeString(types.Unalias(t), nil) == uploadType {
		return pointed
	}
	if depth > deep {
		return false
	}
	switch t := t.Underlying().(type) {
	case *types.Pointer:
		return holds(t.Elem(), true, depth+1)
	case *types.Slice:
		return holds(t.Elem(), true, depth+1)
	case *types.Map:
		return holds(t.Elem(), pointed, depth+1)
	case *types.Array:
		return holds(t.Elem(), pointed, depth+1)
	case *types.Struct:
		for field := range t.Fields() {
			if holds(field.Type(), pointed, depth+1) {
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

	return types.TypeString(types.Unalias(t), nil) == uploadType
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

// check reports call when it writes a file at an upload's name.
func (f *function) check(pass *analysis.Pass, call *ast.CallExpr) {
	fn, _ := typeutil.Callee(f.info, call).(*types.Func)
	if fn == nil || f.looked {
		return
	}
	s, ok := sinks[fn.FullName()]
	// The arguments may be one call of several results.
	if !ok || len(call.Args) <= max(s.path, s.disk) || !f.named(call.Args[s.path], 0) {
		return
	}
	switch s.disk {
	case -1:
		// A method expression has the disk among its arguments.
		selector, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
		if !ok || !f.shared(selector.X, 0) {
			return
		}
	case -2:
	default:
		if !f.shared(call.Args[s.disk], 0) || f.info.Types[call.Args[2]].Value == nil {
			return
		}
	}
	if slices.ContainsFunc(f.checked, func(at token.Pos) bool { return at < call.Pos() }) {
		return
	}
	pass.ReportRangef(call.Args[s.path], "another upload with the same name overwrites this file, since the visitor chooses the name: call Upload.Store, which makes a random name")
}
