// Package kept tells whether the schema that a function of go.laravel.com/ai makes of a
// type is certain to be the one that ai holds answers to. An agent, a prompt, and a tool
// are values that code may pass on, and whoever has one may give it another schema.
//
// It follows the value through the package. Where the value may leave the package, or go
// where this doesn't follow it, the schema may be replaced.
package kept

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/edge"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"
)

const pkg = "go.laravel.com/ai"

// A Reader follows the values of one package.
type Reader struct {
	pass *analysis.Pass
	root inspector.Cursor
	// Uses holds each use of a variable or a function of the package. It is made when
	// the first value is followed.
	uses map[types.Object][]inspector.Cursor
}

// New returns the reader of the package of pass.
func New(pass *analysis.Pass) *Reader {
	return &Reader{pass: pass, root: pass.ResultOf[inspect.Analyzer].(*inspector.Inspector).Root()}
}

// Keeps reports whether the value of call, an agent, a prompt, or a tool, is certain to
// keep its schema.
func (r *Reader) Keeps(call *ast.CallExpr) bool {
	if r.uses == nil {
		r.uses = map[types.Object][]inspector.Cursor{}
		for c := range r.root.Preorder((*ast.Ident)(nil)) {
			obj := r.pass.TypesInfo.Uses[c.Node().(*ast.Ident)]
			// A method of a generic type is used by another object than the one declared.
			if fn, ok := obj.(*types.Func); ok {
				obj = fn.Origin()
			}
			if obj != nil {
				r.uses[obj] = append(r.uses[obj], c)
			}
		}
	}
	at, _ := r.root.FindNode(call)

	return (&walk{r, map[types.Object]bool{}}).value(at)
}

// A walk follows one value. Seen holds the variables and the functions that it has gone
// through, so that a cycle ends.
type walk struct {
	*Reader
	seen map[types.Object]bool
}

// value reports whether the value of the expression at c keeps its schema.
func (w *walk) value(c inspector.Cursor) bool {
	info := w.pass.TypesInfo
	for {
		parent := c.Parent()
		kind, i := c.ParentEdge()
		switch kind {
		case edge.ParenExpr_X, edge.CompositeLit_Elts, edge.KeyValueExpr_Value:
			c = parent
		case edge.SelectorExpr_X:
			sel := parent.Node().(*ast.SelectorExpr)
			call, called := calling(parent)
			if s := info.Selections[sel]; !called || s == nil || s.Kind() != types.MethodVal || !ofAI(s.Obj()) || replaces(s.Obj()) ||
				// Spec gives the map of the schema itself, which code may edit.
				s.Obj().Name() == "Spec" {
				return false
			}
			if !settable(info.TypeOf(call.Node().(*ast.CallExpr))) {
				return true
			}
			c = call
		case edge.CallExpr_Args:
			call := parent.Node().(*ast.CallExpr)
			if info.Types[call.Fun].IsType() {
				c = parent

				continue
			}

			return w.argument(call, i)
		case edge.ValueSpec_Values:
			// The value is one, so each name has a value of its own, here and below.
			return w.variable(info.Defs[parent.Node().(*ast.ValueSpec).Names[i]])
		case edge.AssignStmt_Rhs:
			id, ok := ast.Unparen(parent.Node().(*ast.AssignStmt).Lhs[i]).(*ast.Ident)

			return ok && w.variable(info.ObjectOf(id))
		case edge.ReturnStmt_Results:
			for fn := range parent.Enclosing((*ast.FuncDecl)(nil), (*ast.FuncLit)(nil)) {
				decl, ok := fn.Node().(*ast.FuncDecl)

				return ok && w.function(info.Defs[decl.Name].(*types.Func))
			}
		default:
			// A statement of its own drops the value.
			return kind == edge.ExprStmt_X
		}
	}
}

// calling is the call of the function that the selector at c names, if it is called.
func calling(c inspector.Cursor) (inspector.Cursor, bool) {
	for {
		switch kind, _ := c.ParentEdge(); kind {
		case edge.ParenExpr_X, edge.IndexExpr_X:
			c = c.Parent()
		default:
			return c.Parent(), kind == edge.CallExpr_Fun
		}
	}
}

func ofAI(obj types.Object) bool { return obj.Pkg() != nil && obj.Pkg().Path() == pkg }

// replaces reports whether a function of ai makes a value with another schema of the one
// that it is given.
func replaces(fn types.Object) bool {
	switch fn.Name() {
	case "Output", "Schema", "WithOutput", "WithSchema":
		return true
	}

	return false
}

// settable reports whether t is a type whose schema a method replaces.
func settable(t types.Type) bool {
	named, ok := types.Unalias(t).(*types.Named)
	if !ok || !ofAI(named.Obj()) {
		return false
	}
	switch named.Obj().Name() {
	case "Definition", "FunctionTool", "Pending":
		return true
	}

	return false
}

// sealed reports whether t is ai.Tool or a list of it, whose schema another package
// replaces only with a type assertion, or with an edit of the map of the framework.
func sealed(t types.Type) bool {
	if list, ok := types.Unalias(t).(*types.Slice); ok {
		t = list.Elem()
	}
	named, ok := types.Unalias(t).(*types.Named)

	return ok && ofAI(named.Obj()) && named.Obj().Name() == "Tool"
}

// argument reports whether a value keeps its schema as the argument i of call.
func (w *walk) argument(call *ast.CallExpr, i int) bool {
	fn := typeutil.StaticCallee(w.pass.TypesInfo, call)
	if fn == nil {
		return false
	}
	// The first argument of a method expression is what the method is called on.
	if sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr); ok {
		if s := w.pass.TypesInfo.Selections[sel]; s != nil && s.Kind() != types.MethodVal {
			return false
		}
	}
	if ofAI(fn) {
		return !replaces(fn)
	}
	params := fn.Origin().Signature().Params()
	if fn.Pkg() != w.pass.Pkg || i >= params.Len() || fn.Signature().Variadic() && i == params.Len()-1 {
		return false
	}

	return w.variable(params.At(i))
}

// variable reports whether each use of obj keeps the schema of the value that it holds.
// A blank name has no object, or no use.
func (w *walk) variable(obj types.Object) bool {
	if obj == nil || w.seen[obj] {
		return true
	}
	w.seen[obj] = true
	v, ok := obj.(*types.Var)
	// Another package may read an exported variable, and a naked return gives a result.
	if !ok || v.Kind() == types.ResultVar || v.Kind() == types.PackageVar && v.Exported() && !sealed(v.Type()) {
		return false
	}
	for _, use := range w.uses[v] {
		if kind, _ := use.ParentEdge(); kind != edge.AssignStmt_Lhs && !w.value(use) {
			return false
		}
	}

	return true
}

// function reports whether each call of fn, which returns the value, keeps its schema.
func (w *walk) function(fn *types.Func) bool {
	if w.seen[fn] {
		return true
	}
	w.seen[fn] = true
	results := fn.Signature().Results()
	if results.Len() != 1 {
		return false
	}
	// A method may be called through an interface, of another package too.
	if (fn.Exported() || fn.Signature().Recv() != nil) && !sealed(results.At(0).Type()) {
		return false
	}
	for _, use := range w.uses[fn] {
		if call, called := calling(use); !called || !w.value(call) {
			return false
		}
	}

	return true
}
