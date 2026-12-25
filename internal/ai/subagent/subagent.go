// Package subagent reports an agent that ai.AgentTool makes a tool of, and that has a
// tool that needs an approval. Line numbers are those of go.laravel.com v0.5.0.
//
// A run that reaches such a tool pauses, and returns a response with an empty Output, a
// token, and no error (ai/loop.go:559). AgentTool gives only the Output on
// (ai/tool.go:357), so the parent model reads an empty answer, the token is gone, and the
// tool never runs.
package subagent

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/variable"
)

const pkg = "go.laravel.com/ai"

// Run reports each sub-agent whose tool needs an approval.
func Run(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	r := reader{pass: pass}
	in.Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		call := n.(*ast.CallExpr)
		fn := typeutil.StaticCallee(pass.TypesInfo, call)
		if fn == nil || fn.Origin().FullName() != pkg+".AgentTool" || len(call.Args) != 3 {
			return
		}
		tool := r.approval(call.Args[2])
		if tool == nil {
			return
		}
		words := "this sub-agent answers with nothing once it calls a tool that needs approval, since AgentTool drops the pause that asks for it"
		if v, ok := r.base(tool).(*types.Var); ok {
			words = "this sub-agent answers with nothing once it calls " + v.Name() + ", since " + v.Name() + " needs approval, and AgentTool drops the pause that asks for it"
		}
		pass.ReportRangef(call.Args[2], "%s", words)
	})
}

type reader struct {
	pass *analysis.Pass
	// Seen are the variables whose values are being read, so that a cycle ends.
	seen []*types.Var
}

// written is the expression that e is written as: e itself, or the value that a
// variable of the package starts with and nothing changes. It returns nil for a
// variable that it can't tell, and for a variable that it is already reading.
func (r *reader) written(e ast.Expr) (ast.Expr, *types.Var) {
	id, ok := ast.Unparen(e).(*ast.Ident)
	if !ok {
		return ast.Unparen(e), nil
	}
	info := r.pass.TypesInfo
	v, ok := info.Uses[id].(*types.Var)
	if !ok || slices.Contains(r.seen, v) {
		return nil, nil
	}
	var value ast.Expr
	for _, file := range r.pass.Files {
		if variable.Changed(info, file, v) {
			return nil, nil
		}
		for _, decl := range file.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok || gen.Tok != token.VAR {
				continue
			}
			for _, spec := range gen.Specs {
				spec := spec.(*ast.ValueSpec)
				for i, name := range spec.Names {
					if info.Defs[name] == v && len(spec.Values) == len(spec.Names) {
						value = ast.Unparen(spec.Values[i])
					}
				}
			}
		}
	}

	return value, v
}

// method reads e as a call of a method of ai on a value, and returns the method, the
// value, and the arguments.
func (r *reader) method(e ast.Expr) (name string, on ast.Expr, args *ast.CallExpr, ok bool) {
	call, ok := e.(*ast.CallExpr)
	if !ok {
		return "", nil, nil, false
	}
	fun := ast.Unparen(call.Fun)
	// A generic method, as Definition.Output, has its type arguments after it.
	if index, isIndex := fun.(*ast.IndexExpr); isIndex {
		fun = index.X
	}
	sel, ok := fun.(*ast.SelectorExpr)
	if !ok {
		return "", nil, nil, false
	}
	s := r.pass.TypesInfo.Selections[sel]
	if s == nil || s.Kind() != types.MethodVal || s.Obj().Pkg() == nil || s.Obj().Pkg().Path() != pkg {
		return "", nil, nil, false
	}

	return sel.Sel.Name, sel.X, call, true
}

// rebuilds are the methods of an agent after which the tools of a step may not be the
// ones that are given to Tools.
var rebuilds = []string{"PrepareStep", "ToolChoice", "Use"}

// approval returns the expression of a tool that needs approval, which the agent that e
// is written as is certain to have, or nil.
func (r *reader) approval(e ast.Expr) ast.Expr {
	e, v := r.written(e)
	if v != nil {
		r.seen = append(r.seen, v)
		defer func() { r.seen = r.seen[:len(r.seen)-1] }()
	}
	var tools []ast.Expr
	for {
		name, on, call, ok := r.method(e)
		if !ok {
			break
		}
		switch {
		case slices.Contains(rebuilds, name):
			return nil
		case name == "Tools":
			if call.Ellipsis.IsValid() {
				return nil
			}
			tools = append(slices.Clone(call.Args), tools...)
		}
		e = on
		if inner, v := r.written(e); v != nil {
			return r.join(r.approval(e), tools)
		} else {
			e = inner
		}
	}
	// WithOutput keeps the tools of the agent that it is given.
	if call, ok := e.(*ast.CallExpr); ok {
		if fn := typeutil.StaticCallee(r.pass.TypesInfo, call); fn != nil && fn.Origin().FullName() == pkg+".WithOutput" {
			return r.join(r.approval(call.Args[0]), tools)
		}
		if fn := typeutil.StaticCallee(r.pass.TypesInfo, call); fn == nil || fn.Pkg() == nil || fn.Pkg().Path() != pkg {
			return nil
		}
	} else {
		return nil
	}

	return r.join(nil, tools)
}

// join is the first tool that needs approval: the one that the agent already has, or one
// of tools. A later tool of one name takes the place of an earlier one (ai/loop.go),
// so a tool that is given again without approval is none.
func (r *reader) join(had ast.Expr, tools []ast.Expr) ast.Expr {
	if had != nil && !r.replaced(had, tools) {
		return had
	}
	for i, tool := range tools {
		if r.needs(tool) && !r.replaced(tool, tools[i+1:]) {
			return tool
		}
	}

	return nil
}

// replaced reports whether one of later is made of the variable that tool is made of,
// and needs no approval.
func (r *reader) replaced(tool ast.Expr, later []ast.Expr) bool {
	of := r.base(tool)

	return of != nil && slices.ContainsFunc(later, func(e ast.Expr) bool { return r.base(e) == of && !r.needs(e) })
}

// base is the variable that the methods of a tool start from, through each variable
// that is made of another, or nil.
func (r *reader) base(e ast.Expr) types.Object {
	var base types.Object
	seen := len(r.seen)
	defer func() { r.seen = r.seen[:seen] }()
	for {
		if _, on, _, ok := r.method(ast.Unparen(e)); ok {
			e = on

			continue
		}
		id, ok := ast.Unparen(e).(*ast.Ident)
		if !ok {
			return base
		}
		base = r.pass.TypesInfo.Uses[id]
		value, v := r.written(e)
		if value == nil {
			return base
		}
		r.seen = append(r.seen, v)
		e = value
	}
}

// needs reports whether the tool that e is written as is certain to need approval. The
// last of NeedsApproval and NeedsApprovalWhen counts (ai/tool.go:154), and the check of
// NeedsApprovalWhen may say no.
func (r *reader) needs(e ast.Expr) bool {
	e, v := r.written(e)
	if v != nil {
		r.seen = append(r.seen, v)
		defer func() { r.seen = r.seen[:len(r.seen)-1] }()
	}
	for {
		name, on, _, ok := r.method(e)
		if !ok {
			return false
		}
		switch name {
		case "NeedsApproval":
			return true
		case "NeedsApprovalWhen":
			return false
		}
		inner, v := r.written(on)
		if v != nil {
			return r.needs(on)
		}
		e = inner
	}
}
